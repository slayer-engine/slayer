package trace

import (
	"context"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/scene/shape"
)

// castAcross casts a shape at its own share of a cell and returns the grid.
func castAcross(t *testing.T, s shape.Shape) voxelSolid {
	t.Helper()
	budget := maxCastCells
	solid, err := castSolid(context.Background(), s, cellAcross(s), &budget)
	if err != nil {
		t.Fatal(err)
	}
	return solid.(voxelSolid)
}

// TestCellAcrossIsAShareOfTheThing holds that the cell is the largest side
// over DefaultVoxelsAcross, so a cast is that many voxels across.
func TestCellAcrossIsAShareOfTheThing(t *testing.T) {
	for _, radius := range []float64{.001, 1, 1000} {
		ball := shape.Sphere{Radius: radius}
		if got, want := cellAcross(ball), 2*radius/DefaultVoxelsAcross; math.Abs(got-want) > want*1e-12 {
			t.Errorf("radius %v: cell %v, want %v", radius, got, want)
		}
		if got := castAcross(t, ball).grid.Dims().X; got != DefaultVoxelsAcross {
			t.Errorf("radius %v: %v voxels across, want %d", radius, got, DefaultVoxelsAcross)
		}
	}
}

// TestABallCastsAlikeAtAnySize holds that a millimetre ball and a
// kilometre ball fill the same voxels.
func TestABallCastsAlikeAtAnySize(t *testing.T) {
	small, large := castAcross(t, shape.Sphere{Radius: .001}).grid, castAcross(t, shape.Sphere{Radius: 1000}).grid
	if small.Dims() != large.Dims() {
		t.Fatalf("dims %v and %v", small.Dims(), large.Dims())
	}
	dims := small.Dims()
	filled := 0
	for z := range int(dims.Z) {
		for y := range int(dims.Y) {
			for x := range int(dims.X) {
				if small.At(x, y, z) != large.At(x, y, z) {
					t.Fatalf("voxel %d %d %d differs", x, y, z)
				}
				if small.At(x, y, z) != 0 {
					filled++
				}
			}
		}
	}
	if filled == 0 {
		t.Error("the balls filled no voxels")
	}
}

// TestAShapeWithNoEdgeHasNoCellAcross holds that an endless shape has no
// share of a cell, which castSolid then refuses.
func TestAShapeWithNoEdgeHasNoCellAcross(t *testing.T) {
	if got := cellAcross(shape.Plane{}); got != 0 {
		t.Errorf("a plane's cell is %v, want nought", got)
	}
}
