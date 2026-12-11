package set

import (
	"github.com/slayer-engine/scrith/scene/voxel/carve"
	yaml "gopkg.in/yaml.v3"
)

const mostVoxelLevels = 8

// voxelDetail reads the ordered local detail definitions for an authored voxel object.
func (reading reader) voxelDetail(target *[]VoxelDetail) step {
	return func(name, list *yaml.Node) error {
		if list.Kind != yaml.SequenceNode ||
			len(list.Content) < 1 || len(list.Content) > mostVoxelLevels {
			return reading.refuse(list, "%s needs one to %d levels", name.Value, mostVoxelLevels)
		}
		for i, row := range list.Content {
			var level VoxelDetail
			err := reading.keys(row, map[string]step{
				"pixels": reading.number(&level.Pixels, 0, farthest),
				"size":   reading.quantity(&level.Size, "m", leastCube, farthest),
			}, nil)
			if err != nil {
				return err
			}
			if err := reading.all(row, "a voxel detail level", "pixels", "size"); err != nil {
				return err
			}
			if i == 0 {
				if level.Pixels != 0 {
					return reading.refuse(row, "voxel detail must start at zero pixels")
				}
			} else {
				previous := (*target)[i-1]
				if level.Pixels <= previous.Pixels || level.Size >= previous.Size {
					return reading.refuse(row, "voxel detail needs increasing pixels and decreasing cell sizes")
				}
			}
			*target = append(*target, level)
		}
		return nil
	}
}

// voxelRecipe reads and attaches the checked continuous carve recipe.
func (reading reader) voxelRecipe(part *Voxels, data []byte) error {
	recipe, err := carve.Read(data)
	if err != nil {
		return reading.refuse(part.node, "voxel spec %s: %v", part.spec, err)
	}
	for _, level := range part.detail {
		if _, err := recipe.GridSize(level.Size / part.size); err != nil {
			return reading.refuse(part.node, "voxel spec %s at %g m: %v", part.spec, level.Size, err)
		}
	}
	part.recipe = &recipe
	return nil
}
