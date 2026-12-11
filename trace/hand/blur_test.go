package hand

import (
	"context"
	"image"
	"math"
	"sync/atomic"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
)

// imageReference is a fake reference: a size and a function that gives
// the sample at each pixel. It is used only through painting.Reference.
type imageReference struct {
	size  image.Point
	texel func(x, y int) trace.ReferenceSample
}

// Size is the size of the fake picture.
func (r imageReference) Size() image.Point { return r.size }

// At is the fake sample at a pixel, false off the picture or for a
// missing hit.
func (r imageReference) At(x, y int) (trace.ReferenceSample, bool) {
	if !image.Pt(x, y).In(image.Rectangle{Max: r.size}) {
		return trace.ReferenceSample{}, false
	}
	sample := r.texel(x, y)
	return sample, sample.Hit.Kind != trace.HitMissing
}

// imageChannels is what every fake sample carries.
const imageChannels = trace.PaintRadiance | trace.PaintReflectance

// imageSurface is a surface sample of a region at a depth.
func imageSurface(region trace.RegionID, depth float64, light,
	colour maths.Light) trace.ReferenceSample {
	return trace.ReferenceSample{
		Hit: trace.SurfaceSample{Kind: trace.HitSurface, Region: region,
			Depth: depth, Available: imageChannels},
		Radiance: light, Reflectance: colour,
	}
}

// imageSky is a sky sample of the sky region.
func imageSky(light, colour maths.Light) trace.ReferenceSample {
	return trace.ReferenceSample{
		Hit: trace.SurfaceSample{Kind: trace.HitSky, Region: 1,
			Depth: math.Inf(1), Available: imageChannels},
		Radiance: light, Reflectance: colour,
	}
}

// Sizes, radii and tolerances the tests share.
const (
	splitWidth      = 24   // pixels across a picture of two things
	splitHeight     = 8    // pixels down a picture of two things
	splitEdge       = 12   // where the first thing ends
	blurTestRadius  = 4    // reference pixels
	sameLight       = 1e-9 // lights this close are the same
	coherenceFloor  = 0.2  // flow below this coherence is no flow
	wavePeriod      = 12.0 // pixels in a period of a test pattern
	waveSize        = 64   // pixels across a test pattern
	waveMargin      = 8    // pixels at the edge a flow test skips
	waveStep        = 3    // pixels between the points a flow test reads
	alongStripes    = 0.1  // most a flow may stray across stripes
	ringStray       = 0.3  // most a ring's flow may stray from tangent
	flowCoherence   = 0.5  // least coherence on a clear pattern
	stripeCoherence = 0.9  // least coherence on a pure stripe
	blendLow        = 0.05 // a blended step is more than this
	blendHigh       = 0.95 // and less than this
	benchWidth      = 640  // pixels across the benchmark picture
	benchHeight     = 480  // pixels down the benchmark picture
	benchRegionEdge = 400  // where the benchmark's second thing begins
	benchDepthA     = 10.0 // depth of the benchmark's first thing
	benchDepthB     = 25.0 // depth of its second
	ringAngles      = 12   // directions a ring test reads
	ringFirstRadius = 14   // the nearest ring read, in pixels
	ringStepRadius  = 6    // pixels between rings read
	ringRings       = 3    // number of rings read
	eyeHeight       = 5.0  // how far the test eye is from the picture
	flatLeft        = 0.3  // grey of the left of a flat test
	flatRight       = 0.9  // grey of the right
	flatWidth       = 32   // pixels across a flat test
	flatHeight      = 16   // pixels down a flat test
	flatEdge        = 16   // where the flat left thing ends
	identityRadius  = 0.0  // a blur that changes nothing
	narrowRadius    = 3.0  // a blur that is narrow
	stepSide        = 24   // pixels across the step picture
	stepEdge        = 12   // where its step is
	stepProbe       = 11   // the pixel beside the step
	stepFar         = 5    // a pixel far from the step
	stepDepth       = 10.0 // depth of the step picture
	stepRegion      = 2    // region of the step picture
	splitDepth      = 10.0 // depth of the first thing in a split
	splitFarDepth   = 20.0 // depth of the second thing, in the depth split
	splitRegionTwo  = 2    // the first region of a split
	splitRegionNext = 3    // the second region of a split
	skyRegion       = 1    // the region of the sky
	benchRegion     = 2    // region of the benchmark's first thing
	benchRegionNext = 3    // region of its second
	benchPeriod     = 17.0 // period of the benchmark's pattern
	benchSecondGrey = 0.4  // grey of the benchmark's second thing
	benchFirstGrey  = 0.5  // base of the benchmark's first
	benchSwing      = 0.25 // swing of the benchmark's pattern
	pi2             = 2 * math.Pi
	mixedAtMost     = 0   // pixels a good blur changes in a split
	halfShare       = 2   // half
	rowAfterInit    = 1   // the context check before the first row
	cancelledCalls  = 0   // calls a cancelled blur may make
	minWrongMixed   = 1   // pixels a wrong blur must change to be seen
	eyeX            = 0.0 // eye position
	eyeY            = 0.0 // eye position
)

// differs reports whether two lights are not the same.
func differs(a, b maths.Light) bool {
	return math.Abs(a.R-b.R) > sameLight || math.Abs(a.G-b.G) > sameLight ||
		math.Abs(a.B-b.B) > sameLight
}

// countMixed is the number of pixels where a picture's radiance or
// reflectance is not the source's: in a picture of flat things, a blur
// that kept to one thing changes none.
func countMixed(got, source painting.Reference) int {
	mixed := 0
	size := source.Size()
	for y := range size.Y {
		for x := range size.X {
			a, _ := got.At(x, y)
			b, _ := source.At(x, y)
			if differs(a.Radiance, b.Radiance) ||
				differs(a.Reflectance, b.Reflectance) {
				mixed++
			}
		}
	}
	return mixed
}

// plainBlur is the planted wrong blur: a box over every found pixel,
// whatever it is.
type plainBlur struct {
	source painting.Reference
	reach  int
}

// Size is the source's size.
func (p plainBlur) Size() image.Point { return p.source.Size() }

// At is the source's sample with radiance and reflectance averaged over
// the box, across things.
func (p plainBlur) At(x, y int) (trace.ReferenceSample, bool) {
	centre, found := p.source.At(x, y)
	if !found {
		return centre, false
	}
	var light, colour maths.Light
	count := 0.0
	for dy := -p.reach; dy <= p.reach; dy++ {
		for dx := -p.reach; dx <= p.reach; dx++ {
			if tap, ok := p.source.At(x+dx, y+dy); ok {
				light, colour = light.Add(tap.Radiance), colour.Add(tap.Reflectance)
				count++
			}
		}
	}
	centre.Radiance, centre.Reflectance = light.Scale(1/count), colour.Scale(1/count)
	return centre, true
}

// splitPicture is two flat things side by side.
func splitPicture(left, right trace.ReferenceSample) imageReference {
	return imageReference{image.Pt(splitWidth, splitHeight),
		func(x, y int) trace.ReferenceSample {
			if x < splitEdge {
				return left
			}
			return right
		}}
}

func TestBlurNeverMixesThings(t *testing.T) {
	red, blue := maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	cases := map[string]imageReference{
		"region": splitPicture(
			imageSurface(splitRegionTwo, splitDepth, red, red),
			imageSurface(splitRegionNext, splitDepth, blue, blue)),
		"depth": splitPicture(
			imageSurface(splitRegionTwo, splitDepth, red, red),
			imageSurface(splitRegionTwo, splitFarDepth, blue, blue)),
		"kind": splitPicture(
			imageSurface(skyRegion, splitDepth, red, red), imageSky(blue, blue)),
	}
	for name, source := range cases {
		got, err := blur(context.Background(), source, blurTestRadius)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if mixed := countMixed(got, source); mixed != mixedAtMost {
			t.Errorf("%s: the blur mixed %d pixels across things", name, mixed)
		}
		wrong := plainBlur{source, blurTestRadius}
		if countMixed(wrong, source) < minWrongMixed {
			t.Errorf("%s: the planted blur across things went unseen", name)
		}
	}
}

// stepPicture has radiance stepping in x and reflectance stepping in y,
// all on one thing.
func stepPicture() imageReference {
	return imageReference{image.Pt(stepSide, stepSide),
		func(x, y int) trace.ReferenceSample {
			light, colour := 0.0, 0.0
			if x >= stepEdge {
				light = 1
			}
			if y >= stepEdge {
				colour = 1
			}
			return imageSurface(stepRegion, stepDepth, maths.Grey(light),
				maths.Grey(colour))
		}}
}

// blendsRadianceAt reports whether the radiance beside the step is
// between the two sides, and the reflectance, far from its own step, is
// the flat value.
func blendsRadianceAt(ref painting.Reference) bool {
	beside, _ := ref.At(stepProbe, stepFar)
	return beside.Radiance.R > blendLow && beside.Radiance.R < blendHigh &&
		beside.Reflectance.R == 0
}

func TestBlurAveragesWithinOneThingAndKeepsChannelsApart(t *testing.T) {
	source := stepPicture()
	got, err := blur(context.Background(), source, narrowRadius)
	if err != nil {
		t.Fatal(err)
	}
	if !blendsRadianceAt(got) {
		t.Error("the blur did not blend radiance across a step on one thing")
	}
	across, _ := got.At(stepFar, stepProbe)
	if across.Reflectance.R <= blendLow || across.Reflectance.R >= blendHigh ||
		across.Radiance.R != 0 {
		t.Errorf("reflectance beside its step is %v, radiance %v",
			across.Reflectance, across.Radiance)
	}
	hit, _ := got.At(stepProbe, stepFar)
	want, _ := source.At(stepProbe, stepFar)
	if hit.Hit != want.Hit {
		t.Error("the blurred Hit is not the centre's Hit")
	}
	same, err := blur(context.Background(), source, identityRadius)
	if err != nil || blendsRadianceAt(same) || countMixed(same, source) != 0 {
		t.Errorf("a blur of radius zero changed the picture: %v", err)
	}
}

// countingReference counts the calls to At.
type countingReference struct {
	painting.Reference
	calls int
}

// At counts the call and passes it on.
func (c *countingReference) At(x, y int) (trace.ReferenceSample, bool) {
	c.calls++
	return c.Reference.At(x, y)
}

// countdownContext is a context whose Err fails after a number of
// calls.
type countdownContext struct {
	context.Context
	left atomic.Int64
}

// countdown is a context that lets some calls to Err pass.
func countdown(calls int64) *countdownContext {
	made := &countdownContext{Context: context.Background()}
	made.left.Store(calls)
	return made
}

// Err is nil until the countdown runs out, then context.Canceled.
func (c *countdownContext) Err() error {
	if c.left.Add(-1) < 0 {
		return context.Canceled
	}
	return nil
}

func TestBlurStopsWhenTheContextEnds(t *testing.T) {
	source := stepPicture()
	area := stepSide * stepSide
	done, cancel := context.WithCancel(context.Background())
	cancel()
	counted := &countingReference{Reference: source}
	if _, err := blur(done, counted, narrowRadius); err == nil ||
		counted.calls != cancelledCalls {
		t.Errorf("a cancelled blur read %d pixels, error %v", counted.calls, err)
	}
	counted = &countingReference{Reference: source}
	halfway := countdown(rowAfterInit + stepSide/halfShare)
	if _, err := blur(halfway, counted, narrowRadius); err == nil ||
		counted.calls >= area/halfShare+stepSide {
		t.Errorf("a blur cancelled while reading read %d of %d pixels, error %v",
			counted.calls, area, err)
	}
	averaging := countdown(rowAfterInit + stepSide + stepSide/halfShare)
	if _, err := blur(averaging, source, narrowRadius); err == nil {
		t.Error("a blur cancelled while averaging went on")
	}
	counted = &countingReference{Reference: source}
	if _, err := blur(context.Background(), counted, narrowRadius); err != nil ||
		counted.calls < area/halfShare+stepSide {
		t.Errorf("planted blur that ignores the context was not told apart: "+
			"%d calls, error %v", counted.calls, err)
	}
}

func TestBlurRefuses(t *testing.T) {
	source := stepPicture()
	for _, radius := range []float64{-1, math.NaN(), math.Inf(1), maxBlurRadius + 1} {
		if _, err := blur(context.Background(), source, radius); err == nil {
			t.Errorf("blur took a radius of %v", radius)
		}
	}
	if _, err := blur(context.Background(), nil, 1); err == nil {
		t.Error("blur took a nil reference")
	}
	empty := imageReference{size: image.Pt(0, 3)}
	if _, err := blur(context.Background(), empty, 1); err == nil {
		t.Error("blur took an empty picture")
	}
}

// wave is a picture of one thing whose radiance is a function of the
// pixel, grey.
func wave(shade func(x, y float64) float64) imageReference {
	return imageReference{image.Pt(waveSize, waveSize),
		func(x, y int) trace.ReferenceSample {
			grey := maths.Grey(shade(float64(x), float64(y)))
			return imageSurface(stepRegion, stepDepth, grey, grey)
		}}
}

// analyse blurs a reference and reads the blurred picture's features.
func analyse(t *testing.T, ref painting.Reference, radius float64) *painting.Features {
	t.Helper()
	b, err := blur(context.Background(), ref, radius)
	if err != nil {
		t.Fatal(err)
	}
	features, err := painting.Analyze(context.Background(), b,
		maths.V(eyeX, eyeY, eyeHeight))
	if err != nil {
		t.Fatal(err)
	}
	return features
}

// flowsAlongStripes reports whether, over the middle of a vertical
// stripe picture, the flow runs along the stripes and is coherent.
func flowsAlongStripes(features *painting.Features) bool {
	for y := waveMargin; y < waveSize-waveMargin; y += waveStep {
		for x := waveMargin; x < waveSize-waveMargin; x += waveStep {
			f, _ := features.At(x, y)
			if f.Coherence < stripeCoherence || math.Abs(f.Flow.U) > alongStripes ||
				math.Abs(f.Flow.V) < 1-alongStripes {
				return false
			}
		}
	}
	return true
}

// flowsAroundRing reports whether, on rings about the middle, the flow
// is tangent and coherent.
func flowsAroundRing(features *painting.Features) bool {
	middle := float64(waveSize / halfShare)
	for ring := range ringRings {
		reach := float64(ringFirstRadius + ring*ringStepRadius)
		for k := range ringAngles {
			sn, cs := math.Sincos(pi2 * float64(k) / ringAngles)
			x, y := int(math.Round(middle+reach*cs)), int(math.Round(middle+reach*sn))
			radialX, radialY := float64(x)-middle, float64(y)-middle
			length := math.Hypot(radialX, radialY)
			f, _ := features.At(x, y)
			along := (f.Flow.U*radialX + f.Flow.V*radialY) / length
			if f.Coherence < flowCoherence || math.Abs(along) > ringStray {
				return false
			}
		}
	}
	return true
}

func TestFlowRunsAlongStripesAndAroundARing(t *testing.T) {
	stripes := func(x, y float64) float64 { return math.Sin(pi2 * x / wavePeriod) }
	across := func(x, y float64) float64 { return math.Sin(pi2 * y / wavePeriod) }
	middle := float64(waveSize / halfShare)
	ring := func(x, y float64) float64 {
		return math.Sin(pi2 * math.Hypot(x-middle, y-middle) / wavePeriod)
	}
	ramp := func(x, y float64) float64 {
		return math.Sin(pi2 * (x + y) / wavePeriod)
	}
	if !flowsAlongStripes(analyse(t, wave(stripes), narrowRadius)) {
		t.Error("the flow does not run along stripes")
	}
	if flowsAlongStripes(analyse(t, wave(across), narrowRadius)) {
		t.Error("the planted stripes across the picture passed as along it")
	}
	if !flowsAroundRing(analyse(t, wave(ring), narrowRadius)) {
		t.Error("the flow does not run around a ring")
	}
	if flowsAroundRing(analyse(t, wave(ramp), narrowRadius)) {
		t.Error("the planted ramp passed as a ring")
	}
}

// flatLeftBelowFloor reports whether every coherence on the flat left
// thing, up to its edge, is below the floor.
func flatLeftBelowFloor(features *painting.Features) bool {
	for y := range flatHeight {
		for x := range flatEdge {
			if f, _ := features.At(x, y); f.Coherence >= coherenceFloor {
				return false
			}
		}
	}
	return true
}

func TestAFlatAreasCoherenceIsBelowTheFloor(t *testing.T) {
	source := imageReference{image.Pt(flatWidth, flatHeight),
		func(x, y int) trace.ReferenceSample {
			if x < flatEdge {
				return imageSurface(splitRegionTwo, splitDepth,
					maths.Grey(flatLeft), maths.Grey(flatLeft))
			}
			return imageSurface(splitRegionNext, splitDepth,
				maths.Grey(flatRight), maths.Grey(flatRight))
		}}
	if !flatLeftBelowFloor(analyse(t, source, blurTestRadius)) {
		t.Error("a flat thing beside a bright one has flow")
	}
	wrong, err := painting.Analyze(context.Background(),
		plainBlur{source, blurTestRadius}, maths.V(eyeX, eyeY, eyeHeight))
	if err != nil {
		t.Fatal(err)
	}
	if flatLeftBelowFloor(wrong) {
		t.Error("the planted blur across things left the flat area flat")
	}
}

// benchPicture is a 640 by 480 picture of two things with a pattern in
// the first, held in a slice so a blur reads it quickly.
func benchPicture() imageReference {
	pixels := make([]trace.ReferenceSample, benchWidth*benchHeight)
	for y := range benchHeight {
		for x := range benchWidth {
			grey := maths.Grey(benchFirstGrey + benchSwing*math.Sin(
				pi2*float64(x+y)/benchPeriod))
			sample := imageSurface(benchRegion, benchDepthA, grey, grey)
			if x >= benchRegionEdge {
				other := maths.Grey(benchSecondGrey)
				sample = imageSurface(benchRegionNext, benchDepthB, other, other)
			}
			pixels[y*benchWidth+x] = sample
		}
	}
	return imageReference{image.Pt(benchWidth, benchHeight),
		func(x, y int) trace.ReferenceSample { return pixels[y*benchWidth+x] }}
}

// BenchmarkBlur is a blur of a 640 by 480 picture at three radii.
func BenchmarkBlur(b *testing.B) {
	source := benchPicture()
	for _, radius := range []float64{2, 8, 32} {
		b.Run(radiusName(radius), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, err := blur(context.Background(), source, radius); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// radiusName names a benchmark by its radius.
func radiusName(radius float64) string {
	return "radius" + string(rune('0'+int(radius)/10)) + string(rune('0'+int(radius)%10))
}
