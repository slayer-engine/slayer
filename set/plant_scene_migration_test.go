package set_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/set"
)

// The counts are placements in the original scenes, not the number of
// individual trees in each stand. Every placement now resolves a checked book.
func TestMigratedPlantScenesReadTheirProfiles(t *testing.T) {
	for name, want := range map[string]int{
		"../sets/futian-shore.yaml": 49, "testdata/honopu.yaml": 6,
		"testdata/mangrove-shore.yaml": 13,
		"testdata/mangrove-study.yaml": 12,
		"../sets/melancholia.yaml":     11, "../sets/moonlake.yaml": 23,
	} {
		t.Run(name, func(t *testing.T) {
			path := name
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			read, err := set.Read(path, raw)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			check := func(kind, recipeName string) {
				recipe, found := read.Recipe(recipeName)
				if found && recipe.IsPlant() {
					count++
					if kind != "plant-profile" || recipe.PlantSpecies() == "" {
						t.Fatalf("invalid plant recipe %q", recipeName)
					}
				}
			}
			for _, one := range read.Things() {
				check(one.Kind(), one.Recipe())
			}
			for _, one := range read.Stands() {
				check(one.Kind(), one.Recipe())
			}
			if count != want {
				t.Fatalf("%d plant placements, want %d", count, want)
			}
		})
	}
}

func TestMigratedMangroveStandKeepsItsPlacement(t *testing.T) {
	path := filepath.Join("testdata", "mangrove-shore.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range read.Stands() {
		if one.Name() != "kandelia a" {
			continue
		}
		recipe, found := read.Recipe(one.Recipe())
		count, seed := one.Count()
		above, below := one.Band()
		of, from, to, near, far, within := one.Within()
		if !found || recipe.PlantSpecies() != "kandelia-obovata" || count != 40 || seed != 101 || one.Complexity() != "clumps" || above != 0.1 || below != 1 || !within || of != "the marina" || from != 270 || to != 90 || near != 0 || far != 600 {
			t.Fatalf("mangrove placement changed: %+v", one)
		}
		return
	}
	t.Fatal("kandelia a is missing")
}
