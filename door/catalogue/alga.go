package catalogue

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
)

// algaSpec identifies a species, its water and whether it grows in a forest.
// With no file the registry builds it.
type algaSpec struct {
	Family    string `json:"family" yaml:"family"`
	File      string `json:"file,omitempty" yaml:"file"`
	Species   string `json:"species" yaml:"species"`
	Condition string `json:"condition,omitempty" yaml:"condition"`
	Forest    bool   `json:"forest,omitempty" yaml:"forest"`
}

// bindAlga freezes a checked constructor for an alga card, if it has one.
func (entry *entry) bindAlga(books *modelBooks) error {
	if entry.Alga == nil {
		return nil
	}
	spec := *entry.Alga
	if spec.Family != "kelp" {
		return fmt.Errorf("unknown alga family %q", spec.Family)
	}
	raw, err := books.read("alga", spec.Family, spec.File)
	if err != nil {
		return err
	}
	if spec.File == "" {
		row, err := registeredKind(spec.Family, spec.Species,
			registry.Options{Condition: spec.Condition, Forest: spec.Forest})
		if err != nil {
			return err
		}
		return entry.bindSource("alga", raw, row)
	}
	book, err := cachedModelBook(&books.algae, spec.Family, spec.File, raw,
		func(_ string, file string, raw []byte) (*manufacture.KelpProfiles, error) {
			return manufacture.ReadKelpProfiles(file, raw)
		})
	if err != nil {
		return err
	}
	row, err := book.NewKelp(manufacture.KelpOptions{
		Species: spec.Species, Condition: spec.Condition, Forest: spec.Forest,
	})
	if err != nil {
		return err
	}
	return entry.bindSource("alga", raw, row)
}
