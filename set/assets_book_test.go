package set

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/registry"
)

// assetsAt gives the assets setting the folder for the length of a test.
func assetsAt(t *testing.T, root string) {
	t.Helper()
	before := assetsRoot
	t.Cleanup(func() { assetsRoot = before })
	assetsRoot = func() (string, error) { return root, nil }
}

// ownPterosaur is a recipe of the pterosaur from a book in the assets
// repository, named through the assets setting.
const ownPterosaur = "{animal: {family: reptile, file: 'assets:models/hatz.yaml', " +
	"species: hatzegopteryx, study: detailed}}"

func TestAParticularCreatureIsReadThroughTheAssetsSetting(t *testing.T) {
	root := t.TempDir()
	_, book, err := registry.Book("reptile")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "models"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "models", "hatz.yaml"), book, 0o600); err != nil {
		t.Fatal(err)
	}
	assetsAt(t, root)
	elsewhere := filepath.Join(t.TempDir(), "far", "away", "scene.yaml")
	made, err := Read(elsewhere, portableGadgetScene(ownPterosaur))
	if err != nil {
		t.Fatalf("a scene far from the assets could not read its creature: %v", err)
	}
	if recipe, found := made.Recipe("display"); !found || recipe.Kind() != "animal-profile" {
		t.Fatalf("the creature's recipe = %+v", recipe)
	}
}

func TestTheAssetsSchemeRefusesWhatItCannotResolve(t *testing.T) {
	assetsAt(t, "")
	_, err := Read(filepath.Join(t.TempDir(), "scene.yaml"), portableGadgetScene(ownPterosaur))
	if err == nil || !strings.Contains(err.Error(), "assets setting") {
		t.Errorf("with no assets setting, got %v", err)
	}
	assetsAt(t, t.TempDir())
	climbing := strings.Replace(ownPterosaur, "assets:models/hatz.yaml", "assets:../hatz.yaml", 1)
	_, err = Read(filepath.Join(t.TempDir(), "scene.yaml"), portableGadgetScene(climbing))
	if err == nil || !strings.Contains(err.Error(), "climbs out") {
		t.Errorf("a file climbing out of the assets, got %v", err)
	}
	missing := strings.Replace(ownPterosaur, "hatz.yaml", "absent.yaml", 1)
	_, err = Read(filepath.Join(t.TempDir(), "scene.yaml"), portableGadgetScene(missing))
	if err == nil {
		t.Error("a creature not in the assets was read")
	}
}

func TestTheOtherFamiliesAreNamedByTheirSpecies(t *testing.T) {
	for _, recipe := range []string{
		"{animal: {family: whale, species: orca, pose: swim}}",
		"{animal: {family: squid, species: humboldt-squid, phase: 0.5}}",
		"{animal: {family: theropod, species: allosaurus, seconds: 1.5}}",
		"{animal: {family: snake, species: python-sebae}}",
		"{animal: {family: sauropod, species: diplodocus-carnegii}}",
		"{plant: {family: fern, species: fern}}",
		"{alga: {family: kelp, species: macrocystis-pyrifera, condition: moderate}}",
	} {
		if _, err := Read(filepath.Join(t.TempDir(), "scene.yaml"), portableGadgetScene(recipe)); err != nil {
			t.Errorf("%s: %v", recipe, err)
		}
	}
	for _, recipe := range []string{
		"{animal: {family: whale, file: '@builtin', species: orca}}",
		"{animal: {family: snake, file: ../manufactory/manufacture/snakes.yaml, species: python-sebae}}",
		"{alga: {family: kelp, file: '@builtin', species: macrocystis-pyrifera}}",
		"{plant: {family: fern, file: '@builtin', species: fern}}",
	} {
		_, err := Read(filepath.Join(t.TempDir(), "scene.yaml"), portableGadgetScene(recipe))
		if err == nil || !strings.Contains(err.Error(), "names manufactory's book") {
			t.Errorf("%s: want a refusal naming manufactory's book, got %v", recipe, err)
		}
	}
}
