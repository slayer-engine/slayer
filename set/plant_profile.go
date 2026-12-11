package set

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	yaml "gopkg.in/yaml.v3"
)

type plantBookSource struct {
	book   *manufacture.PlantBook
	path   string
	digest [sha256.Size]byte
}

// stockPlantBooks shares each checked embedded book across taxa lookups and
// recipes. External books are still read from their declared source.
var stockPlantBooks = func() map[string]func() (plantBookSource, error) {
	books := make(map[string]func() (plantBookSource, error), len(plantFamilies))
	for _, family := range plantFamilies {
		books[family] = sync.OnceValues(func() (plantBookSource, error) {
			path, raw, err := manufacture.EmbeddedPlantBook(family)
			if err != nil {
				return plantBookSource{}, err
			}
			return checkedPlantBook(family, path, raw)
		})
	}
	return books
}()

// checkedPlantBook decodes the source with the selected family reader and retains its identity.
func checkedPlantBook(family, path string, raw []byte) (plantBookSource, error) {
	book, err := manufacture.ReadPlantBook(family, path, raw)
	if err != nil {
		return plantBookSource{}, fmt.Errorf("%s: %w", path, err)
	}
	return plantBookSource{book: book, path: path, digest: sha256.Sum256(raw)}, nil
}

// plantSaid is what a plant recipe says: its plant block's family, file,
// species and representation, and beside it the season and the bloom.
type plantSaid struct {
	family, file, species, representation string
	season, bloom                         string
}

// stage is the stage a recipe says explicitly: its season when that is
// a leaf stage, full leaf when it says only a bloom, and its bloom.
func (said plantSaid) stage() manufacture.TreeStage {
	leaves := manufacture.LeafFull
	if slices.Contains(manufacture.LeafStageNames(), said.season) {
		leaves = said.season
	}
	return manufacture.TreeStage{Leaves: leaves, Bloom: said.bloom}
}

// staging is whether a recipe asks for a stage: a leaf stage as its
// season, or a bloom.
func (said plantSaid) staging() bool {
	return said.bloom != "" ||
		slices.Contains(manufacture.LeafStageNames(), said.season)
}

// plantRecipe reads the named species from an external book exactly once.
// The bytes and checked book stay with the set for staging and cache keys.
// A recipe that names a species and no file or family is a tree drawn by
// stage.
func (reading reader) plantRecipe(name, block *yaml.Node) error {
	var said plantSaid
	if err := reading.keys(block, map[string]step{
		"plant": reading.block(map[string]step{
			"family":         reading.word(&said.family, plantFamilies...),
			"file":           reading.text(&said.file),
			"species":        reading.text(&said.species),
			"representation": reading.word(&said.representation, parameterNamed(plantParameters, "representation").Words...),
		}),
		"season": reading.word(&said.season, parameterNamed(plantParameters, "season").Words...),
		"bloom":  reading.word(&said.bloom, parameterNamed(plantParameters, "bloom").Words...),
	}, nil); err != nil {
		return err
	}
	if err := reading.all(block, "a plant recipe", "plant"); err != nil {
		return err
	}
	if said.file == "" && said.family == "" && said.species != "" {
		return reading.stagedRecipe(name, block, said)
	}
	if said.species == "" {
		return fmt.Errorf("%s: plant recipe %s needs a species, "+
			"and a file only for a book of its own", reading.file, name.Value)
	}
	return reading.bookRecipe(name, block, said)
}

// registeredPlant is the plant of a species the registry builds, at the
// season and representation a recipe says.
func (reading reader) registeredPlant(block *yaml.Node, said plantSaid) (manufacture.Kind, error) {
	var asked registry.Options
	if slices.Contains(manufacture.SeasonNames(), said.season) {
		asked.Season = said.season
	}
	if says(valueNode(block, "plant"), "representation") {
		asked.Representation = said.representation
	}
	row, err := registeredKind(said.family, said.species, asked)
	if err != nil {
		return manufacture.Kind{}, fmt.Errorf("%s: %w", reading.file, err)
	}
	return row, nil
}

// bookRecipe is a plant recipe of a species from a family's book, or
// from the registry when it names no file.
func (reading reader) bookRecipe(name, block *yaml.Node, said plantSaid) error {
	family := said.family
	if family == "" {
		family = "seasonal"
	}
	if !bookKept(family, said.file) {
		return reading.refuseManufactoryBook(valueNode(block, "plant"), family, said.file)
	}
	if said.file == "" {
		return reading.registeredRecipe(name, block, said)
	}
	source, err := reading.plantBook(family, said.file)
	if err != nil {
		return err
	}
	row, dated, err := plantFromBook(source.book, block, said)
	if err != nil {
		return fmt.Errorf("%s: %w", source.path, err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: "plant-profile", profileFamily: family,
		profileSpecies: said.species, profileKind: &row, profileDigest: source.digest,
		profilePath: source.path, byDate: dated}

	return nil
}

// registeredRecipe is a plant recipe the registry builds. Its identity
// is the family's embedded book, as a built-in recipe's was.
func (reading reader) registeredRecipe(name, block *yaml.Node, said plantSaid) error {
	row, err := reading.registeredPlant(block, said)
	if err != nil {
		return err
	}
	path, raw, err := manufacture.EmbeddedPlantBook(said.family)
	if err != nil {
		return err
	}
	row, dated, err := stagedPlant(row, said)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: "plant-profile",
		profileFamily: said.family, profileSpecies: said.species,
		profileKind: &row, profileDigest: sha256.Sum256(raw),
		profileBuiltin: "plant:" + said.family, byDate: dated}
	return nil
}

// plantBook resolves an external species book for the selected family.
func (reading reader) plantBook(family, file string) (plantBookSource, error) {
	path, raw, err := reading.profileFile(file)
	if err != nil {
		return plantBookSource{}, err
	}
	return checkedPlantBook(family, path, raw)
}

// plantFromBook is the species a recipe names from its book, at the
// season or stage it says, or kept to be worked by date.
func plantFromBook(book *manufacture.PlantBook, block *yaml.Node,
	said plantSaid) (manufacture.Kind, *byDateFoliage, error) {
	options := manufacture.PlantOptions{Species: said.species}
	if slices.Contains(manufacture.SeasonNames(), said.season) {
		options.Season = &said.season
	}
	if says(valueNode(block, "plant"), "representation") {
		options.Representation = &said.representation
	}
	row, err := book.New(options)
	if err != nil {
		return manufacture.Kind{}, nil, err
	}
	return stagedPlant(row, said)
}

// stagedPlant is a plant at the stage its recipe says, or kept with its
// recipe's bloom to be worked by date. A bloom said beside by-date is
// checked against the plant now, so a plant without flowers refuses it
// when the set is read.
func stagedPlant(row manufacture.Kind, said plantSaid) (manufacture.Kind,
	*byDateFoliage, error) {
	if said.season == byDate {
		if said.bloom != "" {
			if _, err := manufacture.WithStage(row, said.stage()); err != nil {
				return manufacture.Kind{}, nil, err
			}
		}
		dated, err := byDateOf(row, said.bloom)
		return row, dated, err
	}
	if !said.staging() {
		return row, nil, nil
	}
	staged, err := manufacture.WithStage(row, said.stage())
	return staged, nil, err
}

// stagedRecipe is a plant recipe of a tree drawn by stage: it names the
// tree's binomial and no file, and takes a leaf stage, a bloom, or
// by-date, never summer, autumn or winter. With none it is in full leaf.
func (reading reader) stagedRecipe(name, block *yaml.Node,
	said plantSaid) error {
	if said.representation != "" {
		return reading.refuse(valueNode(block, "plant"), "plant recipe %s "+
			"is a tree drawn by stage, which has no representation",
			name.Value)
	}
	if slices.Contains(manufacture.SeasonNames(), said.season) {
		return reading.refuse(valueNode(block, "season"), "plant recipe %s "+
			"is a tree drawn by stage, and takes a stage, one of %v, or "+
			"by-date, not the season %s", name.Value,
			manufacture.LeafStageNames(), said.season)
	}
	row, err := manufacture.StagedTree(said.species)
	if err != nil {
		return reading.refuse(valueNode(block, "plant"), "plant recipe %s "+
			"names no file, so it is a tree drawn by stage: %v", name.Value,
			err)
	}
	row, dated, err := stagedPlant(row, said)
	if err != nil {
		return reading.refuse(block, "plant recipe %s: %v", name.Value, err)
	}
	reading.set.recipes[name.Value] = Recipe{kind: "plant-profile",
		profileSpecies: said.species, profileKind: &row, byDate: dated}
	return nil
}
