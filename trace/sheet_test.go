package trace

import (
	"math"
	"testing"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// paperThick is the test paper's thickness, in metres: picked, a
// millimetre, ten times a bag's paper so the mesh holds it well.
const paperThick = 0.001

// bagHalf is half the test bag's side, in metres: picked, a luminaria's.
const bagHalf = 0.075

// probeOut is how far from the bag's middle the probe outside it stands,
// in metres: picked, past the paper.
const probeOut = 0.3

// paperLets is the test paper's share through it: picked, brown kraft's.
var paperLets = maths.RGB(.16, .10, .05)

// paperOf is paper that reflects a tan and lets a share through; and
// with none let through, opaque paper.
func paperOf(lets maths.Light) *thing.Material {
	return &thing.Material{Name: "test paper", Colour: maths.RGB(.45, .3,
		.15), Sheet: lets}
}

// candleLamp is a lamp of a black body at 1850 K, a candle's, at the
// bag's middle, of luminance one at a metre.
func candleLamp(t *testing.T) emit.Lit {
	t.Helper()
	light, err := emit.Relative(1850, 1)
	if err != nil {
		t.Fatal(err)
	}
	return emit.Point{At: maths.Vec{}, Light: light}.When(0)
}

// paperBag is a closed box of six paper walls about the origin, and a
// candle at its middle where lit says.
func paperBag(t *testing.T, paper *thing.Material, lit bool) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	side, wall := 2*bagHalf, paperThick
	for _, each := range []struct{ middle, size maths.Vec }{
		{maths.V(bagHalf, 0, 0), maths.V(wall, side, side)},
		{maths.V(-bagHalf, 0, 0), maths.V(wall, side, side)},
		{maths.V(0, bagHalf, 0), maths.V(side, wall, side)},
		{maths.V(0, -bagHalf, 0), maths.V(side, wall, side)},
		{maths.V(0, 0, bagHalf), maths.V(side, side, wall)},
		{maths.V(0, 0, -bagHalf), maths.V(side, side, wall)},
	} {
		world.Add(thing.Thing{Shape: aSheet(t, each.size), Material: paper,
			Motion: resting(each.middle)})
	}
	if lit {
		world.Lamp(candleLamp(t))
	}
	return world
}

// TestPaperLetsACandleThroughToAProbe stands a candle in a closed paper
// bag and finds a probe outside it lit by the paper's share of the
// candle, the share and the light both, colour by colour. The anti-test:
// the bag made of opaque paper keeps all of it in.
func TestPaperLetsACandleThroughToAProbe(t *testing.T) {
	probe, inward := maths.V(probeOut, 0, 0), maths.V(-1, 0, 0)
	scene := stage(paperBag(t, paperOf(paperLets), true), 0)
	if got := scene.transmit(probe, inward, probeOut); !near(got,
		paperLets, 1e-12) {
		t.Errorf("the paper lets %v of the candle by, want %v", got,
			paperLets)
	}
	strength := candleLamp(t).Strength
	want := paperLets.Times(strength).Scale(1 / (math.Pi * probeOut *
		probeOut))
	if got := scene.lamplight(probe, inward, maths.Grey(1)); !near(got,
		want, 1e-9) {
		t.Errorf("a white probe outside the bag is lit %v, want %v", got,
			want)
	}
	shut := stage(paperBag(t, paperOf(maths.Light{}), true), 0)
	if got := shut.transmit(probe, inward, probeOut); got !=
		(maths.Light{}) {
		t.Errorf("opaque paper lets %v of the candle by", got)
	}
}

// TestPaperLitFromInsideGlowsByItsShare looks at the outside of a lit
// bag's wall and finds it as bright as a matte face sending the paper's
// share of the candle's light on its back, and the same each time it is
// looked at. The anti-test: the bag with no candle in it is black, so
// the paper sends nothing of its own.
func TestPaperLitFromInsideGlowsByItsShare(t *testing.T) {
	outside := bagHalf + paperThick/2
	look := maths.Ray{At: maths.V(1, 0, 0), Dir: maths.V(-1, 0, 0)}
	lit := paperBag(t, paperOf(paperLets), true)
	got := lone(lit, look, 0).Light()
	strength := candleLamp(t).Strength
	want := paperLets.Times(strength).Scale(1 / (math.Pi * outside *
		outside))
	if !near(got, want, 1e-6) {
		t.Errorf("the lit bag's wall is %v, want %v", got, want)
	}
	if again := lone(lit, look, 0).Light(); again != got {
		t.Errorf("the wall is %v, then %v", got, again)
	}
	dark := lone(paperBag(t, paperOf(paperLets), false), look, 0).Light()
	if dark != (maths.Light{}) {
		t.Errorf("a bag with no candle in it is %v", dark)
	}
}
