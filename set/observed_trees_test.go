package set

import (
	"strings"
	"testing"

	"github.com/janearc/gophernology"
	"github.com/slayer-engine/manufactory/manufacture"
)

func TestObservedTreeCatalogueMakesSeededGeometry(t *testing.T) {
	owners := SpeciesOwners()
	count := 0
	for _, family := range []string{"seasonal", "conifer"} {
		source, err := stockPlantBooks[family]()
		if err != nil {
			t.Fatal(err)
		}
		taxon := family
		if family == "conifer" {
			taxon = "conifers"
		}
		for _, name := range source.book.Species() {
			plant, err := source.book.New(manufacture.PlantOptions{Species: name})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if owner := owners[name]; owner != plant.Owner() ||
				!strings.HasSuffix(owner, "/plants/"+taxon) {
				t.Fatalf("%s: constructor owner %q, catalogue owner %q",
					name, plant.Owner(), owner)
			}
			made, err := manufacture.MakeWithComplexity(plant, manufacture.Sow(17), "hull")
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if made.PartCount() == 0 {
				t.Fatalf("%s made no geometry", name)
			}
			count++
		}
	}
	if count < 600 {
		t.Fatalf("tree books yielded %d constructors, want at least 600", count)
	}
	t.Logf("made %d embedded seasonal and conifer recipes", count)
}

func TestObservedTreeTaxaRoundTripThroughSet(t *testing.T) {
	for _, name := range []string{"acer-saccharum", "eucalyptus-globulus",
		"fagus-sylvatica", "pinus-sylvestris", "picea-glauca"} {
		t.Run(name, func(t *testing.T) {
			constructor := ConstructorOf(name)
			text, scene, err := constructor.Place("17", nil)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(text, "file:") || !strings.Contains(text, "species: "+name) ||
				len(scene.Things()) != 1 {
				t.Fatalf("expected a placed embedded constructor: %s", text)
			}
			plant := constructed(t, scene, scene.Things()[0].Recipe())
			made, err := manufacture.MakeWithComplexity(plant, manufacture.Sow(17), "quick")
			if err != nil {
				t.Fatal(err)
			}
			if made.PartCount() == 0 {
				t.Fatal("constructor made no geometry")
			}
		})
	}
}

func TestObservedTreeByDateUsesItsBinomial(t *testing.T) {
	const species = "Quercus robur"
	recipe := strings.ReplaceAll(string(datedOak(t, "2026-07-15")), "valley-oak", "quercus-robur")
	_, err := Read("oak.yaml", []byte(recipe))
	if err == nil || !strings.Contains(err.Error(), species) {
		t.Fatalf("an unfitted species should be named in the refusal: %v", err)
	}
	oak := madeUpOak()
	oak.Name = species
	answering(t, gophernology.WithSpecies(oak))
	if got := workedLeaves(t, []byte(recipe), "oak"); got != manufacture.LeafFull {
		t.Fatalf("%s on the test fit: got %q, want full leaf", species, got)
	}
}
