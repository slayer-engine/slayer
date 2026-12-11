package hand

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// The surfaces the lift tests anchor to.
const (
	liftSurface      trace.SurfaceID = 11
	otherLiftSurface trace.SurfaceID = 12
)

// Numbers the lift tests share.
const (
	liftAngle   = 0.01 // radians a pixel covers
	liftDepth   = 10.0 // metres from the eye to the picture
	liftPixels  = 5.0  // radius of the lifted stroke, in pixels
	liftMetres  = 0.01 // metres of local space a pixel steps
	liftSeed    = 77   // the seed of a lifted stroke
	liftScale   = 2.0  // a surface twice as large as a metre
	liftBadEdge = 3    // the pixel of a path the refusal tests spoil
	liftHalf    = 0.5  // the radius at twice the scale, as a share
)

// anchored gives every sample of a picture an object-point anchor to the
// lift surface, in local space: x and z are the pixel's column and row in
// steps of liftMetres. Its normal is upward and its space has the scale.
func anchored(base imageReference, scale float64) imageReference {
	return imageReference{base.size, func(x, y int) trace.ReferenceSample {
		sample := base.texel(x, y)
		sample.Hit.Anchor = trace.Anchor{Kind: trace.AnchorObjectPoint,
			SurfaceID: liftSurface, Local: localOf(image.Pt(x, y))}
		sample.Hit.LocalNormal = upward
		sample.Hit.Space.Scale = scale
		return sample
	}}
}

// localOf is the local point an anchored picture gives a pixel.
func localOf(pixel image.Point) maths.Vec {
	return maths.V(float64(pixel.X)*liftMetres, 0, float64(pixel.Y)*liftMetres)
}

// liftBase is a picture of one grey thing at liftDepth.
func liftBase() imageReference {
	return imageReference{image.Pt(waveSize, waveSize),
		func(int, int) trace.ReferenceSample {
			return imageSurface(stepRegion, liftDepth, maths.Grey(growMean),
				maths.Grey(growMean))
		}}
}

// lifter is lift's signature, so a planted wrong version can stand in.
type lifter func(painting.Reference, []image.Point, float64, float64,
	layer, pigment.Mix, uint64) (stroke, bool)

// liftPath is the path the lift tests lift.
var liftPath = []image.Point{image.Pt(2, 3), image.Pt(4, 3), image.Pt(6, 5)}

// liftWith lifts the lift path over a picture of a scale, with a lifter.
func liftWith(lift lifter, base imageReference, scale float64) (stroke, bool) {
	paint := layer{reflectance: maths.Grey(growMean)}
	mix := pigment.Mix{Palette: chartName}
	return lift(anchored(base, scale), liftPath, liftPixels, liftAngle,
		paint, mix, liftSeed)
}

// carries says what is wrong with a lifter's stroke: it must hold the
// anchors, the surface, the facing and the seed it was given.
func carries(lift lifter) string {
	got, lifted := liftWith(lift, liftBase(), 1)
	switch {
	case !lifted || len(got.path) != len(liftPath):
		return "the path was not lifted"
	case got.surface != liftSurface:
		return "the wrong surface"
	case got.facing != upward:
		return "the facing is not the seed's local normal"
	case got.seed != liftSeed:
		return "the seed is not the one given"
	case got.opacity != strokeOpacity || got.paint.reflectance != maths.Grey(growMean):
		return "the paint or the opacity is not the one given"
	}
	for i, pixel := range liftPath {
		if got.path[i] != localOf(pixel) {
			return "a point is not the sample's Anchor.Local"
		}
	}
	return ""
}

func TestLiftKeepsTheAnchorsTheFacingAndTheSeed(t *testing.T) {
	wrongPoints := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, s uint64) (stroke, bool) {
		got, lifted := lift(ref, path, r, a, l, m, s)
		for i, pixel := range path {
			got.path[i] = maths.V(float64(pixel.X), 0, float64(pixel.Y))
		}
		return got, lifted
	}
	wrongFacing := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, s uint64) (stroke, bool) {
		got, lifted := lift(ref, path, r, a, l, m, s)
		got.facing = maths.V(0, 0, 1)
		return got, lifted
	}
	wrongSeed := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, _ uint64) (stroke, bool) {
		return lift(ref, path, r, a, l, m, 0)
	}
	told(t, "the anchors", carries(lift), carries(wrongPoints))
	told(t, "the facing", carries(lift), carries(wrongFacing))
	told(t, "the seed", carries(lift), carries(wrongSeed))
}

// radiusIn says what is wrong with the radius a lifter gives at scales
// of one, two and zero: metres over the scale, with zero counting as one.
func radiusIn(lift lifter) string {
	metres := worldRadius(liftAngle, liftPixels, liftDepth)
	one, oneOK := liftWith(lift, liftBase(), 1)
	two, twoOK := liftWith(lift, liftBase(), liftScale)
	zero, zeroOK := liftWith(lift, liftBase(), 0)
	switch {
	case !oneOK || !twoOK || !zeroOK:
		return "a stroke was refused"
	case math.Abs(one.radius-metres) > sameLight:
		return "at scale one the radius is not the metres"
	case math.Abs(two.radius-liftHalf*one.radius) > sameLight:
		return "at scale two the radius is not half"
	case zero.radius != one.radius:
		return "a scale of zero is not a scale of one"
	case zero.scale != 0 || two.scale != liftScale:
		return "the scale is not kept as the space gave it"
	}
	return ""
}

func TestLiftRadiusIsInLocalUnitsAtTheSurfacesScale(t *testing.T) {
	ignoresScale := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, s uint64) (stroke, bool) {
		got, lifted := lift(ref, path, r, a, l, m, s)
		got.radius = worldRadius(a, r, liftDepth)
		return got, lifted
	}
	zeroIsZero := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, s uint64) (stroke, bool) {
		got, lifted := lift(ref, path, r, a, l, m, s)
		first, _ := ref.At(path[0].X, path[0].Y)
		got.radius = worldRadius(a, r, liftDepth) / first.Hit.Space.Scale
		return got, lifted
	}
	told(t, "the scale", radiusIn(lift), radiusIn(ignoresScale))
	told(t, "a scale of zero", radiusIn(lift), radiusIn(zeroIsZero))
}

// refused says what is wrong with a lifter that must refuse each of
// these paths, or an empty string.
func refused(lift lifter) string {
	cases := map[string]func() (stroke, bool){
		"no path": func() (stroke, bool) {
			return lift(anchored(liftBase(), 1), nil, liftPixels, liftAngle,
				layer{}, pigment.Mix{}, 0)
		},
		"no reference": func() (stroke, bool) {
			return lift(nil, liftPath, liftPixels, liftAngle, layer{},
				pigment.Mix{}, 0)
		},
		"off the picture": func() (stroke, bool) {
			return lift(anchored(liftBase(), 1), []image.Point{image.Pt(-1, 0)},
				liftPixels, liftAngle, layer{}, pigment.Mix{}, 0)
		},
		"sky": func() (stroke, bool) {
			return liftWith(lift, imageReference{liftBase().size,
				func(int, int) trace.ReferenceSample {
					return imageSky(maths.Grey(growMean), maths.Grey(growMean))
				}}, 1)
		},
	}
	cases["negative scale"] = func() (stroke, bool) {
		return liftWith(lift, liftBase(), -1)
	}
	for name, run := range cases {
		if _, lifted := run(); lifted {
			return name + " was lifted"
		}
	}
	return refusedAnchors(lift)
}

// refusedAnchors is refused for the anchors a path may not have: none, or
// another surface's.
func refusedAnchors(lift lifter) string {
	other := func(change func(*trace.Anchor)) bool {
		ref := anchored(liftBase(), 1)
		wrapped := imageReference{ref.size, func(x, y int) trace.ReferenceSample {
			sample := ref.texel(x, y)
			if x == liftBadEdge+1 {
				change(&sample.Hit.Anchor)
			}
			return sample
		}}
		path := []image.Point{image.Pt(2, 3), image.Pt(liftBadEdge+1, 3)}
		_, lifted := lift(wrapped, path, liftPixels, liftAngle, layer{},
			pigment.Mix{}, 0)
		return lifted
	}
	if other(func(a *trace.Anchor) { a.Kind = trace.AnchorNone }) {
		return "a sample with no anchor was lifted"
	}
	if other(func(a *trace.Anchor) { a.SurfaceID = otherLiftSurface }) {
		return "a path across two surfaces was lifted"
	}
	return ""
}

func TestLiftRefusesWhatCannotBeAStroke(t *testing.T) {
	lenient := func(ref painting.Reference, path []image.Point, r, a float64,
		l layer, m pigment.Mix, s uint64) (stroke, bool) {
		got, _ := lift(ref, path, r, a, l, m, s)
		return got, true
	}
	told(t, "the refusals", refused(lift), refused(lenient))
}

func TestStrokeSeedsDifferByOrderAndByPlanSeed(t *testing.T) {
	again := strokeSeed(1, 2)
	if strokeSeed(1, 2) != again {
		t.Error("the same order and seed gave two seeds")
	}
	seen := map[uint64]bool{}
	for order := range planCandidates {
		seen[strokeSeed(1, order)] = true
	}
	if len(seen) != planCandidates {
		t.Errorf("%d orders gave %d seeds", planCandidates, len(seen))
	}
	if strokeSeed(1, 0) == strokeSeed(2, 0) {
		t.Error("two plan seeds gave one stroke seed")
	}
}

// Numbers the plan tests share.
const (
	planSide       = 48    // pixels across the plan pictures
	planDepth      = 10.0  // metres from the eye to the pictures
	planAngle      = 0.01  // radians a pixel covers
	planPeriod     = 40.0  // pixels in a period of the stripes
	planSwing      = 0.4   // swing of the stripes' grey
	planGradient   = 0.01  // gradient floor of the plan tests
	planThreshold  = 0.01  // OKLab error the plan tests leave alone
	planBlock      = 3     // pixels in a block of one colour
	planEdge       = 24    // where the first thing of a split picture ends
	planCoarse     = 8.0   // the coarse radius, in pixels
	planFine       = 4.0   // the fine radius, in pixels
	planGrid       = 0.5   // seed spacing as a share of the radius
	planLength     = 20    // samples a plan path may have
	planBudget     = 10000 // more strokes than any plan test plans
	planSeed       = 5     // the plan seed
	planCapped     = 3     // the budget of the capped plan
	planShort      = 3     // the shortest path of the minLength test
	planCandidates = 64    // orders whose seeds the seed test compares
	planBenchLimit = 0.1   // colour threshold of the benchmark
)

// planPalette is the watercolor chart the plan tests draw from.
func planPalette(t testing.TB) *pigment.Palette {
	t.Helper()
	palette, err := pigment.Lookup(chartName)
	if err != nil {
		t.Fatal(err)
	}
	return palette
}

// planPaints is the plan tests' palette as the planner's mixer: its
// nearest pigment, alone.
func planPaints(t testing.TB) mixer {
	t.Helper()
	return nearestOf{planPalette(t)}
}

// testPlan is the plan the plan tests use unless they vary a field.
func testPlan() plan {
	return plan{radii: []float64{planCoarse, planFine},
		threshold: planThreshold, minLength: 1, maxLength: planLength,
		curvature: growCurvature, coherence: coherenceFloor,
		gradient: planGradient, grid: planGrid, budget: planBudget,
		seed: planSeed}
}

// planStripes is the shade of the plan pictures' stripes: along x, a
// period of planPeriod, so that a blur of a few pixels leaves them.
func planStripes(_, y float64) float64 {
	return growMean + planSwing*math.Sin(pi2*y/planPeriod)
}

// planFlat is a picture with no stripes.
func planFlat(float64, float64) float64 { return growMean }

// planPicture is an anchored picture of shade, region and tone at a scale.
func planPicture(shade func(x, y float64) float64, region func(int) trace.RegionID,
	tone func(int) maths.Light, scale float64) imageReference {
	return anchored(imageReference{image.Pt(planSide, planSide),
		func(x, y int) trace.ReferenceSample {
			return imageSurface(region(x), planDepth,
				maths.Grey(shade(float64(x), float64(y))), tone(x))
		}}, scale)
}

// run plans over a reference with the test eye and pixel angle.
func run(t testing.TB, p plan, ref painting.Reference) ([]stroke, planStats) {
	t.Helper()
	strokes, stats, err := p.strokes(context.Background(), ref,
		maths.V(eyeX, eyeY, eyeHeight), planAngle, planPaints(t))
	if err != nil {
		t.Fatal(err)
	}
	return strokes, stats
}

// pigmentTone is a tone function of the palette's pigment nearest a colour.
func pigmentTone(t testing.TB, red, green, blue float64) func(int) maths.Light {
	light := planPalette(t).NearestLight(maths.RGB(red, green, blue))
	return func(int) maths.Light { return light }
}

// blocks is a tone function of two pigments in alternate blocks of x.
func blocks(t testing.TB) func(int) maths.Light {
	first, second := pigmentTone(t, 0.8, 0.1, 0.1), pigmentTone(t, 0.1, 0.1, 0.8)
	return func(x int) maths.Light {
		if x/planBlock%2 == 0 {
			return first(x)
		}
		return second(x)
	}
}

// text is the strokes as text, every field of every stroke, for byte
// comparisons.
func text(strokes []stroke) string { return fmt.Sprintf("%+v", strokes) }

func TestTheSameReferenceAndSeedGiveTheSameStrokesByteForByte(t *testing.T) {
	ref := planPicture(planStripes, oneThing, blocks(t), 1)
	first, _ := run(t, testPlan(), ref)
	second, _ := run(t, testPlan(), ref)
	if len(first) == 0 {
		t.Fatal("the plan gave no strokes")
	}
	same := func(a, b []stroke) string {
		if text(a) != text(b) {
			return "the strokes differ"
		}
		return ""
	}
	other := testPlan()
	other.seed++
	third, _ := run(t, other, ref)
	told(t, "the seed", same(first, second), same(first, third))
}

func TestAStrokesPigmentIsTheNearestToItsReflectanceNotItsRadiance(t *testing.T) {
	palette := planPalette(t)
	red := palette.NearestLight(maths.RGB(0.8, 0.1, 0.1))
	blue := palette.NearestLight(maths.RGB(0.1, 0.1, 0.8))
	wantMix, wrongMix := palette.Nearest(red), palette.Nearest(blue)
	if wantMix.Parts[0].Name == wrongMix.Parts[0].Name {
		t.Fatal("the reflectance and the radiance have one nearest pigment")
	}
	ref := anchored(imageReference{image.Pt(planSide, planSide),
		func(int, int) trace.ReferenceSample {
			return imageSurface(stepRegion, planDepth, blue, red)
		}}, 1)
	strokes, _ := run(t, testPlan(), ref)
	if len(strokes) == 0 {
		t.Fatal("the plan gave no strokes")
	}
	pigments := func(want pigment.Mix) string {
		for _, s := range strokes {
			if s.mix.Parts[0].Name != want.Parts[0].Name {
				return "a stroke is not of the wanted pigment"
			}
		}
		return ""
	}
	told(t, "the reflectance", pigments(wantMix), pigments(wrongMix))
}

func TestCoarseLayersComeFirstAndAFlatUniformReferenceGetsOnlyTheCoarse(t *testing.T) {
	order := func(radii ...float64) string {
		p := testPlan()
		p.radii = radii
		strokes, stats := run(t, p, planPicture(planFlat, oneThing, blocks(t), 1))
		if stats.perLayer[1] == 0 {
			return "the fine layer planned nothing"
		}
		for i := 1; i < len(strokes); i++ {
			if strokes[i].radius > strokes[i-1].radius {
				return "a coarser stroke came after a finer"
			}
		}
		return ""
	}
	told(t, "coarse first", order(planCoarse, planFine), order(planFine, planCoarse))
	uniform := func(threshold float64) string {
		p := testPlan()
		p.threshold = threshold
		ref := planPicture(planFlat, oneThing, pigmentTone(t, 0.8, 0.1, 0.1), 1)
		_, stats := run(t, p, ref)
		if stats.perLayer[0] == 0 || stats.perLayer[1] != 0 {
			return fmt.Sprintf("layers planned %v", stats.perLayer)
		}
		return ""
	}
	told(t, "the canvas's error", uniform(planThreshold), uniform(-1))
}

// crossing says what is wrong with strokes that must not cross the edge
// at planEdge: each stays on one side of it.
func crossing(strokes []stroke) string {
	if len(strokes) == 0 {
		return "the plan gave no strokes"
	}
	side := func(point maths.Vec) bool { return point.X < planEdge*liftMetres }
	for _, s := range strokes {
		for _, point := range s.path {
			if side(point) != side(s.path[0]) {
				return "a stroke crossed the edge"
			}
		}
	}
	return ""
}

func TestNoStrokeCrossesThings(t *testing.T) {
	split := func(x int) trace.RegionID {
		if x < planEdge {
			return splitRegionTwo
		}
		return splitRegionNext
	}
	tone := pigmentTone(t, 0.8, 0.1, 0.1)
	real, _ := run(t, testPlan(), planPicture(planStripes, split, tone, 1))
	planted, _ := run(t, testPlan(), planPicture(planStripes, oneThing, tone, 1))
	told(t, "the things", crossing(real), crossing(planted))
}

func TestAFlatAreaGetsOnlyStrokesOfOneSample(t *testing.T) {
	longest := func(shade func(x, y float64) float64) string {
		tone := pigmentTone(t, 0.8, 0.1, 0.1)
		strokes, _ := run(t, testPlan(), planPicture(shade, oneThing, tone, 1))
		for _, s := range strokes {
			if len(s.path) > 1 {
				return "a stroke grew across a flat area"
			}
		}
		if len(strokes) == 0 {
			return "the plan gave no strokes"
		}
		return ""
	}
	told(t, "the flat area", longest(planFlat), longest(planStripes))
}

func TestShortPathsAreDropped(t *testing.T) {
	shortest := func(minLength int) string {
		p := testPlan()
		p.minLength = minLength
		strokes, _ := run(t, p, planPicture(planStripes, oneThing,
			pigmentTone(t, 0.8, 0.1, 0.1), 1))
		if len(strokes) == 0 {
			return "the plan gave no strokes"
		}
		for _, s := range strokes {
			if len(s.path) < planShort {
				return "a short path was kept"
			}
		}
		return ""
	}
	told(t, "minLength", shortest(planShort), shortest(1))
}

func TestRadiusInLocalUnitsAtPlanScale(t *testing.T) {
	radii := func(scale float64) []float64 {
		strokes, _ := run(t, testPlan(), planPicture(planStripes, oneThing,
			blocks(t), scale))
		out := make([]float64, len(strokes))
		for i, s := range strokes {
			out[i] = s.radius
		}
		return out
	}
	one, two, zero := radii(1), radii(liftScale), radii(0)
	if len(one) == 0 || len(one) != len(two) || len(one) != len(zero) {
		t.Fatalf("strokes %d, %d, %d", len(one), len(two), len(zero))
	}
	for i := range one {
		if math.Abs(two[i]-liftHalf*one[i]) > sameLight || zero[i] != one[i] {
			t.Fatalf("stroke %d: radius %v, %v, %v at scales 1, 2, 0",
				i, one[i], two[i], zero[i])
		}
	}
}

// counter is the value of a counter in the metrics, zero before its first.
func counter(t testing.TB, name string) float64 {
	t.Helper()
	response := httptest.NewRecorder()
	observability.Handler().ServeHTTP(response,
		httptest.NewRequest(http.MethodGet, "/metrics", nil))
	for _, line := range strings.Split(response.Body.String(), "\n") {
		if text, found := strings.CutPrefix(line, name+" "); found {
			value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if err != nil {
				t.Fatal(err)
			}
			return value
		}
	}
	return 0
}

func TestTheBudgetStopsPlanningAndSaysSoOncePerPlan(t *testing.T) {
	ref := planPicture(planStripes, oneThing, blocks(t), 1)
	capped := func(budget int) string {
		p := testPlan()
		p.budget = budget
		before := counter(t, paintPlanCappedTotal)
		strokes, stats := run(t, p, ref)
		total := 0
		for _, count := range stats.perLayer {
			total += count
		}
		switch {
		case len(strokes) != planCapped || !stats.capped:
			return "the budget did not stop the plan"
		case total != len(strokes):
			return "the layers do not add up to the strokes"
		case counter(t, paintPlanCappedTotal)-before != 1:
			return "the plan did not count itself capped once"
		}
		return ""
	}
	told(t, "the budget", capped(planCapped), capped(planBudget))
	whole, stats := run(t, testPlan(), ref)
	if stats.capped || len(whole) <= planCapped {
		t.Error("the plan without a budget to meet was capped")
	}
	if len(stats.perLayer) != len(testPlan().radii) {
		t.Error("the stats have no count for a layer")
	}
}

func TestPlansAddTheirStrokesToTheMetricsOnce(t *testing.T) {
	ref := planPicture(planStripes, oneThing, blocks(t), 1)
	before := counter(t, paintStrokesTotal)
	strokes, _ := run(t, testPlan(), ref)
	counted := counter(t, paintStrokesTotal) - before
	if counted != float64(len(strokes)) || len(strokes) == 0 {
		t.Errorf("counted %v strokes of %d", counted, len(strokes))
	}
}

// endingContext is a context that ends after a number of checks, and
// counts them.
type endingContext struct {
	context.Context
	checks atomic.Int64
	until  int64
}

// Err is nil until the context has been checked until times.
func (c *endingContext) Err() error {
	if c.checks.Add(1) > c.until {
		return context.Canceled
	}
	return nil
}

func TestTheContextEndingStopsPlanning(t *testing.T) {
	ref := planPicture(planStripes, oneThing, blocks(t), 1)
	plain := &endingContext{Context: context.Background(), until: math.MaxInt64}
	if _, _, err := testPlan().strokes(plain, ref, maths.V(eyeX, eyeY, eyeHeight),
		planAngle, planPaints(t)); err != nil {
		t.Fatal(err)
	}
	total := plain.checks.Load()
	ends := func(until int64) string {
		ctx := &endingContext{Context: context.Background(), until: until}
		strokes, _, err := testPlan().strokes(ctx, ref,
			maths.V(eyeX, eyeY, eyeHeight), planAngle, planPaints(t))
		if !errors.Is(err, context.Canceled) || strokes != nil {
			return "the plan went on after its context ended"
		}
		return ""
	}
	for _, until := range []int64{0, total / 2, total - 1} {
		if problem := ends(until); problem != "" {
			t.Errorf("the context ending at check %d of %d: %s", until, total, problem)
		}
	}
	told(t, "the context", ends(0), ends(total))
}

func TestAPlanRefusesWhatItCannotRun(t *testing.T) {
	ref := planPicture(planStripes, oneThing, blocks(t), 1)
	eye := maths.V(eyeX, eyeY, eyeHeight)
	for name, change := range map[string]func(*plan){
		"no radii":  func(p *plan) { p.radii = nil },
		"no grid":   func(p *plan) { p.grid = 0 },
		"no budget": func(p *plan) { p.budget = 0 },
	} {
		p := testPlan()
		change(&p)
		if _, _, err := p.strokes(context.Background(), ref, eye, planAngle,
			planPaints(t)); err == nil {
			t.Errorf("%s: a plan was run", name)
		}
	}
	if _, _, err := testPlan().strokes(context.Background(), nil, eye, planAngle,
		planPaints(t)); err == nil {
		t.Error("a plan was run without a reference")
	}
	if _, _, err := testPlan().strokes(context.Background(), ref, eye, planAngle,
		nil); err == nil {
		t.Error("a plan was run without a palette")
	}
	if _, _, err := testPlan().strokes(context.Background(), ref, eye, 0,
		planPaints(t)); err == nil {
		t.Error("a plan was run with no pixel angle")
	}
}

// BenchmarkStrokes plans a 640 by 480 reference: the whole plan at four
// radii, and each radius alone on a blank canvas.
func BenchmarkStrokes(b *testing.B) {
	ref := anchored(benchPicture(), 1)
	palette := planPaints(b)
	eye := maths.V(eyeX, eyeY, eyeHeight)
	radii := []float64{32, 16, 8, 4}
	runRadii := func(b *testing.B, radii []float64) {
		p := testPlan()
		p.radii, p.threshold, p.gradient = radii, planBenchLimit, growGradient
		b.ReportAllocs()
		var count int
		for range b.N {
			strokes, _, err := p.strokes(context.Background(), ref, eye,
				planAngle, palette)
			if err != nil {
				b.Fatal(err)
			}
			count = len(strokes)
		}
		b.ReportMetric(float64(count), "strokes/op")
	}
	b.Run("whole", func(b *testing.B) { runRadii(b, radii) })
	for _, radius := range radii {
		b.Run(radiusName(radius), func(b *testing.B) {
			runRadii(b, []float64{radius})
		})
	}
}
