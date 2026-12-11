package hand

import (
	"context"
	"image"
	"math"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// Numbers the grow tests share. The pictures are waveSize pixels across,
// of stripes along x whose radiance changes with y.
const (
	growMean         = 0.5   // mean grey of a stripe picture
	growSwing        = 0.25  // swing of a stripe picture's grey
	growRadius       = 4.0   // radius of a test path, so a step of 2 pixels
	growMaxLength    = 100   // samples: more than any test path reaches
	growGradient     = 0.02  // gradient floor of the tests, per pixel
	growThreshold    = 5.0   // a colour threshold nothing reaches
	growCurvature    = 0.5   // curvature of the tests that do not vary it
	growRow          = 6     // a row on a slope of the stripes
	growCentre       = 32    // the middle of a stripe picture
	growStripeLeft   = 20    // where the first thing of a strip begins
	growStripeRight  = 44    // where it ends
	growRingRadius   = 18    // pixels from the centre to the ring seed
	growRingLength   = 20    // samples a ring path may have
	growShortLength  = 5     // samples a short path is allowed
	growTone         = 0.2   // grey of the reflectance at the left edge
	growToneSlope    = 0.005 // grey the reflectance gains a pixel
	growColourLimit  = 0.03  // OKLab distance the colour test allows
	growNoise        = 1e-6  // swing of the noise a flat area carries
	growTilt         = 0.5   // pixels the tilted stripes wander
	growTiltPeriod   = 24.0  // pixels in a wander
	growTiltLength   = 10    // samples a tilted path is allowed
	growStepRadius   = 8.0   // radius for the step test
	growStepSlack    = 1.5   // pixels a rounded step may differ by
	growSeedSpacing  = 8     // pixels between the benchmark's seeds
	growBenchLength  = 40    // samples a benchmark path is allowed
	growBenchRadius  = 4.0   // radius of a benchmark path
	growBenchLimit   = 0.2   // colour threshold of the benchmark
	growBenchFloor   = 0.2   // coherence floor of the benchmark
	growSilhouette   = 5.0   // stamp radius at the silhouette, in pixels
	growSilhouetteAt = 14    // the seed of the silhouette stamp, in x
	growWorldAngle   = 0.01  // radians a pixel covers
	growWorldPixels  = 7.0   // pixels in the world-radius test
	growWorldDepth   = 12.0  // metres in the world-radius test
	// growTurns seeds the turn of a test path; at attention 0 it does
	// nothing.
	growTurns uint64 = 0x7e57
)

// Numbers the filter tests share.
const (
	growStraightLength = 3    // samples a straight path must have
	growStraightSway   = 1    // pixels a straight path may stray sideways
	growRoundSway      = 10   // pixels a path round a ring strays at least
	growMixCurvature   = 0.25 // curvature of the filter test
	growHalf           = 0.5  // curvature at which opposite vectors cancel
	growHeadingX       = 0.6  // x of the heading of the filter test
	growHeadingY       = 0.8  // y of it, so that (x, y) is a unit vector
)

// growPlan is the plan the grow tests use unless they vary a field.
func growPlan() plan {
	return plan{threshold: growThreshold, maxLength: growMaxLength,
		curvature: growCurvature, coherence: coherenceFloor,
		gradient: growGradient}
}

// stripes is a picture of waveSize pixels across whose radiance is shade
// of the pixel, whose region is region of x and whose reflectance is the
// grey tone of x.
func stripes(shade func(x, y float64) float64, region func(x int) trace.RegionID,
	tone func(x int) float64) imageReference {
	return imageReference{image.Pt(waveSize, waveSize),
		func(x, y int) trace.ReferenceSample {
			return imageSurface(region(x), stepDepth,
				maths.Grey(shade(float64(x), float64(y))), maths.Grey(tone(x)))
		}}
}

// oneThing is the region of a picture that is all one thing.
func oneThing(int) trace.RegionID { return stepRegion }

// steadyTone is the reflectance of a picture of one colour.
func steadyTone(int) float64 { return growMean }

// horizontal is the stripes along x: radiance changes with y.
func horizontal(_, y float64) float64 {
	return growMean + growSwing*math.Sin(pi2*y/wavePeriod)
}

// growFrom grows a path from a seed over a reference, with the colour of
// the seed's reflectance and the rules given.
func growFrom(t *testing.T, ref painting.Reference, seed image.Point,
	p plan, rules rule) []image.Point {
	t.Helper()
	features, err := painting.Analyze(context.Background(), ref,
		maths.V(eyeX, eyeY, eyeHeight))
	if err != nil {
		t.Fatal(err)
	}
	sample, _ := ref.At(seed.X, seed.Y)
	return follow(ref, features, seed, growRadius, p,
		pigment.Lab(sample.Reflectance), rules, growTurns)
}

// told fails a test when the real version has a problem or the planted
// wrong version has none.
func told(t *testing.T, what, real, planted string) {
	t.Helper()
	if real != "" {
		t.Errorf("%s: %s", what, real)
	}
	if planted == "" {
		t.Errorf("the planted version without %s was not told apart", what)
	}
}

// stayedInStrip says what is wrong with a path that should run along a
// strip of one thing, or an empty string: it must leave its row by at
// most a pixel, stay inside the strip and end beside an edge.
func stayedInStrip(path []image.Point) string {
	if len(path) < 2 {
		return "the path did not grow"
	}
	for _, point := range path {
		if point.X < growStripeLeft || point.X >= growStripeRight {
			return "the path left its thing"
		}
		if absPixels(point.Y-growRow) > 1 {
			return "the path left its stripe"
		}
	}
	last := path[len(path)-1].X
	if last < growStripeRight-growRadius && last > growStripeLeft+growRadius {
		return "the path stopped away from the edge"
	}
	return ""
}

func TestAPathGrowsAlongStripesAndStopsAtAnotherThing(t *testing.T) {
	strip := func(x int) trace.RegionID {
		if x >= growStripeLeft && x < growStripeRight {
			return splitRegionTwo
		}
		return splitRegionNext
	}
	ref := stripes(horizontal, strip, steadyTone)
	seed := image.Pt(growCentre, growRow)
	real := growFrom(t, ref, seed, growPlan(), allRules)
	planted := growFrom(t, ref, seed, growPlan(), allRules&^ruleThing)
	told(t, "the other-thing rule", stayedInStrip(real), stayedInStrip(planted))
}

// ring is a picture of rings round the middle, so the flow turns.
func ring(x, y float64) float64 {
	return growMean + growSwing*math.Sin(pi2*math.Hypot(x-growCentre,
		y-growCentre)/wavePeriod)
}

// ringPath grows from a seed on a ring with a curvature and rules.
func ringPath(t *testing.T, curvature float64, rules rule) []image.Point {
	p := growPlan()
	p.curvature, p.maxLength = curvature, growRingLength
	return growFrom(t, stripes(ring, oneThing, steadyTone),
		image.Pt(growCentre+growRingRadius, growCentre), p, rules)
}

// sideways is how far a path strays from the column of its first sample.
func sideways(path []image.Point) int {
	most := 0
	for _, point := range path {
		most = max(most, absPixels(point.X-path[0].X))
	}
	return most
}

func TestCurvatureFiltersEachStepTowardTheFlow(t *testing.T) {
	straight := func(path []image.Point) string {
		if len(path) < growStraightLength {
			return "the path did not grow"
		}
		if sideways(path) > growStraightSway {
			return "a path of no curvature bent toward the flow"
		}
		return ""
	}
	told(t, "the filter at no curvature", straight(ringPath(t, 0, allRules)),
		straight(ringPath(t, 0, allRules&^ruleFilter)))
	round := func(path []image.Point) string {
		if len(path) != growRingLength {
			return "a path of full curvature stopped at a turn"
		}
		if sideways(path) < growRoundSway {
			return "a path of full curvature did not follow the ring"
		}
		return ""
	}
	told(t, "the filter at full curvature", round(ringPath(t, 1, allRules)),
		round(ringPath(t, 0, allRules)))
}

// headedWalker is a walker over horizontal stripes, headed a way, whose
// direction at a pixel on a slope can be read.
func headedWalker(t *testing.T, rules rule, curvature float64,
	heading [2]float64) *walker {
	t.Helper()
	ref := stripes(horizontal, oneThing, steadyTone)
	features, err := painting.Analyze(context.Background(), ref,
		maths.V(eyeX, eyeY, eyeHeight))
	if err != nil {
		t.Fatal(err)
	}
	p := growPlan()
	p.curvature = curvature
	return &walker{ref: ref, f: features, p: p, rules: rules,
		heading: heading, headed: true}
}

// slope is the pixel the walker tests read: on a slope of the stripes.
var slope = image.Pt(growCentre, growRow)

func TestTheFilterMixesFlowAndHeadingByCurvature(t *testing.T) {
	heading := [2]float64{growHeadingX, growHeadingY}
	first := headedWalker(t, allRules, growMixCurvature, heading)
	first.headed = false
	flow, _ := first.direction(slope)
	if flow[0]*heading[0]+flow[1]*heading[1] < 0 {
		flow = [2]float64{-flow[0], -flow[1]}
	}
	want := [2]float64{
		growMixCurvature*flow[0] + (1-growMixCurvature)*heading[0],
		growMixCurvature*flow[1] + (1-growMixCurvature)*heading[1]}
	length := math.Hypot(want[0], want[1])
	want = [2]float64{want[0] / length, want[1] / length}
	mixes := func(rules rule) string {
		got, flows := headedWalker(t, rules, growMixCurvature,
			heading).direction(slope)
		if !flows || math.Abs(got[0]-want[0]) > sameLight ||
			math.Abs(got[1]-want[1]) > sameLight {
			return "the direction is not the filter's"
		}
		return ""
	}
	told(t, "the filter", mixes(allRules), mixes(allRules&^ruleFilter))
}

// With the axis flipped to agree, a flow is never more than a right angle
// from the heading, so a path is never stopped for turning back; only with
// the flip taken away can the filter meet a flow and heading that cancel,
// and then it gives no direction.
func TestAFlowAgainstTheHeadingGoesOnAndCancellingVectorsGiveNoDirection(t *testing.T) {
	first := headedWalker(t, allRules, growMixCurvature, [2]float64{1, 0})
	first.headed = false
	flow, _ := first.direction(slope)
	against := [2]float64{-flow[0], -flow[1]}
	if _, flows := headedWalker(t, allRules, growMixCurvature, against).
		direction(slope); !flows {
		t.Error("a flow whose axis agrees with the heading was stopped")
	}
	if _, flows := headedWalker(t, allRules&^ruleAgree, growHalf, against).
		direction(slope); flows {
		t.Error("a filter of cancelling vectors gave a direction")
	}
}

func TestAPathStopsAtMaxLength(t *testing.T) {
	p := growPlan()
	p.maxLength = growShortLength
	ref := stripes(horizontal, oneThing, steadyTone)
	seed := image.Pt(growCentre, growRow)
	exact := func(rules rule) string {
		if got := len(growFrom(t, ref, seed, p, rules)); got != growShortLength {
			return "the path has the wrong length"
		}
		return ""
	}
	told(t, "the length rule", exact(allRules), exact(allRules&^ruleLength))
}

// colourSlope is a reflectance that brightens along x.
func colourSlope(x int) float64 { return growTone + growToneSlope*float64(x) }

func TestAPathStopsWhereTheColourStrays(t *testing.T) {
	ref := stripes(horizontal, oneThing, colourSlope)
	seed := image.Pt(growCentre, growRow)
	start := pigment.Lab(maths.Grey(colourSlope(growCentre)))
	kept := func(rules rule) string {
		p := growPlan()
		p.threshold = growColourLimit
		path := growFrom(t, ref, seed, p, rules)
		if len(path) < 2 {
			return "the path did not grow"
		}
		for _, point := range path {
			grey := maths.Grey(colourSlope(point.X))
			if ok.Distance(pigment.Lab(grey), start) > growColourLimit {
				return "the colour strayed past the threshold"
			}
		}
		return ""
	}
	told(t, "the colour rule", kept(allRules), kept(allRules&^ruleColour))
}

func TestAFlatAreaGrowsNothing(t *testing.T) {
	noise := func(_, y float64) float64 {
		return growMean + growNoise*math.Sin(pi2*y/wavePeriod)
	}
	flat := func(float64, float64) float64 { return growMean }
	seed := image.Pt(growCentre, growRow)
	for name, shade := range map[string]func(x, y float64) float64{
		"noise": noise, "flat": flat} {
		ref := stripes(shade, oneThing, steadyTone)
		if got := growFrom(t, ref, seed, growPlan(), allRules); len(got) != 1 {
			t.Errorf("%s: a flat area grew %d samples", name, len(got))
		}
	}
	ref := stripes(noise, oneThing, steadyTone)
	grown := func(rules rule) string {
		if len(growFrom(t, ref, seed, growPlan(), rules)) > 1 {
			return "a path grew in a flat area"
		}
		return ""
	}
	told(t, "the gradient floor", grown(allRules), grown(allRules&^ruleGradient))
}

// tilted is stripes that wander in y along x, so the sign of the flow
// axis changes where the wander turns.
func tilted(x, y float64) float64 {
	wander := growTilt * math.Sin(pi2*x/growTiltPeriod)
	return growMean + growSwing*math.Sin(pi2*(y+wander)/wavePeriod)
}

// steady says what is wrong with a path that should run one way along x
// for the whole of growTiltLength samples, or an empty string.
func steady(path []image.Point) string {
	if len(path) != growTiltLength {
		return "the path stopped short"
	}
	for i := 2; i < len(path); i++ {
		before, after := path[i-1].X-path[i-2].X, path[i].X-path[i-1].X
		if before*after <= 0 {
			return "the path reversed"
		}
	}
	return ""
}

func TestFlowAxesFlippingSignDoNotReverseThePath(t *testing.T) {
	p := growPlan()
	p.maxLength = growTiltLength
	ref := stripes(tilted, oneThing, steadyTone)
	seed := image.Pt(growCentre, growRow)
	run := func(rules rule) string {
		return steady(growFrom(t, ref, seed, p, rules))
	}
	told(t, "the axis flip", run(allRules), run(allRules&^ruleAgree))
}

// stepProblem says what is wrong with a step length for a radius, or an
// empty string: a step is at most half the radius and at least a pixel.
func stepProblem(step func(radius float64) float64) string {
	for _, radius := range []float64{0.5, 1, 2, 8, 40} {
		got := step(radius)
		if got < minStep {
			return "a step shorter than a pixel"
		}
		if got > max(minStep, radius/2) {
			return "a step longer than half the radius"
		}
	}
	return ""
}

func TestStepsAreAtMostHalfARadiusAndAtLeastAPixel(t *testing.T) {
	told(t, "the step bounds", stepProblem(stepLength),
		stepProblem(func(radius float64) float64 { return radius }))
	if stepProblem(func(radius float64) float64 { return radius / 2 }) == "" {
		t.Error("the planted half-radius step with no floor was not told apart")
	}
	ref := stripes(horizontal, oneThing, steadyTone)
	path := growFrom(t, ref, image.Pt(growCentre, growRow), growPlan(), allRules)
	for i := 1; i < len(path); i++ {
		step := math.Hypot(float64(path[i].X-path[i-1].X),
			float64(path[i].Y-path[i-1].Y))
		if step < minStep || step > stepLength(growRadius)+growStepSlack {
			t.Fatalf("a step of %v pixels at radius %v", step, growRadius)
		}
	}
}

// worldProblem says what is wrong with a world radius that must be
// linear in pixel angle, pixels and depth, or an empty string.
func worldProblem(world func(angle, pixels, depth float64) float64) string {
	base := world(growWorldAngle, growWorldPixels, growWorldDepth)
	switch {
	case !(base > 0):
		return "the radius is not positive"
	case math.Abs(world(2*growWorldAngle, growWorldPixels, growWorldDepth)-2*base) > sameLight:
		return "not linear in the pixel angle"
	case math.Abs(world(growWorldAngle, 2*growWorldPixels, growWorldDepth)-2*base) > sameLight:
		return "not linear in pixels"
	case math.Abs(world(growWorldAngle, growWorldPixels, 2*growWorldDepth)-2*base) > sameLight:
		return "not linear in depth"
	}
	return ""
}

func TestWorldRadiusIsLinearInDepthAndPixels(t *testing.T) {
	told(t, "linearity in pixels", worldProblem(worldRadius),
		worldProblem(func(angle, pixels, depth float64) float64 {
			return angle * pixels * pixels * depth
		}))
	if worldProblem(func(angle, pixels, depth float64) float64 {
		return angle * pixels * depth * depth
	}) == "" {
		t.Error("the planted radius squared in depth was not told apart")
	}
	if got, want := worldRadius(growWorldAngle, growWorldPixels, growWorldDepth),
		growWorldAngle*growWorldPixels*growWorldDepth; math.Abs(got-want) > sameLight {
		t.Errorf("world radius is %v, want %v", got, want)
	}
}

func TestAStampAtASilhouetteLeavesTheOtherThingsErrorUntouched(t *testing.T) {
	left, right := maths.RGB(0.8, 0.2, 0.2), maths.RGB(0.1, 0.3, 0.9)
	source := imageReference{image.Pt(canvasSide, canvasSide),
		func(x, y int) trace.ReferenceSample {
			if x < edgeSide {
				return imageSurface(splitRegionTwo, splitDepth, left, left)
			}
			return imageSurface(splitRegionNext, splitDepth, right, right)
		}}
	target, err := blur(context.Background(), source, 1)
	if err != nil {
		t.Fatal(err)
	}
	seed := []image.Point{image.Pt(growSilhouetteAt, edgeProbeY)}
	probe := image.Pt(edgeSide+errorRadius, edgeProbeY)
	blank := newCanvas(target.size)
	untouched := func(lay func(*canvas)) bool {
		laid := newCanvas(target.size)
		lay(laid)
		return laid.error(target, probe.X, probe.Y, 1) ==
			blank.error(target, probe.X, probe.Y, 1)
	}
	colour := pigment.Lab(left)
	if !untouched(func(c *canvas) {
		c.stamp(target, seed, growSilhouette, colour)
	}) {
		t.Error("a stamp changed the error of the other thing")
	}
	if untouched(func(c *canvas) {
		c.disc(seed[0], growSilhouette, colour,
			func(image.Point) bool { return true })
	}) {
		t.Error("the planted stamp across things was not told apart")
	}
	laid := newCanvas(target.size)
	laid.stamp(target, seed, growSilhouette, colour)
	if laid.error(target, growSilhouetteAt, edgeProbeY, 1) >=
		blank.error(target, growSilhouetteAt, edgeProbeY, 1) {
		t.Error("the stamp did not lower the error on its own thing")
	}
}

// BenchmarkGrow grows a path from a seed every growSeedSpacing pixels of
// a 640 by 480 reference, with the features read once outside the timer.
func BenchmarkGrow(b *testing.B) {
	ref := benchPicture()
	features, err := painting.Analyze(context.Background(), ref,
		maths.V(eyeX, eyeY, eyeHeight))
	if err != nil {
		b.Fatal(err)
	}
	p := plan{threshold: growBenchLimit, maxLength: growBenchLength,
		curvature: growCurvature, coherence: growBenchFloor,
		gradient: growGradient}
	var seeds []image.Point
	for y := 0; y < benchHeight; y += growSeedSpacing {
		for x := 0; x < benchWidth; x += growSeedSpacing {
			seeds = append(seeds, image.Pt(x, y))
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		for _, seed := range seeds {
			sample, _ := ref.At(seed.X, seed.Y)
			grow(ref, features, seed, growBenchRadius, p,
				pigment.Lab(sample.Reflectance), growTurns)
		}
	}
	b.ReportMetric(float64(len(seeds)), "seeds/op")
}
