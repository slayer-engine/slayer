package searching

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/music/beats"
)

// TestRelativeDataPathIsUnderTheRoot checks that a relative path in a
// screenplay is found under the data folder.
func TestRelativeDataPathIsUnderTheRoot(t *testing.T) {
	root := t.TempDir()
	got, err := inDataRoot("terrain/hawaii/relief.tif", root)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "terrain", "hawaii", "relief.tif"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestAbsoluteDataPathIsKept checks that an absolute path is as given, with
// a root or without one.
func TestAbsoluteDataPathIsKept(t *testing.T) {
	absolute := filepath.Join(t.TempDir(), "stars.json")
	for _, root := range []string{"", t.TempDir()} {
		got, err := inDataRoot(absolute, root)
		if err != nil || got != absolute {
			t.Fatalf("root %q: got %q, %v; want %q", root, got, err, absolute)
		}
	}
}

// TestRelativeDataPathWithNoRootIsRefused is the anti-test of the two
// above: a relative path is not read from the folder the film is run in,
// and the refusal names the setting.
func TestRelativeDataPathWithNoRootIsRefused(t *testing.T) {
	got, err := inDataRoot("terrain/relief.tif", "")
	if err == nil || got != "" {
		t.Fatalf("got %q, %v; want a refusal", got, err)
	}
	if !strings.Contains(err.Error(), dataRootSetting) {
		t.Fatalf("the refusal does not name %s: %v", dataRootSetting, err)
	}
}

// TestDataPathReadsTheSetting checks that the root is the one the data
// setting names, and that with the setting empty a relative path is refused.
func TestDataPathReadsTheSetting(t *testing.T) {
	root := t.TempDir()
	t.Setenv(dataRootSetting, root)
	got, err := dataPath("catalogues/stars.json")
	if err != nil || got != filepath.Join(root, "catalogues", "stars.json") {
		t.Fatalf("got %q, %v", got, err)
	}
	t.Setenv(dataRootSetting, "")
	if _, err := dataPath("catalogues/stars.json"); err == nil {
		t.Fatal("a relative path with the setting empty was let through")
	}
}

// TestStageCatalogueRefusesRelativeDataWithNoRoot checks that the star
// catalogue of a stage is read through the data folder.
func TestStageCatalogueRefusesRelativeDataWithNoRoot(t *testing.T) {
	t.Setenv(dataRootSetting, "")
	_, err := readStageCatalogue(&CataloguePlan{File: "catalogues/stars.json"})
	if err == nil || !strings.Contains(err.Error(), dataRootSetting) {
		t.Fatalf("catalogue: %v", err)
	}
}

// writeCatalogue puts a one-point catalogue under root at name and returns
// its SHA-256.
func writeCatalogue(t *testing.T, root, name string) string {
	t.Helper()
	data := catalogue{Kind: "gaia-dr3-display", Source: "local",
		SHA:     strings.Repeat("0123456789abcdef", 4),
		Adapter: "test", Method: "fixture",
		Points: []cataloguePoint{{ID: "a", Epoch: 2016, Parsecs: 10}}}
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// TestRelativeCatalogueIsReadUnderTheDataFolder checks that a catalogue
// named relatively is found under the data folder, for a stage and for the
// standalone study, and not beside the plan.
func TestRelativeCatalogueIsReadUnderTheDataFolder(t *testing.T) {
	root := t.TempDir()
	t.Setenv(dataRootSetting, root)
	name := filepath.Join("catalogues", "stars.json")
	sum := writeCatalogue(t, root, name)
	data, err := readStageCatalogue(&CataloguePlan{File: name, SHA: sum})
	if err != nil || len(data.Points) != 1 {
		t.Fatalf("stage: %v", err)
	}
	edit := &Edit{Grid: &beats.Grid{Score: beats.Score{Duration: 64,
		Beats: beats.Pulse{Times: []float64{0, 1, 2, 3, 4, 5, 6, 7, 8}}}},
		Plan: Plan{CatalogueStudy: &CataloguePlan{File: name, SHA: sum,
			Start: "1.1", End: "end", Near: 1, Far: 100,
			Eye: [3]float64{0, 0, 1}, Wide: 60, Pixels: 1, HomePixels: 2}}}
	if err := edit.readCatalogue(filepath.Join(t.TempDir(), "plan.yaml")); err != nil {
		t.Fatalf("study: %v", err)
	}
}
