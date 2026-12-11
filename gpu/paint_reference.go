package gpu

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// CapturePaint returns the visible layer requested by a hand. Geometry and
// material colour come from native capture and light from the native drawer.
func CapturePaint(ctx context.Context, world *thing.World, view trace.PaintView, spec trace.CaptureSpec) (trace.PaintReferences, error) {
	return capturePaintMeasured(ctx, world, view, spec, &Profile{})
}

// capturePaintMeasured is CapturePaint, adding its wall time, the kernel's
// time and the texels to profile. It refuses distant capture and radial
// curvature by name.
func capturePaintMeasured(ctx context.Context, world *thing.World, view trace.PaintView, spec trace.CaptureSpec, profile *Profile) (trace.PaintReferences, error) {
	started := time.Now()
	defer func() { profile.CaptureWall += time.Since(started) }()
	var refs trace.PaintReferences
	if spec.Distant != nil {
		return refs, unsupported{"distant paint capture"}
	}
	if spec.Visible == nil {
		return refs, nil
	}
	channels := spec.Visible.Channels
	if channels&trace.PaintRadialCurvature != 0 {
		return refs, unsupported{"paint radial curvature"}
	}
	if channels & ^(trace.PaintAnchor|trace.PaintRadiance|trace.PaintOutwardNormal|trace.PaintReflectance) != 0 {
		return refs, unsupported{"unknown paint reference channel"}
	}
	size := spec.Size
	if size.X < 1 || size.Y < 1 || size.X > (1<<20)/size.Y {
		return refs, fmt.Errorf("gpu: invalid paint reference size %v", size)
	}
	places, err := newPaintPlaces(trace.PaintRequest{World: world,
		Eye: view.Eye(), Lens: view.Lens(), At: view.Moment(), Size: size}, size.X)
	if err != nil {
		return refs, err
	}
	rays := make([]maths.Ray, size.X*size.Y)
	for i := range rays {
		if err := ctx.Err(); err != nil {
			return refs, err
		}
		uv := trace.UV{U: (float64(i%size.X) + 0.5) / float64(size.X), V: (float64(i/size.X) + 0.5) / float64(size.Y)}
		ray, ok := view.RayAt(uv)
		if !ok {
			return refs, fmt.Errorf("gpu: invalid paint camera ray at %v", uv)
		}
		rays[i] = ray
	}
	hits, err := capturePaintHits(world, view.Moment(), size.X, size.Y, rays, profile)
	if err != nil {
		return refs, err
	}
	samples := make([]trace.ReferenceSample, len(hits))
	for i, hit := range hits {
		ray := rays[i]
		samples[i], err = referenceHit(places, view.Moment(), channels, ray, hit)
		if err != nil {
			return refs, err
		}
	}
	if channels&trace.PaintRadiance != 0 {
		picture, costs, err := SampledAccelerated(world, view.Eye(), view.Lens(), view.Moment(), size.X, size.Y, 1)
		if err != nil {
			return refs, err
		}
		profile.CaptureGPU += costs.TraceGPU
		for i := range samples {
			samples[i].Radiance = picture.At(i%size.X, i/size.X).Light()
			samples[i].Hit.Available |= trace.PaintRadiance
		}
	}
	if err := ctx.Err(); err != nil {
		return refs, err
	}
	refs.Visible, err = trace.NewReference(size, samples, 0)
	return refs, err
}

// paintPlaces is what turns a captured hit into a hand's sample: the
// world's things by staging number, from one, counted as trace counts
// them; which of them are textured; and, when any is, a probe for a
// textured surface's colour, read at the width of a pixel of a frame
// across samples wide. The kernel knows only each material's flat colour.
type paintPlaces struct {
	things   []*thing.Thing
	textured []bool
	colours  *trace.ColourProbe
	across   int
}

// newPaintPlaces finds the places of a request's world, for a frame across
// samples wide, staging a colour probe only when a thing is textured. It
// refuses a height field, a sea and a posed mesh by name.
func newPaintPlaces(req trace.PaintRequest, across int) (paintPlaces, error) {
	things, err := paintThings(req.World)
	if err != nil {
		return paintPlaces{}, err
	}
	places := paintPlaces{things: things, textured: make([]bool, len(things)), across: across}
	for i, t := range things[1:] {
		places.textured[i+1] = t.Material != nil && t.Material.Texture != nil
	}
	if slices.Contains(places.textured, true) {
		if places.colours, err = trace.NewColourProbe(req); err != nil {
			return paintPlaces{}, err
		}
	}
	return places, nil
}

// paintThings is the world's things by staging number, from one, counted
// as trace counts them. It refuses a height field, a sea and a posed mesh,
// by name.
func paintThings(world *thing.World) ([]*thing.Thing, error) {
	placed := []*thing.Thing{nil}
	for _, t := range world.Things {
		if t.Hidden() || t.Shape == nil {
			continue
		}
		switch made := t.Shape.(type) {
		case *shape.HeightField:
			return nil, unsupported{"paint capture of a height field"}
		case *arid.Sea, *arid.InfiniteMeanContinuation:
			return nil, unsupported{"paint capture of sea"}
		case *mesh.Mesh:
			// a hand anchors its strokes at a posed mesh's rest points
			// (trace's paintPoint); the kernel has only the posed place
			if made.Posed() {
				return nil, unsupported{"paint capture of a posed mesh"}
			}
		}
		placed = append(placed, t)
	}
	return placed, nil
}

// referenceHit turns one captured hit into the sample a hand reads, filling
// the channels asked for: the sky's direction for a ray that met nothing,
// and for a surface its staging number, depth, point, anchor, normal and
// reflectance: the material's flat colour, or a textured surface's colour
// at the hit from the places' probe.
func referenceHit(places paintPlaces, at time.Duration, channels trace.PaintChannels, ray maths.Ray, hit CapturedHit) (trace.ReferenceSample, error) {
	placed := places.things
	var sample trace.ReferenceSample
	s := trace.SurfaceSample{Kind: trace.HitSky, Region: 1, Depth: math.Inf(1)}
	if channels&trace.PaintAnchor != 0 {
		s.Anchor = trace.Anchor{Kind: trace.AnchorSkyDirection, Local: ray.Dir}
		s.Available |= trace.PaintAnchor
	}
	if hit.Kind != MetNothing {
		if hit.Surface == 0 || uint64(hit.Surface) >= uint64(len(placed)) {
			return trace.ReferenceSample{}, fmt.Errorf("gpu: unknown paint surface %d", hit.Surface)
		}
		surface := placed[hit.Surface]
		space := surface.At(at)
		s.Kind, s.Region, s.Surface, s.Depth = trace.HitSurface, trace.RegionID(hit.Surface+1), hit.Surface, hit.Depth
		s.Space, s.Point = space, ray.Point(hit.Depth)
		if channels&trace.PaintAnchor != 0 {
			s.Anchor = trace.Anchor{Kind: trace.AnchorObjectPoint, SurfaceID: hit.Surface, Local: space.In(s.Point)}
		}
		if channels&trace.PaintOutwardNormal != 0 {
			n := hit.Normal
			if hit.Flat != (maths.Vec{}) {
				n = hit.Flat
			}
			s.OutwardNormal = n.Unit()
			s.LocalNormal = space.Orientation.In(s.OutwardNormal)
			s.Available |= trace.PaintOutwardNormal
		}
		if channels&trace.PaintReflectance != 0 {
			sample.Reflectance = hit.Reflectance
			if places.textured[hit.Surface] {
				// a ray that grazes a silhouette may miss on the
				// processor; it keeps the material's flat colour
				if colour, met := places.colours.Colour(ray, places.across); met {
					sample.Reflectance = colour
				}
			}
			s.Available |= trace.PaintReflectance
		}
	}
	sample.Hit = s
	return sample, nil
}
