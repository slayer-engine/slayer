package trace

import (
	"context"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

const (
	// groveSize is how many things share one mesh.
	groveSize = 32
	// groveCell is the voxel pitch the grove is cast at.
	groveCell = .25
	// groveSpacing is the gap between things in the grove, in metres.
	groveSpacing = 3.0
	// groveBigScale is the second scale used for the two scale test.
	groveBigScale = 2.0
)

// octahedron is a small closed mesh, wound outward.
func octahedron(t testing.TB) *shape.Mesh {
	t.Helper()
	corners := []maths.Vec{maths.V(1, 0, 0), maths.V(-1, 0, 0), maths.V(0, 1, 0), maths.V(0, -1, 0), maths.V(0, 0, 1), maths.V(0, 0, -1)}
	var faces [][3]int
	for x := range 2 {
		for y := range 2 {
			for z := range 2 {
				face := [3]int{x, 2 + y, 4 + z}
				if (x+y+z)%2 == 1 {
					face[1], face[2] = face[2], face[1]
				}
				faces = append(faces, face)
			}
		}
	}
	made, err := shape.NewMesh(corners, faces, nil, false)
	if err != nil || !made.Closed() {
		t.Fatalf("octahedron closed %t: %v", made != nil && made.Closed(), err)
	}
	return made
}

// grove is a pane and groveSize things on one mesh, every second thing at
// bigScale when that is not one.
func grove(made shape.Shape, bigScale float64) *thing.World {
	things := []*thing.Thing{portalPane()}
	for i := range groveSize {
		space := maths.Subspace{Origin: maths.V(float64(i)*groveSpacing, 0, -groveSpacing)}
		if i%2 == 1 {
			space.Scale = bigScale
		}
		things = append(things, &thing.Thing{Shape: made, Material: &thing.Material{Glow: maths.RGB(0, 1, 0)}, Motion: thing.Still(space)})
	}
	return &thing.World{Things: things}
}

// groveWorlds prepares portal worlds for a grove with one moment offset and
// a voxel crossing.
func groveWorlds(ctx context.Context, made shape.Shape, bigScale float64) (*portalWorlds, error) {
	earlier := -time.Second
	kind := extant.Voxel
	config := Paint{
		VoxelCell: groveCell,
		Portals:   []Portal{{Surface: 1, Front: Crossing{Moment: &earlier, Extant: &kind}}},
		MomentWorld: func(context.Context, time.Duration) (*thing.World, error) {
			return grove(made, bigScale), nil
		},
	}
	world := grove(made, bigScale)
	scene, err := stagePortalScene(ctx, view{world: world, at: 3 * time.Second, width: 1, height: 1, rays: 1}, config)
	if err != nil {
		return nil, err
	}
	return scene.portalWorlds, nil
}

// castsMade counts the distinct voxel grids across every cast world, which
// is how many times castSolid produced one.
func castsMade(w *portalWorlds) int {
	grids := map[any]bool{}
	for _, scene := range w.casts {
		for _, placed := range scene.crowd.things {
			if solid, ok := placed.thing.Shape.(voxelSolid); ok {
				grids[solid.grid] = true
			}
		}
	}
	return len(grids)
}

// TestCastOncePerSharedShape checks that 32 things on one mesh, at one scale
// and two moments, are cast once and draw one cast's cells.
func TestCastOncePerSharedShape(t *testing.T) {
	w, err := groveWorlds(t.Context(), octahedron(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.casts) != 2 {
		t.Fatalf("%d cast worlds, want 2", len(w.casts))
	}
	one := 0
	for _, placed := range w.casts[0].crowd.things {
		if solid, ok := placed.thing.Shape.(voxelSolid); ok {
			dims := solid.grid.Dims()
			one = int(dims.X * dims.Y * dims.Z)
			break
		}
	}
	if got := castsMade(w); got != 1 || w.cells != one || one == 0 {
		t.Fatalf("%d casts and %d cells, want 1 cast of %d cells", got, w.cells, one)
	}
}

// TestCastTwiceForTwoScales checks that the same mesh at two scales is cast
// once for each local cell size.
func TestCastTwiceForTwoScales(t *testing.T) {
	w, err := groveWorlds(t.Context(), octahedron(t), groveBigScale)
	if err != nil {
		t.Fatal(err)
	}
	if got := castsMade(w); got != 2 {
		t.Fatalf("%d casts, want 2", got)
	}
}

// BenchmarkPrepareGrove measures preparing portal worlds for a grove of
// things on one closed mesh, with a moment offset and a voxel crossing.
func BenchmarkPrepareGrove(b *testing.B) {
	made := octahedron(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := groveWorlds(b.Context(), made, 1); err != nil {
			b.Fatal(err)
		}
	}
}
