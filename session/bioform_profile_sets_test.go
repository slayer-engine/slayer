package session

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

func readBioformProfileSet(t *testing.T, name string) set.Set {
	t.Helper()
	path := filepath.Join("testdata", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	return read
}

func TestMigratedBioformSchoolAndBirdStageTheirSpecifiedGeometry(t *testing.T) {
	for _, tc := range []struct {
		file, placement, family, species string
		options                          registry.Options
		position                         maths.Vec
		seed                             uint64
	}{
		{"fish-sea.yaml", "sardines", "fish", "pacific-sardine",
			registry.Options{Pose: "swim", Count: 500}, maths.V(.5, -2.6, -2.5), 14},
		{"bird-grey-heron-standing.yaml", "bird", "bird", "grey-heron",
			registry.Options{Pose: "standing"}, maths.V(0, 0, 0), 7},
	} {
		t.Run(tc.placement, func(t *testing.T) {
			read := readBioformProfileSet(t, tc.file)
			var found bool
			for _, each := range read.Things() {
				if each.Name() != tc.placement {
					continue
				}
				found = true
				if each.Seed() != tc.seed {
					t.Fatalf("seed %d, want %d", each.Seed(), tc.seed)
				}
				recipe, ok := read.Recipe(each.Recipe())
				if !ok || recipe.AnimalSpecies() != tc.species {
					t.Fatalf("wrong species for %s", tc.placement)
				}
				actual, err := recipe.Construction()
				if err != nil {
					t.Fatal(err)
				}
				registered, err := registry.Default(nil)
				if err != nil {
					t.Fatal(err)
				}
				entry, err := registered.Find(tc.family, tc.species)
				if err != nil {
					t.Fatal(err)
				}
				expected, err := entry.New(tc.options)
				if err != nil {
					t.Fatal(err)
				}
				got, err := manufacture.MakeWithComplexity(*actual, manufacture.Sow(tc.seed), "quick")
				if err != nil {
					t.Fatal(err)
				}
				want, err := manufacture.MakeWithComplexity(expected, manufacture.Sow(tc.seed), "quick")
				if err != nil {
					t.Fatal(err)
				}
				gotParts, err := got.Things(maths.Local())
				if err != nil {
					t.Fatal(err)
				}
				wantParts, err := want.Things(maths.Local())
				if err != nil {
					t.Fatal(err)
				}
				if got.Bounds() != want.Bounds() || !reflect.DeepEqual(gotParts, wantParts) {
					t.Fatal("recipe changed constructed geometry or material")
				}
			}
			if !found {
				t.Fatal("placement missing")
			}
			stage := testStaging()
			stage.given = mustParse(t)
			stage.groundlessAir, stage.recipes = true, read
			if err := stage.stand(read); err != nil {
				t.Fatal(err)
			}
			if stage.places[tc.placement] != tc.position || len(stage.world.Things) == 0 {
				t.Fatalf("failed to stage %s at %v", tc.placement, tc.position)
			}
		})
	}
}
