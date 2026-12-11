package gpu

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// the kernel cannot walk a grid of cubes, so a world holding one is
// refused by name, saying the processor renderer draws it, and not drawn
// as nothing. Placing asks no device, so this needs no draw tag.
func TestAVoxelGridIsRefusedByName(t *testing.T) {
	g, err := voxel.New(maths.V(2, 2, 2), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	var cause unsupported
	err = newScene().place(&thing.Thing{Shape: g,
		Material: &thing.Material{Texture: g.Paint()}}, 0)
	if !errors.As(err, &cause) || cause.what != "a voxel grid, which "+
		"only the processor renderer (--renderer cpu) draws" {
		t.Errorf("a voxel grid: %v", err)
	}
}

func TestARefinedVoxelFieldPacksAsMetalTriangles(t *testing.T) {
	g, err := voxel.New(maths.V(8, 8, 8), 0.125)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := g.FieldSurface(func(p maths.Vec) (float64, voxel.Voxel) {
		return p.Len() - 0.31, 1
	}, 0.003)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	faces := 0
	for _, part := range parts {
		world.Add(thing.Thing{Shape: part.Mesh,
			Material: &thing.Material{Colour: maths.Grey(0.5)},
			Motion:   thing.Still(maths.Local())})
		faces += len(part.Mesh.(*shape.Mesh).Faces)
	}
	encoded := newScene()
	if err := encoded.things(world, 0); err != nil {
		t.Fatal(err)
	}
	if encoded.counts.instances != len(parts) || encoded.counts.triangles != faces ||
		len(encoded.bends.bytes) == 0 {
		t.Fatalf("Metal packed %d instances and %d triangles, want %d and %d with smooth normals",
			encoded.counts.instances, encoded.counts.triangles, len(parts), faces)
	}
}
