package trace

import (
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The paint brief's two standing checks. A render through RenderPaint with
// an empty Paint is the ordinary render, bit for bit; and it costs what the
// ordinary render costs. Later paint work proves it changed nothing it
// should not by keeping both green.

// standingSize is the fixture frame's width and height in pixels.
var standingSize = image.Pt(48, 32) // picked: small, yet many rays per ball

// standingRays is the rays per pixel side, so averaging is exercised.
const standingRays = 2 // picked: the least that averages

// standingWide is the fixture lens's field of view.
const standingWide = 55 * maths.Degree // picked: the whole scene in frame

// standingFixture is a matte floor under a sun, with a mirror ball and a
// glass ball resting on it, so reflected and refracted legs are traced.
func standingFixture() (*thing.World, maths.Subspace, film.Sensor) {
	const (
		radius   = 0.8 // picked: balls that fill a good share of the frame
		apart    = 1.1 // picked: side by side without touching
		sunLight = 1.2 // picked: bright enough to show every leg
		glassIdx = 1.5 // defined: the index of glass
	)
	world := thing.NewWorld()
	world.Lamp(thing.Sun(maths.V(-1, 1, 0.5), maths.Grey(sunLight)))
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: matte})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: radius},
		Motion:   resting(maths.V(-apart, radius, 0)),
		Material: &thing.Material{Gloss: 1}})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: radius},
		Motion:   resting(maths.V(apart, radius, 0)),
		Material: &thing.Material{Through: 1, Index: glassIdx}})
	eye := lookingAt(maths.V(0, 1.5, 6), maths.V(0, 0.6, 0))
	return world, eye, film.Pinhole{Wide: standingWide}
}

// standingRequest is the fixture as a paint request.
func standingRequest() PaintRequest {
	world, eye, lens := standingFixture()
	return PaintRequest{World: world, Eye: eye, Lens: lens,
		Size: standingSize, RaysPerSide: standingRays}
}

// standingOrdinary is the fixture through the ordinary path.
func standingOrdinary(t testing.TB) *frame.Frame {
	t.Helper()
	req := standingRequest()
	drawn, err := Sampled(req.World, req.Eye, req.Lens, req.At,
		req.Size.X, req.Size.Y, req.RaysPerSide)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// standingPainted is the fixture through RenderPaint with conf.
func standingPainted(t testing.TB, conf Paint) *frame.Frame {
	t.Helper()
	drawn, err := RenderPaint(t.Context(), standingRequest(), conf)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// standingSame is the index of the first pixel where the two frames are not
// bit for bit equal in every channel, or minus one if they are equal.
func standingSame(a, b *frame.Frame) int {
	if a.W != b.W || a.H != b.H || len(a.Pix) != len(b.Pix) {
		return 0
	}
	for i, p := range a.Pix {
		q := b.Pix[i]
		if math.Float32bits(p.R) != math.Float32bits(q.R) ||
			math.Float32bits(p.G) != math.Float32bits(q.G) ||
			math.Float32bits(p.B) != math.Float32bits(q.B) ||
			math.Float32bits(p.Cover) != math.Float32bits(q.Cover) ||
			math.Float32bits(p.Depth) != math.Float32bits(q.Depth) {
			return i
		}
	}
	return -1
}

// TestEmptyPaintIsTheOrdinaryRenderBitForBit is the identity check.
func TestEmptyPaintIsTheOrdinaryRenderBitForBit(t *testing.T) {
	ordinary := standingOrdinary(t)
	painted := standingPainted(t, Paint{})
	if at := standingSame(ordinary, painted); at >= 0 {
		t.Fatalf("empty paint differs from the ordinary render at pixel %d: %v and %v",
			at, ordinary.Pix[at], painted.Pix[at])
	}
}

// TestStandingComparisonSeesAHandAndALensRegion proves the identity check
// can fail: one trivial hand, or a lens region starting one, must differ.
func TestStandingComparisonSeesAHandAndALensRegion(t *testing.T) {
	ordinary := standingOrdinary(t)
	hand := HandSpec{Name: "trivial",
		Hand: lampProofFilm{maths.RGB(1, .1, .1), .8}}
	one := HandID(1)
	cases := map[string]Paint{
		"a hand under the stack": {Hands: []HandSpec{hand}, Stack: []HandID{1}},
		"a lens region": {Hands: []HandSpec{hand}, Regions: []LensRegion{{
			Max:   UV{1, 1},
			Start: Crossing{Hand: &one}}}},
	}
	for name, conf := range cases {
		if standingSame(ordinary, standingPainted(t, conf)) < 0 {
			t.Errorf("%s left the frame bit for bit unchanged", name)
		}
	}
}

// BenchmarkPlainTrace draws the fixture through the ordinary path.
func BenchmarkPlainTrace(b *testing.B) {
	req := standingRequest()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := Sampled(req.World, req.Eye, req.Lens, req.At,
			req.Size.X, req.Size.Y, req.RaysPerSide); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkPlainTraceThroughPaint draws the same frame through RenderPaint
// with an empty Paint.
func BenchmarkPlainTraceThroughPaint(b *testing.B) {
	req := standingRequest()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := RenderPaint(b.Context(), req, Paint{}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkTrivialHandThroughPaint draws the same frame through
// RenderPaint with one trivial hand under the stack, so the paint path is
// real. Its allocations should be per frame, not per sample.
func BenchmarkTrivialHandThroughPaint(b *testing.B) {
	req := standingRequest()
	conf := Paint{Stack: []HandID{1}, Hands: []HandSpec{{Name: "trivial",
		Hand: lampProofFilm{maths.RGB(1, .1, .1), .8}}}}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := RenderPaint(b.Context(), req, conf); err != nil {
			b.Fatal(err)
		}
	}
}
