//go:build darwin && draw

package gpu

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// stagingWorld declares its things in an order that is neither the order
// they stand along x nor the order the kernel's tree holds them, with a
// hidden thing among them that trace does not number. By staging number:
//
//	1 a sphere at x=6        2 a group of meshes at x=10
//	3 a sphere at x=-6       4 a mesh at x=-12
//
// The hidden sphere stands at x=0 and is declared between 1 and 2.
func stagingWorld(t *testing.T) (*thing.World, map[float64]trace.SurfaceID) {
	t.Helper()
	group, triangle := groupFixture(t)
	solid := func() *thing.Material { return &thing.Material{Glow: maths.Grey(1)} }
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Material: solid(), Motion: at(6, 0, 0)})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Material: solid(), Motion: at(0, 0, 0),
		Attrs: thing.Attrs{Hidden: true}})
	world.Add(thing.Thing{Shape: group, Material: solid(), Motion: at(10, 0, 0)})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Material: solid(), Motion: at(-6, 0, 0)})
	world.Add(thing.Thing{Shape: shape.Shape(triangle), Material: solid(), Motion: at(-12, 0, 0)})
	return world, map[float64]trace.SurfaceID{6: 1, 10: 2, -6: 3, -12: 4}
}

func TestGPUCaptureNumbersSurfacesByStaging(t *testing.T) {
	world, want := stagingWorld(t)
	var rays []maths.Ray
	var xs []float64
	for x := range want {
		xs = append(xs, x)
	}
	slices.Sort(xs)
	for _, x := range xs {
		rays = append(rays, maths.Ray{At: maths.V(x, 0, 30), Dir: maths.V(0, 0, -1)})
	}
	// aimed past everything, and at the hidden sphere, which is not there
	rays = append(rays, maths.Ray{At: maths.V(40, 0, 30), Dir: maths.V(0, 0, -1)},
		maths.Ray{At: maths.V(0, 0, 30), Dir: maths.V(0, 0, -1)})
	met, err := CaptureHits(world, 0, len(rays), 1, rays)
	if err != nil {
		t.Fatal(err)
	}
	for index, x := range xs {
		if met[index].Surface != want[x] {
			t.Errorf("the thing at x=%g is surface %d, staging number %d",
				x, met[index].Surface, want[x])
		}
		if met[index].Kind == MetNothing || math.Abs(met[index].Depth-29) > 1.1 {
			t.Errorf("x=%g: kind %d at depth %g", x, met[index].Kind, met[index].Depth)
		}
	}
	for _, index := range []int{len(xs), len(xs) + 1} {
		if met[index].Kind != MetNothing || met[index].Surface != 0 {
			t.Errorf("ray %d met %+v where nothing stands", index, met[index])
		}
	}
}

// anti-test of TestGPUCaptureNumbersSurfacesByStaging: the fixture must
// make the kernel's own order of instances differ from staging order, or
// numbering by the kernel's order would pass it too.
func TestStagingWorldReordersTheKernelsInstances(t *testing.T) {
	world, _ := stagingWorld(t)
	encoded, err := encodeCells(world, maths.Subspace{}, nil, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	roots := encoded.placedThings[:3]
	if slices.IsSorted(roots) {
		t.Fatalf("the kernel holds the instances in staging order, %v; "+
			"the fixture does not test the mapping", roots)
	}
}
