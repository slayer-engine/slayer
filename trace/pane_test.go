package trace

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// sheetThick is the test pane's thickness, in metres: picked, a few
// millimetres, as float glass is sold.
const sheetThick = 0.004

// sheetIndex is the test pane's refractive index: float glass's, about
// 1.52 (Rubin, 1985).
const sheetIndex = 1.52

// sheetHigh is how high over the floor the test panes and roofs stand.
const sheetHigh = 2

// sheetExtinction is the test pane's extinction per metre: picked, about
// float glass's, green taken least.
var sheetExtinction = maths.RGB(8, 4.5, 6)

// overhead is the way up, toward a sun straight overhead.
var overhead = maths.V(0, 1, 0)

// aSheet is slayer's mesh of a box of the sizes given about its middle,
// each face turning counterclockwise seen from outside.
func aSheet(t *testing.T, size maths.Vec) *mesh.Mesh {
	t.Helper()
	corners := make([]maths.Vec, 8)
	for i := range corners {
		corners[i] = maths.V((float64(i&1)-0.5)*size.X,
			(float64(i>>1&1)-0.5)*size.Y, (float64(i>>2&1)-0.5)*size.Z)
	}
	made, err := mesh.New(corners, [][3]int{{0, 4, 6}, {0, 6, 2},
		{1, 3, 7}, {1, 7, 5}, {0, 1, 5}, {0, 5, 4}, {2, 6, 7}, {2, 7, 3},
		{0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// floatPane is a pane of glass about float glass's, with its medium.
func floatPane(t *testing.T) *thing.Material {
	t.Helper()
	medium, err := thing.NewClearMedium("test glass", sheetExtinction, 1)
	if err != nil {
		t.Fatal(err)
	}
	return &thing.Material{Name: "test glass", Gloss: 1, Index: sheetIndex,
		Through: 1, Pane: true, ClearMedium: medium}
}

// matte is a white matte material.
var matte = &thing.Material{Name: "white", Colour: maths.Grey(1)}

// glazed is a white floor, a level sheet of a material over it, twenty
// metres on a side, and a sun of one straight overhead.
func glazed(t *testing.T, sheet *thing.Material) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	world.Lamp(thing.Sun(overhead, maths.Grey(1)))
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: matte})
	world.Add(thing.Thing{Shape: aSheet(t, maths.V(20, sheetThick, 20)),
		Material: sheet, Motion: resting(maths.V(0, sheetHigh, 0))})
	return world
}

// sheetLets is what a sheet of float glass lets through at a cosine to
// its faces, worked by hand: Fresnel's share at each face, and Beer and
// Lambert's law over the way light bends inside.
func sheetLets(cosine float64) maths.Light {
	face := 1 - maths.Fresnel(cosine, sheetIndex)
	inner := math.Sqrt(1 - (1-cosine*cosine)/(sheetIndex*sheetIndex))
	inside := sheetThick / inner
	return maths.RGB(math.Exp(-sheetExtinction.R*inside),
		math.Exp(-sheetExtinction.G*inside),
		math.Exp(-sheetExtinction.B*inside)).Scale(face * face)
}

// near is whether two lights agree in every colour to a share of the
// larger.
func near(got, want maths.Light, share float64) bool {
	agree := func(one, other float64) bool {
		return math.Abs(one-other) <= share*math.Max(math.Abs(one),
			math.Abs(other))
	}
	return agree(got.R, want.R) && agree(got.G, want.G) &&
		agree(got.B, want.B)
}

// A pane between the sun and a floor lets the pane's share of the sun
// through, in each colour, face on and at a slant, less at the slant;
// beside the pane the sun comes through whole.
func TestAPaneLetsTheSunThroughByItsTransmission(t *testing.T) {
	scene := stage(glazed(t, floatPane(t)), 0)
	from := maths.V(0, 0.5, 0)
	square := scene.transmit(from, overhead, math.Inf(1))
	if !near(square, sheetLets(1), 1e-9) {
		t.Errorf("face on the pane lets %v, want %v", square, sheetLets(1))
	}
	slant := maths.V(math.Sin(math.Pi/3), math.Cos(math.Pi/3), 0)
	slanting := scene.transmit(from, slant, math.Inf(1))
	if !near(slanting, sheetLets(0.5), 1e-9) {
		t.Errorf("at sixty degrees the pane lets %v, want %v", slanting,
			sheetLets(0.5))
	}
	if !(slanting.G < square.G) {
		t.Errorf("at a slant the pane lets %v, face on %v", slanting, square)
	}
	if beside := scene.transmit(maths.V(15, 0.5, 0), overhead,
		math.Inf(1)); beside != whole {
		t.Errorf("beside the pane the sun comes through as %v", beside)
	}
	if !(square.G > square.R && square.G > square.B) {
		t.Errorf("the pane lets %v through, not faintly green", square)
	}
}

// A mullion under a pane still shadows the floor; and the anti-test, a
// sheet that lets light through but is no pane shadows as it always did.
func TestAMullionStillShadows(t *testing.T) {
	world := glazed(t, floatPane(t))
	world.Add(thing.Thing{Shape: aSheet(t, maths.V(0.1, 0.1, 20)),
		Material: matte, Motion: resting(maths.V(0, sheetHigh-0.1, 0))})
	scene := stage(world, 0)
	if got := scene.transmit(maths.V(0, 0.5, 0), overhead,
		math.Inf(1)); got != (maths.Light{}) {
		t.Errorf("under the mullion the sun comes through as %v", got)
	}
	if got := scene.transmit(maths.V(1, 0.5, 0), overhead,
		math.Inf(1)); !near(got, sheetLets(1), 1e-9) {
		t.Errorf("beside the mullion the pane lets %v", got)
	}
	unpaned := floatPane(t)
	unpaned.Pane = false
	water := stage(glazed(t, unpaned), 0)
	if got := water.transmit(maths.V(0, 0.5, 0), overhead,
		math.Inf(1)); got != (maths.Light{}) {
		t.Errorf("a clear sheet that is no pane lets %v through", got)
	}
}

// The floor under a pane is lit by the pane's share of the sun, as the
// eye sees it: the floor under the pane over the floor beside it is the
// pane's transmission, colour by colour.
func TestTheFloorUnderAPaneIsLitByItsShare(t *testing.T) {
	world := glazed(t, floatPane(t))
	down := maths.V(0, -1, 0)
	under := lone(world, maths.Ray{At: maths.V(0.3, 1, 0.2), Dir: down}, 0)
	open := lone(world, maths.Ray{At: maths.V(15, 1, 0.2), Dir: down}, 0)
	lit, bare := under.Light(), open.Light()
	ratio := maths.RGB(lit.R/bare.R, lit.G/bare.G, lit.B/bare.B)
	if !(bare.G > 0) || !near(ratio, sheetLets(1), 1e-6) {
		t.Errorf("the floor under the pane is %v of the floor beside it, "+
			"want %v", ratio, sheetLets(1))
	}
}

// roofed is a white floor under an even sky of one, with an opaque roof
// over it but for a hole two metres square over the middle, and in the
// hole a sheet of a material or none.
func roofed(t *testing.T, hole *thing.Material) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	world.Sky = even(maths.Grey(1))
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: matte})
	for _, side := range []struct{ middle, size maths.Vec }{
		{maths.V(-26, sheetHigh, 0), maths.V(50, 0.1, 102)},
		{maths.V(26, sheetHigh, 0), maths.V(50, 0.1, 102)},
		{maths.V(0, sheetHigh, -26), maths.V(2, 0.1, 50)},
		{maths.V(0, sheetHigh, 26), maths.V(2, 0.1, 50)},
	} {
		world.Add(thing.Thing{Shape: aSheet(t, side.size), Material: matte,
			Motion: resting(side.middle)})
	}
	if hole != nil {
		world.Add(thing.Thing{Shape: aSheet(t, maths.V(2, sheetThick, 2)),
			Material: hole, Motion: resting(maths.V(0, sheetHigh, 0))})
	}
	return world
}

// skyUnder is the sky's light on the middle of a roofed floor.
func skyUnder(world *thing.World) maths.Light {
	return stage(world, 0).skylight(maths.Vec{}, overhead, maths.Grey(1))
}

// The sky lights a floor through an opening in a roof, and through a
// pane in the opening by a little less, the pane's share; a roof with
// no opening keeps the sky off it.
func TestTheSkyComesThroughAnOpeningAndAPane(t *testing.T) {
	open := skyUnder(roofed(t, nil))
	glass := skyUnder(roofed(t, floatPane(t)))
	shut := skyUnder(roofed(t, matte))
	if !(open.G > 0) {
		t.Fatalf("no sky comes through the opening: %v", open)
	}
	if !(glass.G < open.G && glass.G > 0.8*open.G) {
		t.Errorf("through the pane the sky is %v, through the opening %v",
			glass, open)
	}
	if shut != (maths.Light{}) {
		t.Errorf("the sky comes through a shut roof as %v", shut)
	}
}

// A crowd with no pane in it asks the way it always did, and passing
// over it says what blocked says, all or nothing, for every ray; the
// anti-test, a crowd with a pane in it knows it.
func TestACrowdWithNoPaneIsAllOrNothing(t *testing.T) {
	things := strewn(3, 300)
	seen := gathered(things)
	if seen.panes {
		t.Fatal("a crowd of no pane says it has one")
	}
	random := rand.New(rand.NewPCG(3, 7))
	for range 2000 {
		ray, far := aimed(random), between(random, 0, 30)
		want := whole
		if seen.blocked(ray, far) {
			want = maths.Light{}
		}
		if got := seen.passing(ray, far); got != want {
			t.Fatalf("passing says %v where blocked says %v", got, want)
		}
	}
	if !gathered(place(glazed(t, floatPane(t)), 0)).panes {
		t.Error("a crowd with a pane says it has none")
	}
}

// A pane's face lets less through glancing than face on: Fresnel mirrors
// more of the light the more glancing it comes.
func TestAPaneMirrorsMoreGlancing(t *testing.T) {
	pane := floatPane(t)
	glancing := math.Cos(80 * maths.Degree)
	if !(faceLets(pane, glancing) < faceLets(pane, 1)) {
		t.Errorf("glancing a face lets %v, face on %v",
			faceLets(pane, glancing), faceLets(pane, 1))
	}
}
