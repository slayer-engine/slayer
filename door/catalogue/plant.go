package catalogue

import (
	"github.com/slayer-engine/manufactory/manufacture"
)

// plantSpec identifies a checked species and optional shoot or season. For
// a family the registry holds it names no file and the registry builds it.
type plantSpec struct {
	Family         string  `json:"family" yaml:"family"`
	File           string  `json:"file,omitempty" yaml:"file"`
	Species        string  `json:"species" yaml:"species"`
	Season         *string `json:"season,omitempty" yaml:"season"`
	Representation *string `json:"representation,omitempty" yaml:"representation"`
}

// plantKind builds the plant a spec names: by the registry when it names
// no file, else from the model book it names.
func plantKind(books *modelBooks, spec plantSpec, raw []byte) (manufacture.Kind, error) {
	if spec.File == "" {
		return registryPlant(spec)
	}
	book, err := cachedModelBook(&books.plants, spec.Family, spec.File, raw, manufacture.ReadPlantBook)
	if err != nil {
		return manufacture.Kind{}, err
	}
	return book.New(manufacture.PlantOptions{Species: spec.Species, Season: spec.Season, Representation: spec.Representation})
}

// bindPlant freezes a checked constructor for a plant card, if it has one.
func (entry *entry) bindPlant(books *modelBooks) error {
	if entry.Plant == nil {
		return nil
	}
	spec := *entry.Plant
	raw, err := books.read("plant", spec.Family, spec.File)
	if err != nil {
		return err
	}
	row, err := plantKind(books, spec, raw)
	if err != nil {
		return err
	}
	return entry.bindSource("plant", raw, row)
}
