package set

import (
	"crypto/sha256"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/scrith/scene/voxel/carve"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
	yaml "gopkg.in/yaml.v3"
)

// Voxels is a grid from a .vox file or carve spec beside the set: which
// model of the file, where the middle of its box stands, how long a cube
// is, its turn, the material it wears, and the paints shaded as the
// surface they stand in for and not as cubes.
//
// the grid wears its material's own copy, the grid's paint its texture,
// so the material's colour is not read; its gloss and the rest are.
type Voxels struct {
	name, file, spec, material, source string
	model                              float64
	at                                 [3]float64
	size                               float64 // metres a cube
	turn                               *float64
	smooth                             []int
	mesh                               bool
	meshSmoothing                      float64
	grid                               *voxel.Grid
	recipe                             *carve.Spec
	detail                             []VoxelDetail
	assetPath                          string
	assetDigest                        [32]byte
	node                               *yaml.Node
}

// Name is the grid's name.
func (made Voxels) Name() string { return made.name }

// File is the model or spec it was read from, as the set names it.
func (made Voxels) File() string {
	if made.spec != "" {
		return made.spec
	}
	return made.file
}

// Material is the name of the material it wears.
func (made Voxels) Material() string { return made.material }

// Middle is where the middle of its box stands, in the world's space.
func (made Voxels) Middle() maths.Vec { return fromMap(made.at) }

// Turn is its turn about the vertical, in degrees clockwise seen from
// above, and whether the set says one.
func (made Voxels) Turn() (float64, bool) { return said(made.turn) }

// Grid is the cubes, each as long as the set says in the world's units,
// its smooth paints set. Procedural placements construct their grid at
// staging time. Whoever stages a stored grid reads it without changing it.
func (made Voxels) Grid() *voxel.Grid { return made.grid }

// AsMesh reports whether staging wraps the grid in palette meshes.
func (made Voxels) AsMesh() bool { return made.mesh }

// MeshSmoothing is the amount of rounding on the fitted triangle skin.
func (made Voxels) MeshSmoothing() float64 { return made.meshSmoothing }

// MeshIdentity identifies the voxel source, model and authoring scale.
func (made Voxels) MeshIdentity() ([32]byte, int, float64) {
	return made.assetDigest, int(made.model), made.size
}

// CellSize returns the authored pitch in metres.
func (made Voxels) CellSize() float64 { return made.size }

// Dimensions is the authored grid size, along renderer axes, in cells.
func (made Voxels) Dimensions() maths.Vec {
	if made.recipe != nil {
		dims := made.recipe.Dims
		return maths.V(float64(dims[0]), float64(dims[2]), float64(dims[1]))
	}
	return made.grid.Dims()
}

// Sample returns the model at pitch metres per cell in the caller's
// world units. Only a procedural spec can be sampled at a new pitch.
func (made Voxels) Sample(pitch, unit float64) (*voxel.Grid, error) {
	if made.recipe == nil {
		return made.grid, nil
	}
	return made.recipe.Sample(pitch/made.size, pitch/unit)
}

// SampleSurface builds the palette and meshes at the selected sampling pitch.
func (made Voxels) SampleSurface(pitch, unit float64) (*voxel.Grid, []voxel.PaintedSurface, error) {
	if made.recipe != nil && made.recipe.SurfaceTolerance != nil {
		return made.recipe.Surface(pitch/made.size, pitch/unit, made.meshSmoothing)
	}
	grid, err := made.Sample(pitch, unit)
	if err != nil {
		return nil, nil, err
	}
	surfaces, err := grid.FittedSurface(made.meshSmoothing)
	return grid, surfaces, err
}

// VoxelDetail is the pitch in metres used from the stated screen span.
type VoxelDetail struct {
	Pixels float64
	Size   float64
}

// Detail is the ladder from coarsest to finest, if the spec has one.
func (made Voxels) Detail() []VoxelDetail { return slices.Clone(made.detail) }

// HasVoxelDetail reports whether any voxel placement uses the camera.
func (made World) HasVoxelDetail() bool {
	return slices.ContainsFunc(made.voxels, func(part Voxels) bool {
		return len(part.detail) != 0
	})
}

// Voxels is every grid of cubes, in the order written.
func (made World) Voxels() []Voxels { return slices.Clone(made.voxels) }

// mostModel is the highest model number a set may name: a file's models
// are counted in a word.
const mostModel = math.MaxInt32

// leastCube is the shortest a voxel grid's cube may be, in metres: a
// micrometre. Picked: below it a grid is a speck to any camera on a set,
// and a size there a mistake of units.
const leastCube = 1e-6

// mostVoxelFile is the most bytes a .vox file may be: a model of 256
// cubes a side, every one filled, and its palette. Picked: room for that
// and no more, so a set cannot name a file that takes the machine.
const mostVoxelFile = 4*256*256*256 + 1<<16

// voxels reads each grid of cubes, by its name; the files are opened
// once the world is read, when its unit and materials are known.
func (reading reader) voxels(_, value *yaml.Node) error {
	return reading.each(value, func(name, block *yaml.Node) error {
		made := Voxels{name: name.Value, node: block}
		err := reading.keys(block, map[string]step{
			"file":   reading.text(&made.file),
			"spec":   reading.text(&made.spec),
			"detail": reading.voxelDetail(&made.detail),
			"model":  reading.whole(&made.model, 0, mostModel),
			"at":     reading.three(&made.at, -farthest, farthest),
			"size": reading.quantity(&made.size, "m", leastCube,
				farthest),
			"turn":           reading.heading(&made.turn),
			"material":       reading.text(&made.material),
			"smooth":         reading.paints(&made.smooth),
			"mesh":           reading.boolean(&made.mesh),
			"mesh-smoothing": reading.number(&made.meshSmoothing, 0, 1),
			"source":         reading.source(&made.source),
		}, nil)
		if err == nil {
			err = reading.all(block, "a voxel grid", "at", "size",
				"material", "source")
		}
		if err == nil && ((made.file == "") == (made.spec == "")) {
			err = reading.refuse(block, "a voxel grid needs exactly one of file and spec")
		}
		if err == nil && !filepath.IsLocal(made.File()) {
			err = reading.refuse(block, "voxel file %q is beside its set or "+
				"under it, not absolute and not above it", made.File())
		}
		if err == nil && made.meshSmoothing > 0 && !made.mesh {
			err = reading.refuse(block, "voxel mesh-smoothing needs mesh: true")
		}
		if err == nil && made.mesh && len(made.smooth) != 0 {
			err = reading.refuse(block,
				"voxel grid %s cannot combine mesh wrapping with smooth paints",
				made.name)
		}
		if err == nil && made.spec != "" && (!made.mesh || says(block, "model")) {
			err = reading.refuse(block, "a voxel spec needs mesh: true and uses no model number")
		}
		if err == nil && made.spec == "" && len(made.detail) != 0 {
			err = reading.refuse(block, "voxel detail needs a carve spec")
		}
		reading.set.world.voxels = append(reading.set.world.voxels, made)
		return err
	})
}

// paints is a step that reads a list of paints, each a whole number from
// one to 255 and none twice.
func (reading reader) paints(target *[]int) step {
	return func(name, value *yaml.Node) error {
		if value.Kind != yaml.SequenceNode {
			return reading.refuse(value, "%s takes a list of paints",
				name.Value)
		}
		for _, each := range value.Content {
			var paint int
			if err := reading.integer(&paint, 1, math.MaxUint8)(name,
				each); err != nil {
				return err
			}
			if slices.Contains(*target, paint) {
				return reading.refuse(each, "%s says paint %d twice",
					name.Value, paint)
			}
			*target = append(*target, paint)
		}
		return nil
	}
}

// voxelled opens each grid's file and reads its model, refusing a grid of
// a material the world does not hold, a file that is not there or not a
// .vox file of that model, and a smooth paint no cube of the model wears.
func (reading reader) voxelled() error {
	world := reading.set.world
	if world == nil || len(world.voxels) == 0 {
		return nil
	}
	if reading.profileAsset != nil && !reading.bundleImports {
		return fmt.Errorf("%s: isolated set does not support voxel files",
			reading.file)
	}
	for index := range world.voxels {
		if err := reading.voxelGrid(&world.voxels[index]); err != nil {
			return err
		}
	}
	return nil
}

// voxelGrid reads one grid's model, as voxelled says.
func (reading reader) voxelGrid(part *Voxels) error {
	world := reading.set.world
	if !slices.ContainsFunc(world.materials, func(held Material) bool {
		return held.name == part.material
	}) {
		return reading.refuse(part.node, "voxel grid %s is made of %q, and "+
			"the world holds no material by that name", part.name,
			part.material)
	}
	data, err := reading.voxelFile(part.File())
	if err != nil {
		return reading.refuse(part.node, "voxel grid %s: %v", part.name, err)
	}
	part.assetPath, err = filepath.Abs(filepath.Join(filepath.Dir(reading.file), part.File()))
	if err != nil {
		return reading.refuse(part.node, "voxel grid %s: %v", part.name, err)
	}
	part.assetDigest = sha256.Sum256(data)
	if part.spec != "" {
		return reading.voxelRecipe(part, data)
	}
	part.grid, err = vox.Read(data, int(part.model), part.size/world.unit)
	if err != nil {
		return reading.refuse(part.node, "voxel grid %s: %v", part.name, err)
	}
	for _, paint := range part.smooth {
		if !part.grid.Uses(voxel.Voxel(paint)) {
			return reading.refuse(part.node, "voxel grid %s: smooth paint "+
				"%d is worn by no cube of the model", part.name, paint)
		}
		part.grid.Smooth[paint] = true
	}
	return nil
}

// voxelFile is the bytes of a .vox file the set names: from the bundle
// when the set is read from one, as imports are, and otherwise from the
// folder the set file is in. A file past mostVoxelFile is refused.
func (reading reader) voxelFile(name string) ([]byte, error) {
	if reading.bundleImports {
		_, data, err := reading.profileAsset(filepath.ToSlash(
			filepath.Clean(name)))
		if err == nil && len(data) > mostVoxelFile {
			err = fmt.Errorf("%s is more than %d bytes", name, mostVoxelFile)
		}
		return data, err
	}
	opened, err := os.Open(filepath.Join(filepath.Dir(reading.file), name))
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	data, err := io.ReadAll(io.LimitReader(opened, mostVoxelFile+1))
	if err == nil && len(data) > mostVoxelFile {
		err = fmt.Errorf("%s is more than %d bytes", name, mostVoxelFile)
	}
	return data, err
}

// VoxelSources returns the decoded voxel sidecars and their exact hashes.
func (made Set) VoxelSources() (map[string][32]byte, error) {
	sources := map[string][32]byte{}
	if made.world == nil {
		return sources, nil
	}
	for _, grid := range made.world.voxels {
		if prior, ok := sources[grid.assetPath]; ok && prior != grid.assetDigest {
			return nil, fmt.Errorf("voxel source changed while reading: %s", grid.assetPath)
		}
		sources[grid.assetPath] = grid.assetDigest
	}
	return sources, nil
}

// LevelSet exposes a procedural voxel placement's field in part-local metres.
func (made Voxels) LevelSet() (voxel.SurfaceField, maths.Box, error) {
	if made.recipe == nil {
		return nil, maths.Box{}, fmt.Errorf("voxel placement %q needs a procedural recipe for level-set export", made.Name())
	}
	return made.recipe.LevelSet(made.size)
}
