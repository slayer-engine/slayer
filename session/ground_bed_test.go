package session

import (
	"os"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// The distillery's ground study, as it was drawn, and with a bed under
// its sea: a Copernicus surface model whose sea is a flat face at nought,
// a terrain sea half a metre up, and an ocean of an 8 m/s wind.
const (
	studyAsDrawn = "../testdata/sea-cpu/ground-study.yaml"
	studyBedded  = "../testdata/sea-cpu/ground-study-bed.yaml"
)

// the sheet the tests lay: a window of so many samples, ten metres apart,
// the model's sea in its first columns and land past them
const (
	sheetAcross = 41 // picked: four hundred metres east
	sheetDown   = 11 // picked: a hundred metres south
	sheetLand   = 30 // picked: the first column of land
	sheetProbed = 10 // picked: the columns read, two hundred metres out
	landHeight  = 20 // picked: a cliff's height above the sea, in metres
	studySeed   = 11 // the study's ocean's seed
)

// the beach the run-up is read on: the model's sea, then land rising a
// metre each ten-metre step, a face of 0.1
const (
	beachAcross = 21 // picked: two hundred metres east
	beachDown   = 5  // picked: fifty metres south
	beachLand   = 10 // picked: the first column of land
	// beachRunup is the most the swash may run up this beach. Stockdon,
	// Holman, Howd and Sallenger 2006 (Coastal Engineering 53, 573-588,
	// eq. 3, arid's runup) give R2 = 0.57 m for the study's sea, H 1.19 m
	// and L 32.9 m, on a face of 0.1; one metre is picked over it.
	beachRunup = 1.0
	// wallSlope is a shelf so steep it is a wall: the set's steepest.
	wallSlope = 10
)

// studySet is one of the study's set files, read.
func studySet(t *testing.T, path string) set.Set {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	return read
}

// modelsSea is the sheet: the model's flat sea at nought, then land.
func modelsSea(column, _ int) float64 {
	if column < sheetLand {
		return 0
	}
	return landHeight
}

// beach is the model's sea at nought, then land a metre up rising a
// metre a column.
func beach(column, _ int) float64 {
	if column < beachLand {
		return 0
	}
	return float64(1 + column - beachLand)
}

// drownedSheet stages a set's ocean over the sheet as a draw does: the
// scene's lowest height found, the bed the terrain says laid, and the
// sea put over the ground. It gives the sea that meets the ground.
func drownedSheet(t *testing.T, path string) *arid.Sea {
	t.Helper()
	read := studySet(t, path)
	ground, _ := read.Ground()
	level, _ := ground.Sea()
	making := testStaging()
	making.ground = shoreWindow(t, sheetAcross, sheetDown, modelsSea)
	making.lowest = making.ground.Lowest()
	making.bedded(ground)
	making.world.OceanSurface = &thing.OceanSurface{
		Boundary: &thing.Thing{Shape: studySea(t, read)},
		Mean:     maths.V(0, level-making.lowest, 0)}
	if err := making.shored(read); err != nil {
		t.Fatal(err)
	}
	return making.world.OceanSurface.Boundary.Shape.(*arid.Sea)
}

// studySea is the open sea a set's ocean says, at time nought.
func studySea(t *testing.T, read set.Set) *arid.Sea {
	t.Helper()
	open, err := arid.NewSea(madeSea(read), 0, studySeed)
	if err != nil {
		t.Fatal(err)
	}
	return open
}

// sheetFoam is the share of the sea over the sheet that is foam, read in
// the middle of each cell of its first columns, far out.
func sheetFoam(sea *arid.Sea) float64 {
	const apart, middle = 10, 5 // the sheet's step and half of it
	var sum float64
	var count int
	for column := range sheetProbed {
		for row := range sheetDown - 1 {
			share, _ := sea.Foam(maths.V(middle+apart*float64(column), 0,
				middle+apart*float64(row)))
			sum += share
			count++
		}
	}
	return sum / float64(count)
}

// TestTheStudysShallowSeaLimitsWaves checks that staging caps the wave
// height at the depth of the model's shelf and leaves water between
// foaming crests.
func TestTheStudysShallowSeaLimitsWaves(t *testing.T) {
	const depth = 0.5 // The study's sea level above the model's flat bed.
	sea := drownedSheet(t, studyAsDrawn)
	if reach := sea.Pack().Reach; !(reach > 0 && reach <= depth) {
		t.Errorf("wave reach is %g m, want positive and at most %g m", reach, depth)
	}
	if foam := sheetFoam(sea); !(foam > 0 && foam < 1) {
		t.Errorf("the sea over the shelf is %g foam, want foam and water", foam)
	}
}

// With a bed under the model's sea the waves stand whole far out, and
// the sea there is water, white only where the wind whitens it.
func TestTheStudysSeaOverABedIsWater(t *testing.T) {
	const whitened = 0.05 // picked: ten times the study's whitecap cover
	sea := drownedSheet(t, studyBedded)
	if foam := sheetFoam(sea); !(foam < whitened) {
		t.Errorf("the sea over the bed is %g foam, want under %g", foam,
			whitened)
	}
	down := maths.Ray{At: maths.V(35, landHeight, 55), // picked: far out
		Dir: maths.V(0, -1, 0)}
	if _, hit := sea.Hit(down, 0, 2*landHeight); !hit {
		t.Error("no water over the bed")
	}
}

// beachRunupOn is the most the study's swash runs up the beach with the
// model's sea laid at a slope to the study's bed's depth.
func beachRunupOn(t *testing.T, slope float64) float64 {
	t.Helper()
	read := studySet(t, studyBedded)
	ground, _ := read.Ground()
	level, _ := ground.Sea()
	depth, _, _ := ground.Bed()
	window, _ := shoreWindow(t, beachAcross, beachDown, beach).Bedded(level,
		depth, slope)
	_, line, err := studySea(t, read).Surf(madeSea(read), window, 0, 0,
		level)
	if err != nil {
		t.Fatal(err)
	}
	return line.RunupMost
}

// On the study's shelf the swash runs up the beach no further than
// Stockdon's run-up of the study's sea on the beach's own face.
func TestTheSwashOnTheStudysShelfIsTheBeachs(t *testing.T) {
	ground, _ := studySet(t, studyBedded).Ground()
	_, slope, _ := ground.Bed()
	if runup := beachRunupOn(t, slope); !(runup > 0 &&
		runup < beachRunup) {
		t.Errorf("the swash runs %g m up, want above 0 and under %g",
			runup, beachRunup)
	}
}

// Anti: a bed laid as a wall one step off the shore runs the swash up
// past anything the study's sea can do.
func TestTheSwashOffAWallRunsPastTheBeachs(t *testing.T) {
	if runup := beachRunupOn(t, wallSlope); !(runup > beachRunup) {
		t.Errorf("the swash runs %g m up, want over %g", runup,
			beachRunup)
	}
}

// Anti: a terrain that says no bed keeps its ground and says nothing of
// a bed.
func TestBeddedLeavesAGroundWithNoBed(t *testing.T) {
	read := studySet(t, studyAsDrawn)
	ground, _ := read.Ground()
	making := testStaging()
	making.ground = shoreWindow(t, sheetAcross, sheetDown, modelsSea)
	making.bedded(ground)
	if height := making.ground.At(0, 0); height != 0 {
		t.Errorf("the model's sea was laid at %g", height)
	}
	if len(making.given.cached) != 0 {
		t.Errorf("the notes say %v", making.given.cached)
	}
}
