//go:build draw && darwin

package gpu

import (
	"errors"
	"testing"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
)

// the size the dark lamp pictures are drawn at, and the rays along each
// side of a pixel: small, since every pixel is compared exactly
const (
	darkWidth  = 48
	darkHeight = 32
	darkSide   = 2
)

// darkStrength is the dark lamp's light at one unit: bright enough that
// any light of it that landed would show in every channel
const darkStrength = 60

// darkWidthAngle and darkSoftAngle are the dark lamp's cone and its soft
// rim, narrow, so that pointed up it sends nothing down
const (
	darkWidthAngle = 12 * maths.Degree
	darkSoftAngle  = 4 * maths.Degree
)

// spot is a lamp kept to a narrow cone, six units over the origin,
// pointed along aim
func spot(aim maths.Vec) emit.Lit {
	return emit.Lit{At: maths.V(0, 6, 0), Strength: maths.Grey(darkStrength),
		Toward: aim.Unit(), Width: darkWidthAngle, Soft: darkSoftAngle}
}

// gassed is a gas over ground, under a sun, with the spot first among
// the lamps when there is one, so the sun's index moves with it
func gassed(t *testing.T, withSpot bool,
	aim maths.Vec) (*testing.T, *thing.World, maths.Subspace) {
	world := thing.NewWorld()
	world.Add(ground())
	world.AddVolume(puffOf(dusk(0), 4, 1))
	if withSpot {
		world.Lamp(spot(aim))
	}
	world.Lamp(sunlit(maths.V(0.4, 1, 0.3), maths.RGB(5, 4.5, 4)))
	from := maths.V(0, 2, 12)
	return t, world, maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(0, -1, 0))}
}

// drawnSmall draws a world, seen from eye, on the gpu at the dark lamp
// pictures' size
func drawnSmall(t *testing.T, world *thing.World,
	eye maths.Subspace) *frame.Frame {
	t.Helper()
	lens := film.Pinhole{Wide: 50 * maths.Degree}
	drawn, err := Sampled(world, eye, lens, 0, darkWidth, darkHeight,
		darkSide)
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip("no gpu here")
	}
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// differing is how many pixels of two pictures are not the same
func differing(one, other *frame.Frame) int {
	count := 0
	for row := range darkHeight {
		for column := range darkWidth {
			if one.At(column, row) != other.At(column, row) {
				count++
			}
		}
	}
	return count
}

// a spot pointed up, away from the gas and the ground, sends nothing to
// any point seen: the picture with it is the picture without it, pixel
// for pixel, through the path that asks every lamp
func TestALampDarkAtEveryPointSeenChangesNoPixel(t *testing.T) {
	without := drawnSmall(gassed(t, false, maths.V(0, 1, 0)))
	with := drawnSmall(gassed(t, true, maths.V(0, 1, 0)))
	if count := differing(without, with); count != 0 {
		t.Errorf("a spot pointed away changed %d pixels; want none", count)
	}
	// the spot really is dark where the gas is, or the test proves nothing
	middle := maths.V(0, 0, 0)
	if _, _, light := spot(maths.V(0, 1, 0)).Light(middle,
		maths.Vec{}); light != (maths.Light{}) {
		t.Fatalf("the spot pointed up sends %v to the gas", light)
	}
}

// the anti-test: the same spot pointed down lights the gas and the
// ground, and is not left out with the dark ones
func TestALampPointedAtTheSceneIsStillLit(t *testing.T) {
	without := drawnSmall(gassed(t, false, maths.V(0, -1, 0)))
	with := drawnSmall(gassed(t, true, maths.V(0, -1, 0)))
	if count := differing(without, with); count == 0 {
		t.Error("a spot pointed down at the ground changed no pixel")
	}
}

// past lampsEvery a point picks among its lamps by walking the lamp
// tree (trace/lamptree.go, lamp_tree.go), and a lamp that stands and
// sends no light is in neither the tree nor outside it: it is never
// picked and moves no pick, so the picture with it, put last, is the
// picture without it, pixel for pixel.
//
// This was said of a spot pointed up, when a point priced every lamp and
// a lamp worth nothing was never picked. The tree cannot know where a
// cone points at a point: it weighs a lamp by its strength over the
// square of its distance, so a spot aimed away is a leaf, takes picks and
// moves the others. What is left out is a lamp with no strength, and that
// is what this holds; the next test holds what the aimed spot does.
func TestALampThatSendsNoLightMovesNoPickAmongManyLamps(t *testing.T) {
	ringed := func(withDark bool) (*testing.T, *thing.World,
		maths.Subspace) {
		world := thing.NewWorld()
		world.Add(thing.Thing{Shape: floor(t, 12), Material: &thing.Material{
			Name: "floor", Colour: maths.Grey(0.6)}, Motion: at(0, -1.5, 0)})
		many(world, false)
		if withDark {
			world.Lamp(emit.Lit{At: maths.V(0, 6, 0)})
		}
		from := maths.V(0, 4, 10)
		return t, world, maths.Subspace{Origin: from,
			Orientation: maths.LookAt(from, maths.V(0, -1, 0))}
	}
	without := drawnSmall(ringed(false))
	with := drawnSmall(ringed(true))
	if count := differing(without, with); count != 0 {
		t.Errorf("a lamp with no strength among many changed %d pixels; want none", count)
	}
}

// a spot pointed up, away from everything seen, sends no light to any
// point, but the tree weighs it by its strength and its distance and takes
// picks on it: the picture with it differs from the picture without it by
// noise, and has the same mean. The noise is what a bias is told from: it
// halves as the rays a side double, and a bias would not.
//
// measured on 2026-12-07 at 48 by 32 among forty lamps: the mean
// difference is 0.152 at two rays a side, 0.077 at four, 0.037 at eight
// and 0.019 at sixteen. held to three tenths of the difference at four, where
// halving twice leaves a quarter (0.24 measured), and to about twice the
// measured at sixteen. (That the spot costs this much noise is the tree's, which has no
// cone to weigh by; it is not asked of the gpu here.)
func TestASpotAimedAwayAmongManyLampsLeavesTheMean(t *testing.T) {
	ringed := func(withSpot bool) (*thing.World, maths.Subspace) {
		world := thing.NewWorld()
		world.Add(thing.Thing{Shape: floor(t, 12), Material: &thing.Material{
			Name: "floor", Colour: maths.Grey(0.6)}, Motion: at(0, -1.5, 0)})
		many(world, false)
		if withSpot {
			world.Lamp(spot(maths.V(0, 1, 0)))
		}
		from := maths.V(0, 4, 10)
		return world, maths.Subspace{Origin: from,
			Orientation: maths.LookAt(from, maths.V(0, -1, 0))}
	}
	lens := film.Pinhole{Wide: 50 * maths.Degree}
	difference := func(side int) float64 {
		world, eye := ringed(false)
		without, err := Sampled(world, eye, lens, 0, darkWidth, darkHeight, side)
		if errors.Is(err, metal.ErrNoDevice) {
			t.Skip("no gpu here")
		}
		if err != nil {
			t.Fatal(err)
		}
		world, eye = ringed(true)
		with, err := Sampled(world, eye, lens, 0, darkWidth, darkHeight, side)
		if err != nil {
			t.Fatal(err)
		}
		return compare(without, with, darkWidth, darkHeight).mean
	}
	four, sixteen := difference(4), difference(16)
	t.Logf("the mean difference is %.4f at four rays a side and %.4f at sixteen", four, sixteen)
	if sixteen > 0.04 {
		t.Errorf("at sixteen rays a side the spot moves the picture by %.4f, over 0.04", sixteen)
	}
	if sixteen > four*0.3 {
		t.Errorf("the difference fell from %.4f to %.4f over four times the rays a side: "+
			"noise falls to a quarter, a bias does not", four, sixteen)
	}
}
