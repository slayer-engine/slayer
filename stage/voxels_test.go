package stage_test

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
	"github.com/slayer-engine/slayer/trace"
)

// pairFile is a .vox file of two cubes side by side, east and west: the
// west one red, paint 1, and the east one green, paint 2.
func pairFile(t *testing.T) []byte {
	t.Helper()
	file := vox.File{Painted: true, Models: []vox.Model{{Size: [3]int{2, 1, 1},
		Voxels: []vox.Voxel{{X: 0, Y: 0, Z: 0, Paint: 1},
			{X: 1, Y: 0, Z: 0, Paint: 2}}}}}
	file.Palette[1] = [4]uint8{255, 0, 0, 255}
	file.Palette[2] = [4]uint8{0, 255, 0, 255}
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// pairWorld is the world of a set holding the pair, a metre a cube, its
// middle at the place given and turned as given, of clay, beside a box of
// the same clay.
func pairWorld(t *testing.T, at, turn string) set.World {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "pair.vox"), pairFile(t),
		0o600); err != nil {
		t.Fatal(err)
	}
	source := `scene:
  world:
    materials:
      clay: {colour: {srgb_linear: [0.5, 0.5, 0.5]}, source: eye}
    boxes:
      plinth: {material: clay, middle: [0, 0, -5], size: [1, 1, 1], source: eye}
    voxels:
      pair:
        file: pair.vox
        at: ` + at + `
        size: {value: 1, unit: m}
` + turn + `        material: clay
        source: eye
`
	read, err := set.Read(filepath.Join(folder, "pair.yaml"), []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	said, ok := read.World()
	if !ok {
		t.Fatal("no world")
	}
	return said
}

// pairOf is the staged thing the pair became, found by its author.
func pairOf(t *testing.T, world *thing.World) *thing.Thing {
	t.Helper()
	for _, part := range world.Things {
		if author, ok := world.AuthorOf(part); ok &&
			author.Collection == "scene.world.voxels" {
			if author.Name != "pair" {
				t.Fatalf("authored as %q", author.Name)
			}
			return part
		}
	}
	t.Fatal("no thing is authored as a voxel grid")
	return nil
}

// A grid is staged as the grid itself, moved by the shift, its author
// the set's voxels, wearing its own copy of its material painted by the
// grid; the box of the same material keeps the material as it was.
func TestAVoxelGridIsStagedInItsOwnMaterial(t *testing.T) {
	said := pairWorld(t, "[1, 2, 3]", "")
	world := thing.NewWorld()
	if err := stage.Add(world, said, maths.V(10, 0, 0)); err != nil {
		t.Fatal(err)
	}
	pair := pairOf(t, world)
	if _, isGrid := pair.Shape.(*voxel.Grid); !isGrid {
		t.Fatalf("the pair is a %T", pair.Shape)
	}
	if got := pair.At(0).Origin; got != maths.V(11, 3, -2) {
		t.Errorf("the pair stands at %v", got)
	}
	if pair.Material.Name != "clay" || pair.Material.Texture == nil {
		t.Errorf("the pair wears %+v", pair.Material)
	}
	for _, part := range world.Things {
		if part != pair && part.Material.Texture != nil {
			t.Errorf("the box's clay was painted: %v", part.Material.Texture)
		}
	}
	if p := pair.Material.Texture.At(maths.V(-0.5, 0, 0.5)); p.R <= p.G {
		t.Errorf("the west cube is painted %v", p)
	}
}

// A turn of a quarter, clockwise seen from above, turns the grid's east
// to the south, which is the world's plus z, as a box's heading does.
func TestAVoxelGridTurnsClockwiseSeenFromAbove(t *testing.T) {
	said := pairWorld(t, "[0, 0, 0]", "        turn: {value: 90, unit: deg}\n")
	world, err := stage.World(said)
	if err != nil {
		t.Fatal(err)
	}
	east := pairOf(t, world).At(0).Orientation.Out(maths.XAxis)
	if !east.Near(maths.V(0, 0, 1), 1e-12) {
		t.Errorf("east is turned to %v", east)
	}
}

// Slayer's tracer draws a set with a grid in it: from the south, a
// picture 64 by 48 meets the grid's south face, nine and a half metres
// off, red on the west and green on the east, and the sky past it.
func TestTheTracerDrawsAVoxelSet(t *testing.T) {
	world, err := stage.World(pairWorld(t, "[0, 0, 0]", ""))
	if err != nil {
		t.Fatal(err)
	}
	world.Lamp(thing.Sun(maths.V(0, 0, 1), maths.Grey(1)))
	eye := maths.NewSubspace(maths.V(0, 0, 10),
		maths.LookAt(maths.V(0, 0, 10), maths.V(0, 0, 0)), 1)
	lens, err := film.PinholeOf(0.5)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := trace.Render(world, eye, lens, time.Duration(0), 64, 48)
	if err != nil {
		t.Fatal(err)
	}
	west, east, sky := picture.At(26, 24), picture.At(38, 24),
		picture.At(2, 2)
	for _, met := range []struct {
		name  string
		depth float32
	}{{"west", west.Depth}, {"east", east.Depth}} {
		if math.Abs(float64(met.depth)-9.5) > 0.05 {
			t.Errorf("the %s cube was met %v away, wanted 9.5", met.name,
				met.depth)
		}
	}
	if west.R <= west.G || east.G <= east.R {
		t.Errorf("west came back %v and east %v", west, east)
	}
	if !math.IsInf(float64(sky.Depth), 1) {
		t.Errorf("the corner met something %v away", sky.Depth)
	}
}

func TestWrappedVoxelPlacementKeepsPaintAndAuthor(t *testing.T) {
	said := pairWorld(t, "[1, 2, 3]", "        mesh: true\n")
	world := thing.NewWorld()
	if err := stage.Add(world, said, maths.V(10, 0, 0)); err != nil {
		t.Fatal(err)
	}
	painted := map[maths.Light]bool{}
	for _, part := range world.Things {
		author, authored := world.AuthorOf(part)
		if !authored || author.Collection != "scene.world.voxels" {
			if part.Material.Texture != nil || part.Material.Colour != maths.Grey(0.5) {
				t.Errorf("the plinth's shared material changed: %+v", part.Material)
			}
			continue
		}
		if _, ok := part.Shape.(*shape.MeshGroup); !ok {
			t.Errorf("voxel placement is a %T", part.Shape)
		}
		if author.Name != "pair" || part.At(0).Origin != maths.V(11, 3, -2) {
			t.Errorf("mesh has author %v and origin %v", author, part.At(0).Origin)
		}
		if part.Material.Texture != nil {
			t.Errorf("mesh retained a voxel texture")
		}
		painted[part.Material.Colour] = true
	}
	if len(painted) != 2 {
		t.Fatalf("expected two palette materials, got %v", painted)
	}
	for _, paint := range []voxel.Voxel{1, 2} {
		if want := said.Voxels()[0].Grid().Palette[paint]; !painted[want] {
			t.Errorf("paint %d (%v) is absent from the mesh materials", paint, want)
		}
	}
}
