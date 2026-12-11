package session

// A sea with no edge is told where rocks stand through its level: each
// grid of cubes in the world that the sea's level passes through is cut
// there, and the cubes it fills there become a footing in the sea's frame,
// for the surf to lay a collar of white water round (arid.Footing).

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// boxCorners is how many corners a box has.
const boxCorners = 8

// boxAxes is how many axes a box has, one bit of a corner's number each.
const boxAxes = 3

// footings are the footings of the world's grids of cubes that stand
// through the level of a sea whose middle is at mean, in the world.
func footings(world *thing.World, mean maths.Vec) []arid.Footing {
	var found []arid.Footing
	for _, standing := range world.Things {
		grid, cubes := standing.Shape.(*voxel.Grid)
		if !cubes {
			continue
		}
		var place maths.Subspace
		if standing.Motion != nil {
			place = standing.Motion.At(0)
		}
		if footing, stands := footingOf(grid, place, mean); stands {
			found = append(found, footing)
		}
	}
	return found
}

// footingOf is the footing of a grid of cubes placed at place, cut at the
// level of a sea whose middle is at mean: a cell a cube's side across for
// each place of the sea's frame under the grid's box, filled where a cube
// the sea's level passes through is there. It gives false where the level
// does not pass through the box, or passes through no filled cube.
func footingOf(grid *voxel.Grid, place maths.Subspace,
	mean maths.Vec) (arid.Footing, bool) {
	least, most, through := levelBox(grid, place, mean)
	if !through {
		return arid.Footing{}, false
	}
	step := grid.Size()
	footing := arid.Footing{Step: step,
		East: least.X + step/2, South: least.Z + step/2,
		Across: max(int(math.Ceil((most.X-least.X)/step)), 1),
		Down:   max(int(math.Ceil((most.Z-least.Z)/step)), 1)}
	footing.Solid = make([]bool, footing.Across*footing.Down)
	var stands bool
	for at := range footing.Solid {
		east := footing.East + float64(at%footing.Across)*step
		south := footing.South + float64(at/footing.Across)*step
		local := place.In(maths.V(east, 0, south).Add(mean))
		footing.Solid[at] = filledAt(grid, local)
		stands = stands || footing.Solid[at]
	}
	return footing, stands
}

// levelBox is the least and the most, on each axis, of a grid's box placed
// at place, in the frame of a sea whose middle is at mean, and whether the
// sea's level passes through the box.
func levelBox(grid *voxel.Grid, place maths.Subspace,
	mean maths.Vec) (least, most maths.Vec, through bool) {
	bounds := grid.Bounds()
	low := [boxAxes]float64{bounds.Min.X, bounds.Min.Y, bounds.Min.Z}
	high := [boxAxes]float64{bounds.Max.X, bounds.Max.Y, bounds.Max.Z}
	lows := [boxAxes]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	highs := [boxAxes]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for corner := range boxCorners {
		var picked [boxAxes]float64
		for axis := range boxAxes {
			picked[axis] = low[axis]
			if corner>>axis&1 == 1 {
				picked[axis] = high[axis]
			}
		}
		at := place.Out(maths.V(picked[0], picked[1], picked[2])).Sub(mean)
		for axis, value := range [boxAxes]float64{at.X, at.Y, at.Z} {
			lows[axis] = math.Min(lows[axis], value)
			highs[axis] = math.Max(highs[axis], value)
		}
	}
	least, most = maths.V(lows[0], lows[1], lows[2]),
		maths.V(highs[0], highs[1], highs[2])
	return least, most, least.Y < 0 && most.Y > 0
}

// filledAt is whether the cube of a grid at a point in the grid's own
// space is filled.
func filledAt(grid *voxel.Grid, local maths.Vec) bool {
	corner, size := grid.Bounds().Min, grid.Size()
	return grid.At(int(math.Floor((local.X-corner.X)/size)),
		int(math.Floor((local.Y-corner.Y)/size)),
		int(math.Floor((local.Z-corner.Z)/size))) != voxel.Empty
}
