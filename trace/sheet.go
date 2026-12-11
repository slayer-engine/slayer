package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A sheet is a thin translucent thing, as the paper of a bag is: the eye
// does not see through it, but the light of a lamp on one side lights the
// face on the other, spread every way as a matte surface spreads it, by
// the share the sheet lets through (thing.Material.Sheet). And a lamp's
// shadow ray passes it by that share, as it passes a pane by a pane's.
//
// Only the lamps light a sheet from behind; the sky behind it does not.

// halves is how many faces a shadow ray crosses going once through a
// sheet: in, and out. Defined.
const halves = 2

// sheetLets is the share of each colour a sheet lets along a ray before
// far: the sheet's share for each time the ray goes through it, a pair of
// faces crossed, or once for a ray that starts inside it and leaves.
func (placed *placedThing) sheetLets(ray maths.Ray, far float64) maths.Light {
	crossed, near := 0, 0.0
	for range paneCrossings {
		along, _, met := placed.reach(ray, near, far)
		if !met {
			break
		}
		crossed++
		near = along + paneStep
	}
	passed := whole
	for range (crossed + 1) / halves {
		passed = passed.Times(placed.thing.Material.Sheet)
	}
	return passed
}

// sheetBacklight is the light a sheet's face at a point sends toward the
// eye of the lamps behind it: for each lamp the point asks that stands on
// the far side of the face, the sheet's share of what lands on its back,
// by how squarely, over pi, as a matte surface sends what lands on it.
// The way to each lamp is asked past everything but the sheet itself.
func (scene *staged) sheetBacklight(point, normal maths.Vec,
	sheet maths.Light, itself *thing.Thing) maths.Light {
	behind := normal.Neg()
	worth := func(toward maths.Vec, light maths.Light) float64 {
		return light.Luminance() * math.Max(0, behind.Dot(toward))
	}
	var sum maths.Light
	var from maths.Vec
	var started bool
	var room [lampsEvery]lit
	for _, one := range scene.asked(room[:], point, behind, worth) {
		square := behind.Dot(one.toward)
		if one.ambient() || square <= 0 || one.light == (maths.Light{}) {
			continue
		}
		if !started {
			from, started = scene.lifted(point, behind), true
		}
		reached := scene.transmitWithout(from, one.toward, one.far, itself)
		light := one.light.Scale(one.counts)
		sum = sum.Add(sheet.Times(light).Times(reached).Scale(
			square / math.Pi))
	}
	return sum
}

// transmitWithout is transmit with one thing left out of the way, as
// though it were not there: what of a lamp's light reaches the back of a
// sheet past every other thing.
func (scene *staged) transmitWithout(from, toward maths.Vec, far float64,
	skip *thing.Thing) maths.Light {
	ray := maths.Ray{At: from, Dir: toward}
	passed := scene.crowd.passingWithout(ray, far, skip)
	if passed == (maths.Light{}) {
		return passed
	}
	return passed.Times(scene.volumeTransmission(from, toward, far))
}
