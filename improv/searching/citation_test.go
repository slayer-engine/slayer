package searching

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/sources"
	"gopkg.in/yaml.v3"
)

// citedKey is the key the tests' sources.yaml lists their one source by.
const citedKey = "test-relief"

// citedBytes are the bytes the test shelf holds for the cited source.
const citedBytes = "relief"

// shelvedSet makes a set folder with a sources.yaml listing citedKey, and
// a shelf holding its file, and points the shelf setting at the shelf. It
// returns the set folder and the shelf.
func shelvedSet(t *testing.T) (folder, shelf string) {
	t.Helper()
	folder, shelf = t.TempDir(), t.TempDir()
	t.Setenv(sources.Placed, shelf)
	t.Setenv("SLAYER_CACHE", t.TempDir())
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(citedBytes)))
	list := "sources:\n  - key: " + citedKey + "\n" +
		"    title: a relief for the tests\n" +
		"    from: https://example.org/relief.tif\n" +
		"    licence: made for the tests\n" +
		"    sha256: " + sum + "\n"
	if err := os.WriteFile(filepath.Join(folder, "sources.yaml"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shelf, citedKey+".tif"), []byte(citedBytes), 0o644); err != nil {
		t.Fatal(err)
	}
	return folder, shelf
}

// TestCitedTerrainIsFoundOnTheShelf checks that a key in the set's
// sources.yaml is resolved to its file on the shelf.
func TestCitedTerrainIsFoundOnTheShelf(t *testing.T) {
	folder, shelf := shelvedSet(t)
	got, err := (&sourceCitation{From: citedKey}).path(folder)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(shelf, citedKey+".tif"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestUnknownKeyIsRefused is the anti-test of the one above: a key the
// sources.yaml does not list is refused, saying so.
func TestUnknownKeyIsRefused(t *testing.T) {
	folder, _ := shelvedSet(t)
	got, err := (&sourceCitation{From: "not-listed"}).path(folder)
	if err == nil || got != "" || !strings.Contains(err.Error(), "not-listed is not in") {
		t.Fatalf("got %q, %v; want a refusal naming the key", got, err)
	}
}

// TestMissingShelfIsRefusedNamingTheSetting checks that with no shelf
// the refusal names the setting the sets name, for the terrain and for a
// stage that builds it.
func TestMissingShelfIsRefusedNamingTheSetting(t *testing.T) {
	folder, _ := shelvedSet(t)
	t.Setenv(sources.Placed, "")
	_, err := (&sourceCitation{From: citedKey}).path(folder)
	if err == nil || !strings.Contains(err.Error(), sources.Placed) {
		t.Fatalf("path: %v", err)
	}
	plan := &stagePlan{Terrain: &sourceCitation{From: citedKey}, near: folder}
	err = (&heardStage{}).makeGround(plan)
	if err == nil || !strings.Contains(err.Error(), sources.Placed) {
		t.Fatalf("stage: %v", err)
	}
}

// TestAbsentShelfFileIsRefused checks that a source listed but not on the
// shelf is refused, and nothing is fetched.
func TestAbsentShelfFileIsRefused(t *testing.T) {
	folder, shelf := shelvedSet(t)
	if err := os.Remove(filepath.Join(shelf, citedKey+".tif")); err != nil {
		t.Fatal(err)
	}
	_, err := (&sourceCitation{From: citedKey}).path(folder)
	if err == nil || !strings.Contains(err.Error(), "not on the shelf") {
		t.Fatalf("got %v; want a refusal that the file is not on the shelf", err)
	}
}

// TestTerrainReadsAsACitation checks that a stage's terrain is read as
// from and file.
func TestTerrainReadsAsACitation(t *testing.T) {
	var plan stagePlan
	text := "terrain: {from: " + citedKey + ", file: unpacked/relief.tif}"
	if err := yaml.Unmarshal([]byte(text), &plan); err != nil {
		t.Fatal(err)
	}
	if plan.Terrain == nil || plan.Terrain.From != citedKey ||
		plan.Terrain.File != "unpacked/relief.tif" {
		t.Fatalf("got %+v", plan.Terrain)
	}
}

// TestTerrainPathIsRefused is the anti-test of the one above: a terrain
// given as a path, absolute or relative, is refused, and the refusal says
// to cite a source.
func TestTerrainPathIsRefused(t *testing.T) {
	for _, path := range []string{"/data/relief.tif", "terrain/relief.tif"} {
		var plan stagePlan
		err := yaml.Unmarshal([]byte("terrain: "+path), &plan)
		if err == nil || !strings.Contains(err.Error(), "no longer accepted") ||
			!strings.Contains(err.Error(), "from:") {
			t.Fatalf("%s: got %v; want a refusal saying to cite a source", path, err)
		}
	}
}

// TestBadCitationsAreRefused checks a citation with no key, with a key
// it does not know, with a file that leaves the source, with a citation
// that is not a mapping, and with a from that is not a string.
func TestBadCitationsAreRefused(t *testing.T) {
	for _, text := range []string{
		"terrain: [a, b]",
		"terrain: {from: [x]}",
		"terrain: {file: relief.tif}",
		"terrain: {from: a, path: relief.tif}",
		"terrain: {from: a, file: /data/relief.tif}",
		"terrain: {from: a, file: ../relief.tif}",
	} {
		var plan stagePlan
		if err := yaml.Unmarshal([]byte(text), &plan); err == nil {
			t.Fatalf("%q was let through", text)
		}
	}
}

// TestPlanTellsItsStagesWhereItWas checks that a read plan gives each
// stage the folder of its screenplay, where sources.yaml is looked for.
func TestPlanTellsItsStagesWhereItWas(t *testing.T) {
	plan := Plan{Shots: []ShotPlan{{Stage: &stagePlan{}}, {}}}
	plan.placeStages("/the/set")
	if plan.Shots[0].Stage.near != "/the/set" {
		t.Fatalf("got %q", plan.Shots[0].Stage.near)
	}
}
