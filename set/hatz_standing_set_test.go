package set_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

const (
	// standingKey and gapeKey are the lines of the profile book that
	// stand the pterosaur and open its jaw.
	standingKey = "    standing: true\n"
	gapeKey     = "    gape: 0.6\n"
	// groundName is the material of the ground under a standing
	// pterosaur.
	groundName = "pterosaur-ground"
)

// stagedPterosaur reads the standing set with its profile book changed by
// the edit, makes the animal its recipe names, and returns its things.
func stagedPterosaur(t *testing.T, edit func(string) string) []thing.Thing {
	t.Helper()
	dir := t.TempDir()
	var source string
	for _, name := range []string{"hatz-standing.yaml", "hatz-standing-profiles.yaml"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if strings.HasSuffix(name, "-profiles.yaml") {
			text = edit(text)
		} else {
			source = text
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read, err := set.Read(filepath.Join(dir, "hatz-standing.yaml"), []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	recipe, ok := read.Recipe("pterosaur")
	if !ok || !recipe.IsAnimal() {
		t.Fatal("the set lost its pterosaur recipe")
	}
	row, err := recipe.Construction()
	if err != nil {
		t.Fatal(err)
	}
	made, err := manufacture.Make(*row, manufacture.Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return parts
}

// spanOfAnimal is the width across the wings of every part but the ground.
func spanOfAnimal(parts []thing.Thing) float64 {
	low, high := 0.0, 0.0
	for _, part := range parts {
		if part.Material != nil && part.Material.Name == groundName {
			continue
		}
		box := part.Shape.Bounds()
		low, high = min(low, box.Min.Z), max(high, box.Max.Z)
	}
	return high - low
}

// groundParts is how many parts are the ground.
func groundParts(parts []thing.Thing) int {
	count := 0
	for _, part := range parts {
		if part.Material != nil && part.Material.Name == groundName {
			count++
		}
	}
	return count
}

// TestStandingSetStagesAStandingPterosaurWithItsJawOpen checks the set
// reaches the maker: the animal has ground under it and its wings folded,
// and the jaw's parts sit apart from where a shut jaw puts them.
func TestStandingSetStagesAStandingPterosaurWithItsJawOpen(t *testing.T) {
	keep := func(text string) string { return text }
	open := stagedPterosaur(t, keep)
	shut := stagedPterosaur(t, func(text string) string {
		return strings.Replace(text, gapeKey, "", 1)
	})
	if groundParts(open) != 1 {
		t.Fatalf("%d ground parts under the standing animal", groundParts(open))
	}
	if len(open) != len(shut) {
		t.Fatalf("%d parts open, %d shut", len(open), len(shut))
	}
	moved := 0
	for index := range open {
		if open[index].Shape.Bounds() != shut[index].Shape.Bounds() {
			moved++
		}
	}
	if moved == 0 || moved >= len(open)/2 {
		t.Fatalf("the gape moved %d of %d parts", moved, len(open))
	}
}

// TestStandingSetWithoutStandingFliesAndTheWingsSpread is the anti-test:
// the same set without its standing key has no ground and has the wings
// of the flying pose, wider than the standing animal's.
func TestStandingSetWithoutStandingFliesAndTheWingsSpread(t *testing.T) {
	standing := stagedPterosaur(t, func(text string) string { return text })
	flying := stagedPterosaur(t, func(text string) string {
		return strings.Replace(text, standingKey, "", 1)
	})
	if groundParts(flying) != 0 {
		t.Fatalf("%d ground parts under the flying animal", groundParts(flying))
	}
	if spanOfAnimal(flying) <= spanOfAnimal(standing) {
		t.Fatalf("flying span %v is not over standing span %v",
			spanOfAnimal(flying), spanOfAnimal(standing))
	}
}
