package hand

import (
	"image"
	"math"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// The planner's picture-space half. grow follows the flow of a reference
// from a seed and gives the pixels a stroke would cross. It reads only
// the picture: lift, in lift.go, puts a path onto surfaces.
//
// Analyze's flow is an unoriented axis, the same for v and -v, so grow
// keeps a heading and flips each flow to agree with it.

// plan is the layered planner: Hertzmann's, with surfaces and depth.
type plan struct {
	radii     []float64 // radii in reference pixels, coarse to fine
	threshold float64   // OKLab error below which a place is left alone
	minLength int       // samples; a shorter path is dropped
	maxLength int       // samples
	curvature float64   // how far a step bends toward the flow, [0, 1]
	coherence float64   // flow below this coherence is treated as none
	gradient  float64   // flow where radiance changes less is none
	grid      float64   // seed spacing, as a share of the radius
	budget    int       // most strokes in all layers
	seed      uint64    // the plan's seed, for each stroke's own
	// attention is the hand's, in [-1, 1]: at 0 a path steps along the
	// flow as the filter gives it; below 0 a seeded turn wanders over the
	// path, and above 0 a turn of one seeded sign builds, so it curls.
	attention float64
	// hatched lays strokes at a patch's own stroke angle, not along the
	// flow (doc/painting-review/glossary.md): hatch degrees from level,
	// rising to the right, turned for each patch of hatchPatch steps
	// across by up to hatchSpread degrees either way, seeded.
	hatched                        bool
	hatch, hatchSpread, hatchPatch float64
	// count is the share of a stroke's radius the planner counts as
	// painted once it is laid; nought counts the whole. A brush lays
	// ragged splabs narrower than its radius, so a smaller count sends
	// the plan back to the gaps, and less ground shows through a grouping
	// (incursion, doc/painting-review/glossary.md).
	count float64
}

// counted is the share of a stroke's radius the plan counts as painted.
func (p plan) counted() float64 {
	if p.count <= 0 {
		return 1
	}
	return p.count
}

// mostTurn is the most a path's turn changes in one step, at an attention
// of one either way: an eighth of a half turn, so a path at full
// attention curls through a whole circle in sixteen steps.
const mostTurn = math.Pi / 8

// rule is one reason a path stops. A set of rules is what grow applies;
// the tests take one away to show what it was holding back.
type rule uint8

// The stopping rules of grow.
const (
	ruleThing     rule = 1 << iota // another thing
	ruleCoherence                  // flow below the coherence floor
	ruleGradient                   // radiance changing below the floor
	ruleLength                     // maxLength samples
	ruleColour                     // colour past the threshold
	ruleAgree                      // flip the flow axis to the heading
	ruleFilter                     // Hertzmann's filter by curvature
	allRules      = ruleThing | ruleCoherence | ruleGradient | ruleLength |
		ruleColour | ruleAgree | ruleFilter
)

// Numbers grow uses.
const (
	// stepShare is the longest step, as a share of the radius.
	stepShare = 0.5
	// minStep is the shortest step, in reference pixels.
	minStep = 1.0
)

// stepLength is the distance of one step in pixels: half the radius,
// and never less than a pixel, so a path always moves on.
func stepLength(radius float64) float64 {
	return max(minStep, stepShare*radius)
}

// worldRadius is the radius in metres that a radius in pixels covers at
// a depth. A pixel is pixelAngle radians across, so it is linear in both.
func worldRadius(pixelAngle, pixels, depth float64) float64 {
	return pixels * pixelAngle * depth
}

// grow follows the flow from a seed, one sample per step of at most half
// the radius and at least a pixel, and stops at:
//   - a sample of another thing (render/painting's rule: same region,
//     kind and agreeing depth);
//   - flow below the coherence floor, or where the luminance gradient is
//     below the gradient floor;
//   - maxLength samples;
//   - a colour that strays past the threshold from the stroke's.
//
// Each step's direction is Hertzmann's filter: curvature times the flow
// plus one less curvature times the last direction, made a unit vector,
// with the flow axis flipped to agree with the last direction first. So
// curvature bends a path toward the flow smoothly and does not end it:
// at zero a path runs straight, at one it follows the flow exactly.
//
// The path starts at the seed, and is the seed alone where nothing
// flows. It is nil for a seed off the picture, on no sample, or for a
// missing reference or features. The reference is the layer's blurred
// one, so its reflectance is the colour the stroke follows.
//
// Attention then turns the way each step goes, by a turn that builds
// along the path (attend); turns seeds it, so a stroke's path is the same
// in every plan. The heading the flow is flipped and filtered against is
// the way the flow went, before the turn, so a path that turns past a
// right angle does not flip back.
func grow(ref painting.Reference, f *painting.Features, seed image.Point,
	radius float64, p plan, colour ok.OKLab, turns uint64) []image.Point {
	return follow(ref, f, seed, radius, p, colour, allRules, turns)
}

// walker is a path being grown: where it is, which way it heads and the
// rules it keeps to.
type walker struct {
	ref      painting.Reference
	f        *painting.Features
	thing    trace.SurfaceSample
	p        plan
	colour   ok.OKLab
	rules    rule
	step     float64
	position [2]float64
	heading  [2]float64
	headed   bool
	path     []image.Point
	// turns seeds the turn, turn is how far it has built, in radians, and
	// steps how many steps it has built over.
	turns uint64
	turn  float64
	steps int64
}

// follow is grow with a chosen set of rules.
func follow(ref painting.Reference, f *painting.Features, seed image.Point,
	radius float64, p plan, colour ok.OKLab, rules rule, turns uint64) []image.Point {
	if ref == nil || f == nil {
		return nil
	}
	sample, found := ref.At(seed.X, seed.Y)
	if !found {
		return nil
	}
	w := &walker{ref: ref, f: f, thing: sample.Hit, p: p, colour: colour,
		rules: rules, step: stepLength(radius), turns: turns,
		position: [2]float64{float64(seed.X), float64(seed.Y)},
		path:     []image.Point{seed}}
	for rules&ruleLength == 0 || len(w.path) < p.maxLength {
		if !w.advance() {
			break
		}
	}
	return w.path
}

// advance takes one step and says whether the path goes on.
func (w *walker) advance() bool {
	here := w.path[len(w.path)-1]
	direction, flows := w.direction(here)
	if !flows {
		return false
	}
	way := w.attend(direction)
	next := [2]float64{w.position[0] + way[0]*w.step,
		w.position[1] + way[1]*w.step}
	pixel := image.Pt(int(math.Round(next[0])), int(math.Round(next[1])))
	if !w.accepts(pixel) {
		return false
	}
	w.position, w.heading, w.headed = next, direction, true
	if pixel != here {
		w.path = append(w.path, pixel)
	}
	return true
}

// direction is the unit direction to step from a pixel: the flow there,
// flipped to agree with the heading and filtered toward it by curvature.
// It is false where the flow is too weak. Once flipped, the flow is never
// more than a right angle from the heading, so nothing turns a path back.
func (w *walker) direction(here image.Point) ([2]float64, bool) {
	flow, flows := w.flowAt(here)
	if !flows || !w.headed {
		return flow, flows
	}
	if flow[0]*w.heading[0]+flow[1]*w.heading[1] < 0 && w.rules&ruleAgree != 0 {
		flow = [2]float64{-flow[0], -flow[1]}
	}
	return w.filtered(flow)
}

// hatchAt is the stroke angle of the patch a path starts in, as a unit
// axis in picture pixels, down being positive: the plan's hatch, turned
// by the patch's own seeded share of hatchSpread. Every stroke seeded in
// one patch lies parallel.
func (w *walker) hatchAt() [2]float64 {
	cell := max(1, w.p.hatchPatch*w.step)
	start := w.path[0]
	column := int64(math.Floor(float64(start.X) / cell))
	row := int64(math.Floor(float64(start.Y) / cell))
	spread := w.p.hatchSpread * (2*noise.Hash2(w.p.seed, column, row) - 1)
	angle := (w.p.hatch + spread) * math.Pi / 180
	return [2]float64{math.Cos(angle), -math.Sin(angle)}
}

// flowAt is the unit flow axis at a pixel. It is false where there is no
// picture, the coherence or gradient is below its floor, or the flow has
// no length.
func (w *walker) flowAt(here image.Point) ([2]float64, bool) {
	if w.p.hatched {
		return w.hatchAt(), true
	}
	feature, found := w.f.At(here.X, here.Y)
	if !found || w.rules&ruleCoherence != 0 && feature.Coherence < w.p.coherence ||
		w.rules&ruleGradient != 0 && gradientAt(w.ref, here) < w.p.gradient {
		return [2]float64{}, false
	}
	length := math.Hypot(feature.Flow.U, feature.Flow.V)
	if length == 0 {
		return [2]float64{}, false
	}
	return [2]float64{feature.Flow.U / length, feature.Flow.V / length}, true
}

// filtered is Hertzmann's filter of a unit flow against the heading, as a
// unit vector. It is false where the two cancel.
func (w *walker) filtered(flow [2]float64) ([2]float64, bool) {
	if w.rules&ruleFilter == 0 {
		return flow, true
	}
	share := min(1, max(0, w.p.curvature))
	mixed := [2]float64{share*flow[0] + (1-share)*w.heading[0],
		share*flow[1] + (1-share)*w.heading[1]}
	length := math.Hypot(mixed[0], mixed[1])
	if length == 0 {
		return [2]float64{}, false
	}
	return [2]float64{mixed[0] / length, mixed[1] / length}, true
}

// attend turns a unit direction by the path's turn and builds the turn
// for the next step. At attention 0 it gives the direction as it is.
// Below 0 each step adds a seeded amount either way, up to the attention
// times mostTurn, so the turn wanders. Above 0 each step adds the
// attention times mostTurn, always the way the seed chose, so the path
// curls back on itself.
func (w *walker) attend(direction [2]float64) [2]float64 {
	a := w.p.attention
	if a == 0 {
		return direction
	}
	sine, cosine := math.Sincos(w.turn)
	turned := [2]float64{cosine*direction[0] - sine*direction[1],
		sine*direction[0] + cosine*direction[1]}
	if a > 0 {
		w.turn += a * mostTurn * w.side()
	} else {
		w.turn += -a * mostTurn * (2*noise.Hash(w.turns, w.steps) - 1)
	}
	w.steps++
	return turned
}

// side is the way a curling path turns, one or minus one, by its seed.
func (w *walker) side() float64 {
	if noise.Hash(w.turns, sideIndex) < sideSplit {
		return -1
	}
	return 1
}

// sideIndex and sideSplit choose a path's side from its seed, by an
// index no step uses.
const (
	sideIndex int64   = -1
	sideSplit float64 = 0.5
)

// accepts says whether a pixel may join the path: it is on the picture,
// on the seed's thing, and not past the threshold in colour.
func (w *walker) accepts(pixel image.Point) bool {
	sample, found := w.ref.At(pixel.X, pixel.Y)
	if !found {
		return false
	}
	if w.rules&ruleThing != 0 && !painting.Compatible(&w.thing, &sample.Hit) {
		return false
	}
	if w.rules&ruleColour == 0 {
		return true
	}
	return sample.Hit.Available&trace.PaintReflectance != 0 &&
		ok.Distance(pigment.Lab(sample.Reflectance), w.colour) <= w.p.threshold
}

// gradientAt is the strength of the luminance gradient of a reference's
// radiance at a pixel, per pixel, by central differences. A neighbour
// that is missing or on another thing counts as the centre, as Analyze
// reads it. It is zero where the pixel has no radiance.
func gradientAt(ref painting.Reference, at image.Point) float64 {
	centre, found := ref.At(at.X, at.Y)
	if !found || centre.Hit.Available&trace.PaintRadiance == 0 {
		return 0
	}
	own := centre.Radiance.Luminance()
	around := func(dx, dy int) float64 {
		other, there := ref.At(at.X+dx, at.Y+dy)
		if !there || !painting.Compatible(&centre.Hit, &other.Hit) ||
			other.Hit.Available&trace.PaintRadiance == 0 {
			return own
		}
		return other.Radiance.Luminance()
	}
	gx := (around(1, 0) - around(-1, 0)) / 2
	gy := (around(0, 1) - around(0, -1)) / 2
	return math.Hypot(gx, gy)
}
