package set

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

// TestSpeciesOwnersNamesTheFamilyPackage: a species the embedded books
// make is owned by its family's package, and a name no book has is not
// there.
func TestSpeciesOwnersNamesTheFamilyPackage(t *testing.T) {
	owners := SpeciesOwners()
	for species, suffix := range map[string]string{
		"orca":            "/mammals/whales",
		"harbor-seal":     "/mammals/pinnipeds",
		"humboldt-squid":  "/molluscs/squid",
		"allosaurus":      "/dinosaurs/theropods",
		"pacific-sardine": "/vertebrates/fishes",
	} {
		if got := owners[species]; !strings.HasSuffix(got, suffix) {
			t.Errorf("%s: owner %q, want a path ending %q", species, got,
				suffix)
		}
	}
	if owner, there := owners["no-such-species"]; there {
		t.Errorf("a species no book has is owned by %q", owner)
	}
}

// oracleSpeciesOwners is the construction SpeciesOwners had before it
// stopped building walruses: every species of every book is built, and the
// built kind says its owner. It is kept here to hold the table to it.
func oracleSpeciesOwners(t *testing.T) map[string]string {
	t.Helper()
	owners := map[string]string{}
	for _, family := range animalFamilies {
		name, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			continue
		}
		book, err := manufacture.ReadAnimalBook(family, name, raw)
		if err != nil {
			continue
		}
		for _, species := range book.Species() {
			row, err := book.New(manufacture.AnimalOptions{Species: species})
			if err == nil {
				addOwner(owners, species, row.Owner())
			}
		}
	}
	for _, family := range plantFamilies {
		source, err := stockPlantBooks[family]()
		if err != nil {
			continue
		}
		for _, species := range source.book.Species() {
			row, err := source.book.New(manufacture.PlantOptions{Species: species})
			if err == nil {
				addOwner(owners, species, row.Owner())
			}
		}
	}
	return owners
}

// TestSpeciesOwnersMatchesBuildingEverySpecies: the table is the same, for
// every species and every owner, as the one made by building each species.
func TestSpeciesOwnersMatchesBuildingEverySpecies(t *testing.T) {
	want, got := oracleSpeciesOwners(t), SpeciesOwners()
	if len(want) == 0 {
		t.Fatal("the oracle found no species")
	}
	for species, owner := range want {
		if got[species] != owner {
			t.Errorf("%s: owner %q, built owner %q", species, got[species],
				owner)
		}
	}
	for species := range got {
		if _, there := want[species]; !there {
			t.Errorf("%s: in the table but not made by its book", species)
		}
	}
}

// TestOwnerOfAnimalBookSaysNoToWhatItDoesNotHave: the shortcut for a walrus
// answers only for a species of the pinniped book, and says no to a name
// it has not, and to a species of another family.
func TestOwnerOfAnimalBookSaysNoToWhatItDoesNotHave(t *testing.T) {
	name, raw, err := manufacture.EmbeddedAnimalBook("pinniped")
	if err != nil {
		t.Fatal(err)
	}
	book, err := manufacture.ReadAnimalBook("pinniped", name, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, species := range []string{"no-such-species", "orca", ""} {
		if owner, made := book.Owner(species); made {
			t.Errorf("%q: pinniped book owns it by %q", species, owner)
		}
	}
	if owner, made := book.Owner("walrus"); !made ||
		!strings.HasSuffix(owner, "/mammals/pinnipeds") {
		t.Errorf("walrus: owner %q, made %v", owner, made)
	}
}

func TestSpeciesOwnersReturnsIndependentMaps(t *testing.T) {
	first, second := SpeciesOwners(), SpeciesOwners()
	orca := second["orca"]
	first["orca"] = "changed"
	if got := second["orca"]; got != orca {
		t.Fatalf("changing one map changed another: %q, want %q", got, orca)
	}
	delete(second, "orca")
	if got := SpeciesOwners()["orca"]; got != orca || got == "" {
		t.Fatalf("changing a result changed the index: %q, want %q", got, orca)
	}
}
