package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
)

// registered is manufactory's registry, made once with no phenology: a
// plan asks it for a plant by name and never for its season.
var registered = sync.OnceValues(func() (*registry.Registry, error) {
	return registry.Default(nil)
})

// bindRegisteredPlant builds the plant a plan names with no file of its
// own, by asking the registry for the family's species. Its identity is
// the name and options with the family's embedded book, so the identity
// changes when the model does. No book is kept for replay: the name is
// enough to ask again.
func (plan *plan) bindRegisteredPlant(plant *objectPlant, object string) (manufacture.Kind, error) {
	if plant.File != "" {
		return manufacture.Kind{}, fmt.Errorf("island: object %q plant names "+
			"manufactory's book %q: name the species and no file", object, plant.File)
	}
	found, err := registered()
	if err != nil {
		return manufacture.Kind{}, err
	}
	entry, err := found.Find(plant.Family, plant.Species)
	if err != nil {
		return manufacture.Kind{}, fmt.Errorf("island: object %q plant: %w", object, err)
	}
	var asked registry.Options
	if plant.Season != nil {
		asked.Season = *plant.Season
	}
	if plant.Representation != nil {
		asked.Representation = *plant.Representation
	}
	row, err := entry.New(asked)
	if err != nil {
		return manufacture.Kind{}, fmt.Errorf("island: object %q plant: %w", object, err)
	}
	return row, plant.bindRegistered()
}

// bindRegistered gives a registered plant its binding: an identity from
// its name, options and the family's embedded book.
func (plant *objectPlant) bindRegistered() error {
	_, book, err := manufacture.EmbeddedPlantBook(plant.Family)
	if err != nil {
		return err
	}
	bookSum := sha256.Sum256(book)
	source := hex.EncodeToString(bookSum[:])
	identityBytes, err := json.Marshal(struct {
		Source, Family, Species string
		Season, Representation  *string
	}{source, plant.Family, plant.Species, plant.Season, plant.Representation})
	if err != nil {
		return err
	}
	identitySum := sha256.Sum256(identityBytes)
	plant.binding = &plantBinding{identity: hex.EncodeToString(identitySum[:]), source: source}
	return nil
}
