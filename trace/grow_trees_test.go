package trace

import (
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/mesh/mocks"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// grownGrid is a flat grid of cells by cells squares, two faces each, at a
// height, large enough for its tree to be kept: no mesh of fewer faces
// looks at the shelf, so the shelf sees only trees grown for these.
func grownGrid(t *testing.T, cells int, height float64) *mesh.Mesh {
	t.Helper()
	var points []maths.Vec
	for row := range cells + 1 {
		for column := range cells + 1 {
			points = append(points, maths.V(float64(column), float64(row), height))
		}
	}
	var faces [][3]int
	stride := cells + 1
	for row := range cells {
		for column := range cells {
			low := row*stride + column
			faces = append(faces, [3]int{low, low + 1, low + stride},
				[3]int{low + 1, low + stride + 1, low + stride})
		}
	}
	made, err := mesh.New(points, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func TestStagingGrowsEveryPlacedMeshTreeBeforeARay(t *testing.T) {
	const cells = 64 // 8,192 faces, enough for a kept tree
	alone := grownGrid(t, cells, 0)
	member := grownGrid(t, cells, 1)
	group, err := shape.NewMeshGroup([]shape.MeshMember{{Mesh: member}})
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: alone, Material: &thing.Material{Colour: maths.Grey(0.5)}})
	world.Add(thing.Thing{Shape: group, Material: &thing.Material{Colour: maths.Grey(0.5)}})
	shelf := mocks.NewMockShelf(gomock.NewController(t))
	shelf.EXPECT().Look(gomock.Any()).Return(nil, nil).Times(2)
	shelf.EXPECT().Store(gomock.Any(), gomock.Any()).Return(nil).Times(2)
	mesh.KeepTreesOn(shelf)
	t.Cleanup(func() { mesh.KeepTreesOn(nil) })
	stage(world, 0)
	if tally := mesh.TreesKept(); tally.Grown != 2 {
		t.Fatalf("staging grew %+v, not the mesh's tree and the member's", tally)
	}
}
