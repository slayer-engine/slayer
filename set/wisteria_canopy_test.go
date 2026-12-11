package set_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/set"
)

// wisteriaSet is a set with a wisteria recipe, whose recipe block is given.
func wisteriaSet(recipe string) string {
	return strings.Replace(towerSet(recipe), "kind: tower",
		"kind: japanese-wisteria", 1)
}

// arborCanopy is a canopy over a 30 m walk, hung from it.
const arborCanopy = `      canopy:
        length: {value: 30, unit: m}
        width: {value: 3.2, unit: m}
        height: {value: 2.94, unit: m}
        trunks: 13
        hung: true
`

func TestAWisteriaRecipeReadsItsCanopyAndConstructs(t *testing.T) {
	made, err := set.Read("wisteria.yaml", []byte(wisteriaSet(arborCanopy)))
	if err != nil {
		t.Fatal(err)
	}
	recipe, found := made.Recipe("landmark")
	if !found || recipe.Kind() != "japanese-wisteria" {
		t.Fatalf("recipe %+v", recipe)
	}
	if _, err := recipe.Construction(); err != nil {
		t.Error(err)
	}
}

func TestAWisteriaCanopyThatCannotGrowIsRefused(t *testing.T) {
	for name, said := range map[string][2]string{
		"no height":      {"        height: {value: 2.94, unit: m}\n", ""},
		"too long":       {"value: 30,", "value: 300,"},
		"too narrow":     {"value: 3.2,", "value: 0.1,"},
		"one trunk":      {"trunks: 13", "trunks: 1"},
		"half a trunk":   {"trunks: 13", "trunks: 2.5"},
		"too many":       {"trunks: 13", "trunks: 65"},
		"hung as a word": {"hung: true", "hung: yes please"},
		"a bare length":  {"length: {value: 30, unit: m}", "length: 30"},
		"in feet":        {"unit: m}\n        width", "unit: ft}\n        width"},
		"a stranger key": {"hung: true", "hung: true\n        posts: 4"},
	} {
		recipe := strings.Replace(arborCanopy, said[0], said[1], 1)
		if recipe == arborCanopy {
			t.Fatalf("%s: the edit %q found nothing", name, said[0])
		}
		source := wisteriaSet(recipe)
		if _, err := set.Read("wisteria.yaml", []byte(source)); err == nil {
			t.Errorf("%s: the recipe was accepted", name)
		}
	}
}

func TestOnlyAWisteriaHasACanopy(t *testing.T) {
	source := streetSet(arborCanopy)
	if _, err := set.Read("street.yaml", []byte(source)); err == nil {
		t.Error("a street was given a canopy")
	}
}
