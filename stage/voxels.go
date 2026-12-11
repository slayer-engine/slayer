package stage

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/set"
)

type voxelMeshIdentity struct {
	digest [32]byte
	model  int
	size   float64
	pitch  float64
	amount float64
}

type stagedVoxelMesh struct {
	parts   []voxel.PaintedSurface
	palette [256]maths.Light
	rise    float64
}

type voxelMeshMaterial struct {
	stock  *thing.Material
	colour maths.Light
}

// voxels places native grids and palette-aware mesh surfaces with the
// same centre, turn and authored identity.
func voxels(world *thing.World, said set.World,
	worn map[string]*thing.Material, shift maths.Vec, eye *strategies.Eye) error {
	surfaces := make(map[voxelMeshIdentity]*stagedVoxelMesh)
	materials := make(map[voxelMeshMaterial]*thing.Material)
	for _, each := range said.Voxels() {
		stock := worn[each.Material()]
		place := voxelPlace(each, shift)
		author := thing.AuthorRef{Collection: "scene.world.voxels", Name: each.Name()}
		if each.AsMesh() {
			digest, model, size := each.MeshIdentity()
			pitch := voxelPitch(each, said.Unit(), place.Origin, eye)
			key := voxelMeshIdentity{digest: digest, model: model, size: size, pitch: pitch, amount: each.MeshSmoothing()}
			made, found := surfaces[key]
			if !found {
				var err error
				made, err = sampleVoxelMesh(each, pitch, said.Unit())
				if err != nil {
					return fmt.Errorf("voxel grid %s at %g m: %w", each.Name(), pitch, err)
				}
				surfaces[key] = made
			}
			if made.rise != 0 {
				place.Origin.Y += made.rise
			}
			addVoxelSurfaces(world, made, stock, materials, place, author)
			continue
		}
		own := *stock
		own.Texture = each.Grid().Paint()
		part := world.Add(thing.Thing{Shape: each.Grid(), Material: &own,
			Motion: thing.Still(place)})
		world.RecordAuthor(part, author)
	}
	return nil
}

// voxelPitch chooses the voxel sample pitch for the staged camera distance.
func voxelPitch(part set.Voxels, unit float64, middle maths.Vec, eye *strategies.Eye) float64 {
	levels := part.Detail()
	if len(levels) == 0 {
		return part.CellSize()
	}
	pitch := levels[0].Size
	extent := part.Dimensions().Len() * (part.CellSize() / unit)
	if eye == nil || !eye.SeesBall(middle, extent/2) {
		return pitch
	}
	pixels := eye.Span(middle, extent)
	for _, level := range levels[1:] {
		if pixels < level.Pixels {
			break
		}
		pitch = level.Size
	}
	return pitch
}

// sampleVoxelMesh samples the voxel field and collects its material-separated meshes.
func sampleVoxelMesh(part set.Voxels, pitch, unit float64) (*stagedVoxelMesh, error) {
	grid, surfaces, err := part.SampleSurface(pitch, unit)
	if err != nil {
		return nil, err
	}
	height := part.Dimensions().Y * (part.CellSize() / unit)
	rise := (grid.Dims().Y*grid.Size() - height) / 2
	return &stagedVoxelMesh{parts: surfaces, palette: grid.Palette, rise: rise}, nil
}

// addVoxelSurfaces places the staged voxel meshes with their palette finishes.
func addVoxelSurfaces(world *thing.World, made *stagedVoxelMesh,
	stock *thing.Material,
	materials map[voxelMeshMaterial]*thing.Material, place maths.Subspace,
	author thing.AuthorRef) {
	for _, surface := range made.parts {
		colour := made.palette[surface.Paint]
		key := voxelMeshMaterial{stock: stock, colour: colour}
		material := materials[key]
		if material == nil {
			own := *stock
			own.Colour, own.Texture = colour, nil
			material = &own
			materials[key] = material
		}
		part := world.Add(thing.Thing{Shape: surface.Mesh, Material: material,
			Motion: thing.Still(place)})
		world.RecordAuthor(part, author)
	}
}

// voxelPlace is where a grid stands: its middle, moved by shift, and turned
// about the vertical by its turn, clockwise seen from above, negated as a
// box's heading is. A grid that says no turn keeps the zero turn.
func voxelPlace(each set.Voxels, shift maths.Vec) maths.Subspace {
	var turn maths.Orientation
	if degrees, said := each.Turn(); said {
		turn = maths.Rotation(maths.YAxis, -degrees*maths.Degree)
	}
	return maths.NewSubspace(moved(each.Middle(), shift), turn, 0)
}
