package trace_test

import (
	"math"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/swatches"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// bulbBeam is a beam with four bulbs hung under it from one repeat line,
// each a lamp of forty watts at 2200 kelvin: the manufactory's own test
// assembly of lamps, copied here with the test that draws it.
const bulbBeam = `version: gadget-assembly/v1
name: lamp-beam
title: "Bulbs under a beam"
sources: ["https://en.wikipedia.org/wiki/Edison_screw"]
geometry-notes: "A beam and four bulbs, picked."
drives:
  wind: {hz: 1}
parts:
  - {id: beam, at: [1, 2, 0], solid: {kind: box, finish: board, size: [2.2, 0.1, 0.1]}}
  - {id: bulb, at: [0.25, 1.8, 0], repeat: {count: 4, step: [0.5, 0, 0]}, lamp: {kelvin: 2200, watts: 40}, solid: {kind: bulb, finish: brass, radius: 0.032, length: 0.14}}
`

// bulbsMade is an assembly of lamps, as a scene stands it and lights it.
type bulbsMade interface {
	Things(at maths.Subspace) ([]thing.Thing, error)
	Lights(at maths.Subspace) ([]manufacture.AttachedLight, error)
}

// bulbStill is where the test stands an assembly: where it was made.
var bulbStill = maths.NewSubspace(maths.Vec{}, maths.Identity, 1)

// madeBulbs is a profile read, chosen whole and made quick, or the test's
// end.
func madeBulbs(t *testing.T, profile string) bulbsMade {
	t.Helper()
	row, err := manufacture.ReadGadgetAssembly("lamp-beam",
		[]byte(profile), "assembled")
	if err != nil {
		t.Fatal(err)
	}
	made, err := manufacture.MakeWithComplexity(row, manufacture.Sow(1),
		"quick")
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// bulbWorld is an assembly standing where it was made, with its lamps lit
// as black bodies of their luminance at a metre, and no sky.
func bulbWorld(t *testing.T, made bulbsMade) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	things, err := made.Things(bulbStill)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range things {
		world.Add(one)
	}
	lights, err := made.Lights(bulbStill)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range lights {
		kelvin, luminance, _ := one.Light().Relative()
		world.Lamp(bulbPoint{at: one.At(), beyond: one.Beyond().InMetres(),
			strength: swatches.Light(swatch.Planckian(kelvin)).Scale(
				luminance)})
	}
	return world
}

// bulbPoint is a lamp lit here without emit: a strength of light at a
// metre from a place, falling by the inverse square, and none of it
// within beyond of the place.
type bulbPoint struct {
	at       maths.Vec
	beyond   float64
	strength maths.Light
}

// Light is what reaches a point from the lamp: the way to the lamp, how
// far the light has come past beyond, and the light.
func (lamp bulbPoint) Light(at, _ maths.Vec) (maths.Vec, float64,
	maths.Light) {
	toward := lamp.at.Sub(at)
	distance := toward.Len()
	if distance < lamp.beyond {
		return maths.Vec{}, 0, maths.Light{}
	}
	return toward.Scale(1 / distance), distance - lamp.beyond,
		lamp.strength.Scale(1 / (distance * distance))
}

// bulbSeen is the light the middle of a small, narrow picture of a world
// gets, seen from one place toward another.
func bulbSeen(t *testing.T, world *thing.World,
	from, to maths.Vec) maths.Light {
	t.Helper()
	const side = 9
	eye := maths.Subspace{Origin: from, Orientation: maths.LookAt(from, to)}
	drawn, err := trace.Render(world, eye, film.Pinhole{Wide: maths.Degree},
		0, side, side)
	if err != nil {
		t.Fatal(err)
	}
	return drawn.Pix[side/2*side+side/2].Light()
}

// TestOneBulbGlowsAsOneOfFive draws one bulb alone and the first of a row
// of five alike, seen from the side the row runs to, and finds its glass
// the same in both: the glow its own lamp gives it. Its anti-test is the
// beam above, which the lamps do light, brighter over five than over one.
func TestOneBulbGlowsAsOneOfFive(t *testing.T) {
	const shared = 1e-4
	repeat := "repeat: {count: 4, step: [0.5, 0, 0]}, "
	one := bulbWorld(t, madeBulbs(t,
		strings.Replace(bulbBeam, repeat, "", 1)))
	row := madeBulbs(t, strings.Replace(bulbBeam, "count: 4",
		"count: 5", 1))
	five := bulbWorld(t, row)
	globe, side := maths.V(.25, 1.8, .032), maths.V(1, 1.8, -1)
	single, among := bulbSeen(t, one, side, globe),
		bulbSeen(t, five, side, globe)
	if single.Luminance() <= 0 || math.Abs(among.Luminance()/
		single.Luminance()-1) > shared {
		t.Errorf("the glass reads %v alone and %v among five", single, among)
	}
	// the made thing's own parts come first, in their order: the beam,
	// then the bulbs' glass
	parts, err := row.Things(bulbStill)
	if err != nil {
		t.Fatal(err)
	}
	glow := parts[1].Material.Glow.Luminance()
	if math.Abs(single.Luminance()/glow-1) > .1 {
		t.Errorf("the glass reads %v, its glow is %v", single.Luminance(),
			glow)
	}
	under, below := maths.V(.25, 1.95, 0), maths.V(.25, 1, -1)
	beamOne, beamFive := bulbSeen(t, one, below, under),
		bulbSeen(t, five, below, under)
	if !(beamFive.Luminance() > beamOne.Luminance()*(1+shared)) {
		t.Errorf("the beam reads %v over one bulb and %v over five",
			beamOne.Luminance(), beamFive.Luminance())
	}
	t.Logf("glass %v alone, %v among five, glow %v; beam %v, %v",
		single.Luminance(), among.Luminance(), glow, beamOne.Luminance(),
		beamFive.Luminance())
}
