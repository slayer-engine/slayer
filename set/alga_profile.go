package set

import (
	"crypto/sha256"
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	yaml "gopkg.in/yaml.v3"
)

// algaRecipe freezes the checked species book with the recipe.
func (reading reader) algaRecipe(name, block *yaml.Node) error {
	var family, file, species, condition string
	var forest bool
	if err := reading.keys(block, map[string]step{
		"alga": reading.block(map[string]step{
			"family":    reading.word(&family, "kelp"),
			"file":      reading.text(&file),
			"species":   reading.text(&species),
			"condition": reading.text(&condition),
			"forest":    reading.boolean(&forest),
		}),
	}, nil); err != nil {
		return err
	}
	if err := reading.all(block, "an alga recipe", "alga"); err != nil {
		return err
	}
	if family == "" || species == "" {
		return fmt.Errorf("%s: alga recipe %s needs family and species, "+
			"and a file only for a book of its own", reading.file, name.Value)
	}
	if !bookKept(family, file) {
		return reading.refuseManufactoryBook(valueNode(block, "alga"), family, file)
	}
	if file == "" {
		return reading.registeredAlga(name, block, family, species, condition, forest)
	}
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return err
	}
	book, err := manufacture.ReadKelpProfiles(path, raw)
	if err != nil {
		return err
	}
	row, err := book.NewKelp(manufacture.KelpOptions{Species: species, Condition: condition, Forest: forest})
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: "alga-profile", profileFamily: family,
		profileSpecies: species, profileKind: &row, profileDigest: sha256.Sum256(raw), profilePath: path}
	return nil
}

// registeredAlga is an alga recipe the registry builds, at the water and
// the stand it says. Its identity is the family's embedded book, as a
// built-in recipe's was.
func (reading reader) registeredAlga(name, block *yaml.Node, family, species,
	condition string, forest bool) error {
	row, err := registeredKind(family, species,
		registry.Options{Condition: condition, Forest: forest})
	if err != nil {
		return reading.refuse(block, "%v", err)
	}
	_, raw, err := manufacture.EmbeddedAlgaBook(family)
	if err != nil {
		return err
	}
	reading.set.recipes[name.Value] = Recipe{kind: "alga-profile", profileFamily: family,
		profileSpecies: species, profileKind: &row, profileDigest: sha256.Sum256(raw),
		profileBuiltin: "alga:" + family}
	return nil
}
