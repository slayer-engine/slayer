package set

import (
	"crypto/sha256"

	"github.com/slayer-engine/manufactory/manufacture"
	"gopkg.in/yaml.v3"
)

// vehicleRecipe reads a profile path, registered model and optional vehicle view.
func (reading reader) vehicleRecipe(name, block *yaml.Node) error {
	var file, model, view string
	if err := reading.keys(block, map[string]step{
		"vehicle": func(_, value *yaml.Node) error {
			return reading.keys(value, map[string]step{
				"file": reading.text(&file), "kind": reading.text(&model), "view": reading.word(&view, "installed"),
			}, nil)
		},
	}, nil); err != nil {
		return err
	}
	if (file == "") == (model == "") {
		return reading.refuse(block, "vehicle requires exactly one of file or kind")
	}
	if model != "" {
		row, err := manufacture.VehicleNamed(model)
		if err != nil {
			return reading.refuse(block, "%v", err)
		}
		if view == "installed" {
			row, err = manufacture.VehicleAssembly(row)
			if err != nil {
				return reading.refuse(block, "%v", err)
			}
		}
		reading.set.recipes[name.Value] = Recipe{kind: manufacture.VehicleProfileKind, profileKind: &row}
		return nil
	}
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	row, err := manufacture.ReadVehicleProfile(path, raw)
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	if view == "installed" {
		row, err = manufacture.VehicleAssembly(row)
		if err != nil {
			return reading.refuse(block, "%v", err)
		}
	}
	reading.set.recipes[name.Value] = Recipe{kind: manufacture.VehicleProfileKind, profileKind: &row,
		profilePath: path, profileDigest: sha256.Sum256(raw)}
	return nil
}
