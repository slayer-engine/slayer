package set

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/registry"
)

func portableGadgetScene(recipe string) []byte {
	return []byte(fmt.Sprintf(`$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: portable gadget display
  setting: space
  light: none
  film: {width: 8, height: 8, rays: 1}
  cameras:
    gallery: {location: {at: [0, -20, 2]}, orientation: {look_at: [0, 0, 2]}}
  recipes:
    display: %s
  set:
    things:
      specimen: {recipe: display, seed: 1, complexity: quick, east: 0, north: 0}
  world: {unit: 1}
`, recipe))
}

func TestGadgetRecipeReadsRegisteredAssemblyAndLibrary(t *testing.T) {
	scene, imported, err := ReadImported(filepath.Join(t.TempDir(), "display.yaml"),
		portableGadgetScene("{gadget-assembly: {name: ge-lm2500, component: cutaway}}"))
	if err != nil || !imported {
		t.Fatalf("registered assembly was not read: imported=%t, err=%v", imported, err)
	}
	sources, err := scene.ProfileSources()
	if err != nil || len(sources) != 0 {
		t.Fatalf("registered assembly reported disk sidecars: %v, %v", sources, err)
	}
	found, err := registered()
	if err != nil {
		t.Fatal(err)
	}
	entry, err := found.FindAssembly("ge-lm2500")
	if err != nil {
		t.Fatal(err)
	}
	made, err := entry.Source(registry.Options{Component: "cutaway"})
	if err != nil || len(made.Libraries) == 0 {
		t.Fatalf("the registry gave no libraries of the assembly: %v", err)
	}
	builtin := scene.BuiltinProfileSources()
	if builtin[made.Label] != sha256.Sum256(made.Raw) {
		t.Errorf("missing or incorrect digest for %s", made.Label)
	}
	for _, library := range made.Libraries {
		if builtin[library.Label] != sha256.Sum256(library.Raw) {
			t.Errorf("missing or incorrect digest for %s", library.Label)
		}
	}
}

func TestGadgetRecipeRefusesUnknownNamesAndManufactorysFiles(t *testing.T) {
	for _, refusal := range [][2]string{
		{"{gadget-assembly: {name: no-such-assembly}}", "no assembly named"},
		{"{gadget-assembly: {name: v12}}", "not an assembly"},
		{"{gadget-assembly: {name: ge-lm2500, file: mine.yaml}}", "a name and a file"},
		{"{gadget-assembly: {component: cutaway}}", "needs a name"},
		{"{gadget-assembly: {file: '@builtin/propulsion/ge-lm2500.yaml'}}", "names manufactory's file"},
		{"{gadget-assembly: {file: ../manufactory/manufacture/propulsion/ge-lm2500.yaml}}", "names manufactory's file"},
		{"{engine: {name: ge-lm2500}}", "not an engine"},
		{"{engine: {file: '@builtin/wide-v12.yaml'}}", "names manufactory's file"},
	} {
		recipe, want := refusal[0], refusal[1]
		_, err := Read(filepath.Join(t.TempDir(), "display.yaml"), []byte(legacyGadgetScene(recipe)))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want an error saying %q, got %v", recipe, want, err)
		}
		_, err = Read(filepath.Join(t.TempDir(), "display.yaml"), portableGadgetScene(recipe))
		if err == nil {
			t.Errorf("%s: the schema took it", recipe)
		}
	}
}

// legacyGadgetScene is a set that names no schema, so that only the
// reader's own words refuse a recipe.
func legacyGadgetScene(recipe string) string {
	return fmt.Sprintf(`scene:
  name: legacy gadget display
  film: {width: 8, height: 8, rays: 1}
  cameras:
    gallery: {location: {at: [0, -20, 2]}, orientation: {look_at: [0, 0, 2]}}
  recipes:
    display: %s
  set:
    things:
      specimen: {recipe: display, seed: 1, complexity: quick, position: {east: {value: 0, unit: m}, north: {value: 0, unit: m}, up: {value: 0, unit: m}}}
`, recipe)
}

func TestEngineRecipeReadsRegisteredWideV12(t *testing.T) {
	scene, imported, err := ReadImported(filepath.Join(t.TempDir(), "display.yaml"),
		portableGadgetScene("{engine: {name: v12, component: assembled-engine}}"))
	if err != nil || !imported {
		t.Fatalf("registered Wide V12 was not read: imported=%t, err=%v", imported, err)
	}
	if scene.BuiltinProfileSources()["wide-v12.yaml"] != sha256.Sum256(wideV12Profile(t)) {
		t.Fatal("missing or incorrect Wide V12 digest")
	}
}

func TestMigratedGadgetStudySetsReadFromCompanion(t *testing.T) {
	for _, relative := range []string{"vehicles/power-gallery.yaml", "gadgets/propulsion/napier-deltic.yaml",
		"gadgets/propulsion/ge-lm2500.yaml", "gadgets/planetary-gearbox.yaml", "gadgets/wide-v12.yaml"} {
		t.Run(relative, func(t *testing.T) {
			file := movedSet(t, relative)
			raw, err := os.ReadFile(file)
			if os.IsNotExist(err) {
				t.Skipf("companion checkout lacks %s", file)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Read(file, raw); err != nil {
				t.Fatal(err)
			}
		})
	}
}
