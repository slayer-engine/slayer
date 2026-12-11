package trace

import (
	"context"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// slope is the half-space x + z at or below a level, a 45 degree slope, in
// a box big enough to cast.
type slope struct{ level float64 }

func (s slope) Bounds() maths.Box { return maths.Box{Min: maths.V(-2, -2, -2), Max: maths.V(2, 2, 2)} }

func (s slope) Distance(p maths.Vec) float64 { return (p.X + p.Z - s.level) / math.Sqrt2 }

// TestChooseKindFitsTheShape holds that a cell wholly inside is a cube, a
// cell wholly outside is left empty, and a cell a 45 degree slope cuts on
// its diagonal is the wedge that keeps the side below the slope.
func TestChooseKindFitsTheShape(t *testing.T) {
	origin := maths.V(0, 0, 0)
	if kind, keep, err := chooseKind(slope{level: 5}, origin, 1); err != nil || !keep || kind != voxel.Cube {
		t.Errorf("a cell inside chose %d, %t, %v; want a cube", kind, keep, err)
	}
	if _, keep, err := chooseKind(slope{level: -5}, origin, 1); err != nil || keep {
		t.Errorf("a cell outside was kept, %v", err)
	}
	kind, keep, err := chooseKind(slope{level: 1}, origin, 1)
	if err != nil || !keep || kind != voxel.Wedge(0, 2, 1, 1) {
		t.Errorf("a cell cut on its diagonal chose %d, %t, %v; want the wedge away from +x +z", kind, keep, err)
	}
}

// TestCutCastsMissWhereCubesHit holds that a cut cast of a ball misses a
// ray through a corner cell's empty part, where the cube cast meets the
// cube, and that a cast of cubes is unchanged.
func TestCutCastsMissWhereCubesHit(t *testing.T) {
	ball := shape.Sphere{Radius: 1}
	ray := maths.Ray{At: maths.V(.9, .49, -3), Dir: maths.ZAxis}
	room := maxCastCells
	cubes, err := castCells(context.Background(), ball, .5, false, &room)
	if err != nil {
		t.Fatal(err)
	}
	cut, err := castCells(context.Background(), ball, .5, true, &room)
	if err != nil {
		t.Fatal(err)
	}
	type hitter interface {
		Hit(maths.Ray, float64, float64) (float64, bool)
	}
	if at, ok := cubes.(hitter).Hit(ray, 0, 10); !ok || at != 2.5 {
		t.Errorf("the cube cast met the ray at %v, %t; want 2.5", at, ok)
	}
	if at, ok := cut.(hitter).Hit(ray, 0, 10); ok && at <= 2.5 {
		t.Errorf("the cut cast met the ray at %v, no later than the cube's face", at)
	}
}

// TestCastsKeyOnCut holds that a cast of cubes and a cut cast of one shape
// and cell are kept apart.
func TestCastsKeyOnCut(t *testing.T) {
	ball := shape.Sphere{Radius: 1}
	room := maxCastCells
	cubes, cut := &portalWorlds{}, &portalWorlds{cut: true}
	cut.solids = map[castKey]shape.Shape{}
	a, err := cubes.solid(context.Background(), ball, .5, &room)
	if err != nil {
		t.Fatal(err)
	}
	cut.solids[castKey{shape: ball, cell: .5}] = a
	b, err := cut.solid(context.Background(), ball, .5, &room)
	if err != nil {
		t.Fatal(err)
	}
	if a.(voxelSolid).grid == b.(voxelSolid).grid {
		t.Error("the cut cast took the cube cast's solid")
	}
}
