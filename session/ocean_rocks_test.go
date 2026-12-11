package session

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// slab is a grid of cubes half a metre on a side, 10 across, 20 up and 4
// deep, every cube filled: a block 5 m east to west, 10 m tall and 2 m
// north to south about its middle.
func slab(t *testing.T) *voxel.Grid {
	t.Helper()
	grid, err := voxel.New(maths.V(10, 20, 4), 0.5)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 10 {
		for y := range 20 {
			for z := range 4 {
				grid.Set(x, y, z, 1)
			}
		}
	}
	return grid
}

// solidSpan is how many columns and rows of a footing hold a filled cell,
// and how many cells are filled.
func solidSpan(footing arid.Footing) (columns, rows, cells int) {
	seenColumns, seenRows := map[int]bool{}, map[int]bool{}
	for at, solid := range footing.Solid {
		if solid {
			seenColumns[at%footing.Across] = true
			seenRows[at/footing.Across] = true
			cells++
		}
	}
	return len(seenColumns), len(seenRows), cells
}

func TestAGridThroughTheSeaStandsOnItsFooting(t *testing.T) {
	place := maths.NewSubspace(maths.V(100, 3, 50), maths.Orientation{}, 0)
	footing, stands := footingOf(slab(t), place, maths.V(0, 0, 0))
	if !stands || footing.Step != 0.5 {
		t.Fatalf("the slab through the sea stands %t, cells of %g m",
			stands, footing.Step)
	}
	columns, rows, cells := solidSpan(footing)
	if columns != 10 || rows != 4 || cells != 40 {
		t.Fatalf("the slab fills %d columns, %d rows and %d cells", columns,
			rows, cells)
	}
	if math.Abs(footing.East-97.75) > 1e-9 ||
		math.Abs(footing.South-49.25) > 1e-9 {
		t.Fatalf("the footing's first cell is at %g, %g", footing.East,
			footing.South)
	}
}

func TestATurnedGridTurnsItsFooting(t *testing.T) {
	turn := maths.Rotation(maths.YAxis, math.Pi/2)
	place := maths.NewSubspace(maths.V(100, 3, 50), turn, 0)
	footing, stands := footingOf(slab(t), place, maths.V(0, 0, 0))
	if columns, rows, cells := solidSpan(footing); !stands ||
		columns != 4 || rows != 10 || cells != 40 {
		t.Fatalf("the turned slab fills %d columns, %d rows and %d cells",
			columns, rows, cells)
	}
}

func TestAGridAboveTheSeaHasNoFooting(t *testing.T) {
	place := maths.NewSubspace(maths.V(100, 20, 50), maths.Orientation{}, 0)
	if _, stands := footingOf(slab(t), place, maths.V(0, 0, 0)); stands {
		t.Fatal("a slab 15 m above the sea stands in it")
	}
	sunk := maths.NewSubspace(maths.V(100, -20, 50), maths.Orientation{}, 0)
	if _, stands := footingOf(slab(t), sunk, maths.V(0, 0, 0)); stands {
		t.Fatal("a slab 15 m under the sea stands through it")
	}
}

func TestAnEmptyGridThroughTheSeaHasNoFooting(t *testing.T) {
	grid, err := voxel.New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	place := maths.NewSubspace(maths.V(0, 0, 0), maths.Orientation{}, 0)
	if _, stands := footingOf(grid, place, maths.V(0, 0, 0)); stands {
		t.Fatal("an empty grid stands in the sea")
	}
}

func TestTheWorldsGridsAreTheSeasRocks(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: slab(t), Motion: thing.Still(
		maths.NewSubspace(maths.V(100, 3, 50), maths.Orientation{}, 0))})
	world.Add(thing.Thing{Shape: slab(t), Motion: thing.Still(
		maths.NewSubspace(maths.V(100, 8, 50), maths.Orientation{}, 0))})
	// the sea's middle is 10 m up and 40 m east: the slab whose middle is
	// 3 m up is under its level, and the one at 8 m stands through it
	found := footings(world, maths.V(40, 10, 0))
	if len(found) != 1 || math.Abs(found[0].East-57.75) > 1e-9 {
		t.Fatalf("the world's grids stand on %+v", found)
	}
}
