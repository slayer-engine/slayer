package set_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
	"github.com/slayer-engine/slayer/set"
)

// rockFile is a .vox file of one model, 3 cubes east, 2 north and 1 up:
// two cubes of paint 1 along the south edge, one of paint 2 in the north
// east corner.
func rockFile(t *testing.T) []byte {
	t.Helper()
	file := vox.File{Painted: true, Models: []vox.Model{{Size: [3]int{3, 2, 1},
		Voxels: []vox.Voxel{{X: 0, Y: 0, Z: 0, Paint: 1},
			{X: 1, Y: 0, Z: 0, Paint: 1}, {X: 2, Y: 1, Z: 0, Paint: 2}}}}}
	file.Palette[1] = [4]uint8{200, 80, 40, 255}
	file.Palette[2] = [4]uint8{40, 160, 60, 255}
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// rockSet is a set of one voxel grid, the rock, whose block is given, of
// the clay material, beside its file; it is the path of the set.
func rockSet(t *testing.T, block string) (string, []byte) {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "rock.vox"), rockFile(t),
		0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(folder, "rock.yaml"), []byte(`scene:
  world:
    materials:
      clay: {colour: {srgb_linear: [0.5, 0.5, 0.5]}, source: eye}
    voxels:
      rock:
` + block)
}

// rockBlock is the rock as a set would say it: every key there is.
const rockBlock = `        file: rock.vox
        model: 0
        at: [1, 2, 3]
        size: {value: 0.5, unit: m}
        turn: {value: 90, unit: deg}
        material: clay
        smooth: [2]
        source: eye
`

// A voxel grid is read from the file beside the set: its model turned to
// slayer's axes, as long a cube as it says, where it says, turned as it
// says, of its material, its smooth paint smooth and no other.
func TestAVoxelGridIsReadFromBesideTheSet(t *testing.T) {
	read, err := set.Read(rockSet(t, rockBlock))
	if err != nil {
		t.Fatal(err)
	}
	world, _ := read.World()
	grids := world.Voxels()
	if len(grids) != 1 {
		t.Fatalf("%d grids", len(grids))
	}
	rock := grids[0]
	turn, turned := rock.Turn()
	if rock.Name() != "rock" || rock.Material() != "clay" ||
		rock.File() != "rock.vox" || !turned || turn != 90 {
		t.Errorf("name %q, material %q, file %q, turn %v %v", rock.Name(),
			rock.Material(), rock.File(), turn, turned)
	}
	if rock.Middle() != maths.V(1, 3, -2) {
		t.Errorf("middle %v, wanted east 1, up 3, north 2", rock.Middle())
	}
	g := rock.Grid()
	if g.Dims() != maths.V(3, 1, 2) || g.Size() != 0.5 {
		t.Errorf("dims %v, size %v", g.Dims(), g.Size())
	}
	if !g.Smooth[2] || g.Smooth[1] {
		t.Errorf("smooth 1 %v, smooth 2 %v", g.Smooth[1], g.Smooth[2])
	}
	if g.At(2, 0, 0) != 2 || g.At(0, 0, 1) != 1 {
		t.Errorf("the north east cube is %d, the south west %d",
			g.At(2, 0, 0), g.At(0, 0, 1))
	}
}

// A world whose unit is two metres makes a cube of half a metre a quarter
// of its unit long; a grid that says no turn has none, and no model is
// the file's first.
func TestAVoxelGridIsSizedInTheWorldsUnit(t *testing.T) {
	file, source := rockSet(t, `        file: rock.vox
        at: [0, 0, 0]
        size: {value: 0.5, unit: m}
        material: clay
        source: eye
`)
	source = []byte(strings.Replace(string(source), "  world:\n",
		"  world:\n    unit: 2\n", 1))
	read, err := set.Read(file, source)
	if err != nil {
		t.Fatal(err)
	}
	world, _ := read.World()
	rock := world.Voxels()[0]
	if _, turned := rock.Turn(); turned || rock.Grid().Size() != 0.25 {
		t.Errorf("turned %v, size %v", turned, rock.Grid().Size())
	}
}

// A set inside a bundle reads its grid's file from the bundle, by the
// path the set names, cleaned, as an import is read.
func TestAVoxelGridIsReadFromABundle(t *testing.T) {
	_, source := rockSet(t, strings.Replace(rockBlock, "file: rock.vox",
		"file: ./models/rock.vox", 1))
	var asked []string
	load := func(path string) (string, []byte, error) {
		asked = append(asked, path)
		if path == "models/rock.vox" {
			return path, rockFile(t), nil
		}
		return "", nil, errors.New("no such file in the bundle")
	}
	read, err := set.ReadWithBundleAssets("bundle/rock.yaml", source, load)
	if err != nil {
		t.Fatal(err)
	}
	world, _ := read.World()
	if len(world.Voxels()) != 1 || world.Voxels()[0].Grid() == nil ||
		len(asked) != 1 {
		t.Errorf("asked %v for %v", asked, world.Voxels())
	}
}

// A set that says the schema it keeps to may say voxels.
func TestTheSchemaTakesVoxels(t *testing.T) {
	file, source := rockSet(t, rockBlock)
	source = []byte("$schema: " + set.EcosystemSchema + "\n" +
		strings.Replace(string(source), "scene:\n", `scene:
  name: a rock
  film: {width: 64, height: 48, rays: 1, exposure: 1}
  cameras:
    near:
      location: {at: [3, -5, 1.6]}
      orientation: {look_at: [1, 2, 3]}
`, 1))
	if _, err := set.Read(file, source); err != nil {
		t.Fatal(err)
	}
}

// Every grid that cannot be read is refused, and the refusal says why:
// a key no grid has, a missing key, a file that is not there or not
// beside the set, a size that is not one, a material the world does not
// hold, a smooth paint the model does not wear, a model the file lacks.
// anti-test of TestAVoxelGridIsReadFromBesideTheSet
func TestAVoxelGridIsRefused(t *testing.T) {
	cases := map[string][2]string{
		"an unknown key": {"source: eye",
			"source: eye\n        colour: red"},
		"no file":             {"        file: rock.vox\n", ""},
		"no source":           {"        source: eye\n", ""},
		"a missing file":      {"rock.vox", "gone.vox"},
		"an absolute file":    {"rock.vox", "/tmp/rock.vox"},
		"a file above it":     {"rock.vox", "../rock.vox"},
		"a size of none":      {"value: 0.5", "value: 0"},
		"a negative size":     {"value: 0.5", "value: -1"},
		"a size of a speck":   {"value: 0.5", "value: 9e-7"},
		"a size in feet":      {"unit: m}", "unit: ft}"},
		"a bare size":         {"size: {value: 0.5, unit: m}", "size: 0.5"},
		"a turn past a turn":  {"value: 90", "value: 400"},
		"an unknown material": {"material: clay", "material: slate"},
		"an unworn paint":     {"smooth: [2]", "smooth: [3]"},
		"no paint":            {"smooth: [2]", "smooth: [0]"},
		"a paint past 255":    {"smooth: [2]", "smooth: [256]"},
		"a paint twice":       {"smooth: [2]", "smooth: [2, 2]"},
		"a paint list of one": {"smooth: [2]", "smooth: 2"},
		"a model it lacks":    {"model: 0", "model: 1"},
		"a model in halves":   {"model: 0", "model: 0.5"},
		"a place of two":      {"at: [1, 2, 3]", "at: [1, 2]"},
	}
	for name, change := range cases {
		block := strings.Replace(rockBlock, change[0], change[1], 1)
		if block == rockBlock {
			t.Fatalf("%s: the change %q is not in the block", name, change[0])
		}
		if _, err := set.Read(rockSet(t, block)); err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// A set read in isolation, with only a profile loader, has no files
// beside it, and a voxel grid in it is refused; so is a file the bundle
// does not hold.
// anti-test of TestAVoxelGridIsReadFromABundle
func TestAVoxelGridIsRefusedWhereItsFileCannotBeRead(t *testing.T) {
	_, source := rockSet(t, rockBlock)
	none := func(string) (string, []byte, error) {
		return "", nil, errors.New("no file")
	}
	if _, err := set.ReadWithProfileAssets("rock.yaml", source,
		none); err == nil {
		t.Error("an isolated set read a voxel file")
	}
	if _, err := set.ReadWithBundleAssets("rock.yaml", source,
		none); err == nil {
		t.Error("a bundle without the file read the grid")
	}
	// a little more than a full model of 256 cubes a side and a palette
	big := func(path string) (string, []byte, error) {
		return path, make([]byte, 1<<26+1<<17), nil
	}
	if _, err := set.ReadWithBundleAssets("rock.yaml", source,
		big); err == nil {
		t.Error("a bundle's file past the most a model takes was read")
	}
}
