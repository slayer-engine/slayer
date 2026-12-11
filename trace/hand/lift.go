package hand

import (
	"context"
	"errors"
	"image"
	"math"
	"strconv"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// The planner's surface half. lift turns a path of reference pixels into
// a stroke fixed to one surface, in the surface's own space. strokes plans
// a whole picture, layer by layer from the coarsest: at each radius it
// blurs the reference and reads the flow of the blurred light.
//
// Where the canvas is still far from the blurred reflectance it grows a
// path from a seed on a grid, lifts it, and stamps it on the canvas so
// the next seed sees it. It does not know a medium: the strokes are
// paths and pigments.

const (
	// paintStrokesTotal is the metric of strokes planned, added once for
	// each plan.
	paintStrokesTotal = "slayer_paint_strokes_total"

	// paintPlanCappedTotal is the metric of plans the budget stopped.
	paintPlanCappedTotal = "slayer_paint_plan_capped_total"

	// strokeOpacity is the opacity of a planned stroke. The hand's cover
	// scales every stroke after it, so the planner lays them whole.
	strokeOpacity = 1.0

	// cellShare is how far from a seed, as a share of the grid's spacing,
	// the canvas error is measured. It is past a cell's half diagonal, so
	// no pixel is outside every seed's window and left unpainted.
	cellShare = 0.75
)

// planStats is what a plan reports.
type planStats struct {
	perLayer []int // strokes in each layer, coarse to fine
	capped   bool  // the budget stopped it
}

// strokeSeed is the seed of the stroke planned at an order, from the
// plan's seed: stirred, so that neighbouring orders share nothing.
func strokeSeed(planSeed uint64, order int) uint64 {
	return noise.Mix(planSeed ^ noise.Mix(uint64(order)))
}

// lift turns a grown path into a stroke: each sample's Anchor.Local, the
// seed's LocalNormal as the facing, and the radius in the surface's local
// units. The radius goes from pixels to metres at the seed's depth, by
// worldRadius, and from metres to local units by the surface's scale,
// where zero counts as one. The seed is the stroke's own, from strokeSeed.
//
// It is false for an empty path, a sample off the picture or with no
// anchor or on another surface than the seed's, and for a stroke the
// index could not hold, such as one in the sky, whose depth has no radius.
func lift(ref painting.Reference, path []image.Point, radiusPixels,
	pixelAngle float64, l layer, mix pigment.Mix, seed uint64) (stroke, bool) {
	if ref == nil || len(path) == 0 {
		return stroke{}, false
	}
	first, found := ref.At(path[0].X, path[0].Y)
	if !found {
		return stroke{}, false
	}
	points, lifted := localPath(ref, path, first.Hit.Anchor.SurfaceID)
	if !lifted {
		return stroke{}, false
	}
	scale := first.Hit.Space.Scale
	if scale == 0 {
		scale = 1
	}
	metres := worldRadius(pixelAngle, radiusPixels, first.Hit.Depth)
	s := stroke{seed: seed, surface: first.Hit.Anchor.SurfaceID, path: points,
		facing: first.Hit.LocalNormal, radius: metres / scale,
		scale: first.Hit.Space.Scale, mix: mix, paint: l,
		opacity: strokeOpacity}
	return s, s.check() == nil
}

// localPath is the Anchor.Local of each pixel of a path. It is false where
// a pixel is off the picture, has no anchor, or is anchored to another
// surface than the one given.
func localPath(ref painting.Reference, path []image.Point,
	surface trace.SurfaceID) ([]maths.Vec, bool) {
	points := make([]maths.Vec, len(path))
	for i, pixel := range path {
		sample, found := ref.At(pixel.X, pixel.Y)
		anchor := sample.Hit.Anchor
		if !found || anchor.Kind == trace.AnchorNone ||
			anchor.SurfaceID != surface {
			return nil, false
		}
		points[i] = anchor.Local
	}
	return points, true
}

// check refuses a plan or its inputs that cannot be planned: no reference
// or palette, no radii, a pixel angle or grid that is not above zero and
// finite, or a budget below one.
func (p plan) check(ref painting.Reference, pixelAngle float64,
	paints mixer) error {
	switch {
	case ref == nil || paints == nil:
		return errors.New("hand: a plan needs a reference and a palette")
	case len(p.radii) == 0:
		return errors.New("hand: a plan needs at least one radius")
	case !(pixelAngle > 0) || math.IsInf(pixelAngle, 0):
		return errors.New("hand: the pixel angle is not above zero and finite")
	case !(p.grid > 0) || math.IsInf(p.grid, 0):
		return errors.New("hand: the seed grid is not above zero and finite")
	case p.budget < 1:
		return errors.New("hand: the budget is below one stroke")
	case !(p.attention >= -1 && p.attention <= 1):
		return errors.New("hand: attention is not from -1 to 1")
	}
	return nil
}

// planner is a plan being run: the paint laid so far and the strokes
// that laid it.
type planner struct {
	p      plan
	ref    painting.Reference
	eye    maths.Vec
	angle  float64
	paints mixer
	canvas *canvas
	layers map[string]layer // each mix's layer, by mixKey
	out    []stroke
	stats  planStats
}

// strokes plans every stroke, coarse layer first, reading the reference
// through render/painting's Reference. In each layer it blurs the
// reference to the layer's radius, analyses the blurred light, and plants
// a stroke at each seed of a grid, row by row, where the canvas is over
// the threshold from the blurred reflectance.
//
// A path shorter than minLength is dropped. A stroke's paint is the
// mixer's for the seed's reflectance, never its radiance.
//
// It stops, with the strokes so far and capped set, when another stroke
// would pass the budget, and with the context's error and no strokes when
// the context ends. It adds the strokes planned and whether it was capped
// to the metrics once, when it is done.
func (p plan) strokes(ctx context.Context, ref painting.Reference,
	eye maths.Vec, pixelAngle float64,
	paints mixer) ([]stroke, planStats, error) {
	if err := p.check(ref, pixelAngle, paints); err != nil {
		return nil, planStats{}, err
	}
	run := &planner{p: p, ref: ref, eye: eye, angle: pixelAngle,
		paints: paints, canvas: newCanvas(ref.Size()),
		layers: map[string]layer{},
		stats:  planStats{perLayer: make([]int, len(p.radii))}}
	for index := range p.radii {
		if err := run.layer(ctx, index); err != nil {
			return nil, planStats{}, err
		}
		if run.stats.capped {
			break
		}
	}
	observability.Add(paintStrokesTotal, float64(len(run.out)))
	observability.Add(paintPlanCappedTotal, cappedCount(run.stats.capped))
	return run.out, run.stats, nil
}

// cappedCount is one for a plan the budget stopped and zero for one it
// did not.
func cappedCount(capped bool) float64 {
	if capped {
		return 1
	}
	return 0
}

// layer plans one radius: it blurs the reference, reads its flow, and
// walks the seed grid until the grid or the budget ends.
func (r *planner) layer(ctx context.Context, index int) error {
	radius := r.p.radii[index]
	target, err := blur(ctx, r.ref, radius)
	if err != nil {
		return err
	}
	features, err := painting.Analyze(ctx, target, r.eye)
	if err != nil {
		return err
	}
	spacing := max(1, int(math.Round(r.p.grid*radius)))
	reach := int(math.Ceil(float64(spacing) * cellShare))
	size := target.Size()
	for y := 0; y < size.Y && !r.stats.capped; y += spacing {
		if err := ctx.Err(); err != nil {
			return err
		}
		for x := 0; x < size.X && !r.stats.capped; x += spacing {
			err := r.plant(target, features, image.Pt(x, y), radius, reach, index)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// plant grows, lifts and stamps a stroke at a seed where the canvas is
// over the threshold from the target, and leaves the place alone
// elsewhere. A stroke that would pass the budget is not laid, and says so
// in the stats.
func (r *planner) plant(target *blurred, features *painting.Features,
	seed image.Point, radius float64, reach, index int) error {
	if r.canvas.error(target, seed.X, seed.Y, reach) <= r.p.threshold {
		return nil
	}
	sample, found := target.At(seed.X, seed.Y)
	if !found {
		return nil
	}
	own := strokeSeed(r.p.seed, len(r.out))
	path := grow(target, features, seed, radius, r.p, pigment.Lab(sample.Reflectance), own)
	if len(path) < r.p.minLength {
		return nil
	}
	mix := r.paints.mix(sample.Reflectance, own)
	paint, err := r.layerOf(mix)
	if err != nil {
		return err
	}
	laid, lifted := lift(target, path, radius, r.angle, paint, mix, own)
	if !lifted {
		return nil
	}
	laid.pixels, laid.drawn = path, radius
	if len(r.out) >= r.p.budget {
		r.stats.capped = true
		return nil
	}
	r.out = append(r.out, laid)
	r.stats.perLayer[index]++
	r.canvas.stamp(target, path, radius*r.p.counted(), pigment.Lab(paint.reflectance))
	return nil
}

// layerOf is the layer of a mix, resolved once and kept by the mix's key
// for the rest of the plan.
func (r *planner) layerOf(mix pigment.Mix) (layer, error) {
	key := mixKey(mix)
	if known, found := r.layers[key]; found {
		return known, nil
	}
	resolved, err := layerOf(mix)
	if err != nil {
		return layer{}, err
	}
	r.layers[key] = resolved
	return resolved, nil
}

// mixKey names a mix by its pigments and their shares, so two mixes of the
// same pigments at different shares are two layers.
func mixKey(mix pigment.Mix) string {
	key := mix.Palette
	for _, part := range mix.Parts {
		key += "|" + part.Name + "=" + strconv.FormatFloat(part.Concentration, 'g', -1, 64)
	}
	return key
}

// mixer chooses the paint a stroke lays for the colour it is to match.
type mixer interface {
	// mix is the paint for a target colour, for the stroke whose seed is
	// given, so a mixer that breaks colour breaks each stroke its own way.
	mix(target maths.Light, seed uint64) pigment.Mix
}

// nearestOf is a palette as a mixer: its single nearest pigment.
type nearestOf struct{ palette *pigment.Palette }

// mix is the palette's nearest pigment to target, alone, whatever the
// stroke.
func (n nearestOf) mix(target maths.Light, _ uint64) pigment.Mix {
	return n.palette.Nearest(target)
}
