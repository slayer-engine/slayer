package set_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
	"github.com/slayer-engine/slayer/set"
)

func TestImprovSummitScenesReadConiferProfiles(t *testing.T) {
	for _, fixture := range []struct {
		name     string
		external bool
		golden   bool
	}{
		{"cloudsea/cloudsea.yaml", false, true},
		{"searching/studies/summit-interior.yaml", true, false},
		{"searching/studies/summit-reference.yaml", true, false},
	} {
		t.Run(filepath.Base(filepath.Dir(fixture.name))+"/"+filepath.Base(fixture.name), func(t *testing.T) {
			name := fixture.name
			if fixture.golden {
				name = configtest.AssetsPath(t, "goldens", name)
			}
			if fixture.external {
				name = movedSet(t, name)
			}
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			scene, has, err := set.ReadImported(name, raw)
			if err != nil || !has {
				t.Fatalf("profile snapshot: %v", err)
			}
			for id, species := range map[string]string{"redwoods": "coast-redwood", "sequoias": "giant-sequoia"} {
				recipe, ok := scene.Recipe(id)
				if !ok || !recipe.IsPlant() || recipe.PlantFamily() != "conifer" || recipe.PlantSpecies() != species {
					t.Fatalf("%s did not retain the %s profile", id, species)
				}
				if _, err := recipe.Construction(); err != nil {
					t.Fatalf("%s: %v", id, err)
				}
			}
			sources, err := scene.ProfileSources()
			if _, ok := scene.BuiltinProfileSources()["plant:conifer"]; !ok {
				t.Fatal("the scene did not pin the built-in conifer book")
			}
			if fixture.external {
				requireScenePins(t, filepath.Join(filepath.Dir(name), "..", "sources.yaml"),
					"usgs-kilauea-2019-dem", "svs-moon-kit-color")
			}
			if err != nil || len(sources) != 0 {
				t.Fatalf("shared conifer book: %v, %v", sources, err)
			}
		})
	}
}
