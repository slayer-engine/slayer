package set

import (
	"crypto/sha256"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry"
)

const studioEngineRecipe = "engine: {name: v12, component: assembled-engine}"

// wideV12Profile is the profile the registry builds the V12 from, which
// a test of an engine of its own starts from.
func wideV12Profile(t *testing.T) []byte {
	t.Helper()
	found, err := registered()
	if err != nil {
		t.Fatal(err)
	}
	engine, err := found.FindEngine("v12")
	if err != nil {
		t.Fatal(err)
	}
	source, err := engine.Source(registry.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return source.Raw
}

func TestEngineRecipeLoadsEditableGeometryAndTracksTheProfile(t *testing.T) {
	studio := "testdata/wide-v12.yaml"
	raw, err := os.ReadFile(studio)
	if err != nil {
		t.Fatal(err)
	}
	profile := wideV12Profile(t)
	directory := t.TempDir()
	file := filepath.Join(directory, "engine.yaml")
	scene := strings.ReplaceAll(string(raw), "name: v12", "file: engine.yaml")
	load := func(source []byte) Recipe {
		t.Helper()
		if err := os.WriteFile(file, source, 0o600); err != nil {
			t.Fatal(err)
		}
		made, err := Read(filepath.Join(directory, "studio.yaml"), []byte(scene))
		if err != nil {
			t.Fatal(err)
		}
		row, ok := made.Recipe("wide")
		if !ok || row.Kind() != manufacture.VEngineDisplayKind || row.Digest() == "" {
			t.Fatalf("engine recipe missing or unchecked: %+v", row)
		}
		return row
	}
	first := load(profile)
	second := load([]byte(strings.Replace(string(profile), "bore-mm: 125", "bore-mm: 100", 1)))
	if first.Digest() == second.Digest() {
		t.Fatal("a sidecar edit reused the old recipe digest")
	}
	original, err := first.Construction()
	if err != nil {
		t.Fatal(err)
	}
	variant, err := second.Construction()
	if err != nil {
		t.Fatal(err)
	}
	out, err := manufacture.ExtentOf(*original, manufacture.Sow(5))
	if err != nil {
		t.Fatal(err)
	}
	narrower, err := manufacture.ExtentOf(*variant, manufacture.Sow(5))
	if err != nil || !(narrower.Max.X < out.Max.X) {
		t.Fatalf("narrower bore bounds = %+v, original = %+v, error = %v", narrower, out, err)
	}
}

func TestJ58RecipeChecksDuctsInsideItsEnvelope(t *testing.T) {
	file := "testdata/wide-v12.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene := strings.Replace(string(raw), studioEngineRecipe,
		"j58-display: {kind: j58, bypass-diameter-m: 0.10, envelope-m: 1.54}", 1)
	made, err := Read(file, []byte(scene))
	if err != nil {
		t.Fatal(err)
	}
	spec, _ := made.Recipe("wide")
	row, err := spec.Construction()
	if err != nil {
		t.Fatal(err)
	}
	box, err := manufacture.ExtentOf(*row, manufacture.Sow(5))
	if err != nil || math.Abs(box.Max.Y-1.54) > 1e-12 {
		t.Fatalf("J58 extent %v: %v", box, err)
	}
	// The duct would intersect the case inside this envelope.
	narrow := strings.Replace(scene, "envelope-m: 1.54", "envelope-m: 1.448", 1)
	if _, err := Read(file, []byte(narrow)); err == nil || !strings.Contains(err.Error(), "bypass tubes") {
		t.Fatalf("an overlapping bypass should fail at read time, got %v", err)
	}
}

func TestEngineRecipeSelectsAGivenBankAndCylinder(t *testing.T) {
	file := "testdata/wide-v12.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene := strings.Replace(string(raw), studioEngineRecipe,
		"engine: {name: v12, component: piston, bank: left, cylinder: 3}", 1)
	made, err := Read(file, []byte(scene))
	if err != nil {
		t.Fatal(err)
	}
	recipe, ok := made.Recipe("wide")
	if !ok {
		t.Fatal("missing piston recipe")
	}
	part, err := recipe.Construction()
	if err != nil {
		t.Fatal(err)
	}
	refs := manufacture.EngineComponentReferences(*part)
	if len(refs) != 12 || refs[2].Bank != "left" || refs[2].Cylinder != 3 {
		t.Fatalf("piston reference population = %v", refs)
	}
	if _, err := manufacture.MakeWithComplexity(*part, manufacture.Sow(5), "demo"); err != nil {
		t.Fatal(err)
	}
	// The recipe must reject an index beyond this profile's six-cylinder bank.
	tooFar := strings.Replace(scene, "cylinder: 3", "cylinder: 7", 1)
	if _, err := Read(file, []byte(tooFar)); err == nil || !strings.Contains(err.Error(), "outside its bank") {
		t.Fatalf("invalid cylinder = %v", err)
	}
}

func TestJ58ComponentStudyLoadsAndChecksItsSelectors(t *testing.T) {
	file := "testdata/j58-components.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Things()) != 10 {
		t.Fatalf("component study has %d placements", len(made.Things()))
	}
	for _, change := range []struct{ before, after, message string }{
		{"component: turbine", "component: typo", "/turbine/j58-display/component"},
		{"kind: j58, bypass-diameter-m: 0.13, envelope-m: 1.58, component: turbine",
			"kind: j58-test-stand, bypass-diameter-m: 0.13, envelope-m: 1.58, component: turbine",
			"/turbine/j58-display/kind"},
	} {
		edit := strings.Replace(string(raw), change.before, change.after, 1)
		if _, err := Read(file, []byte(edit)); err == nil || !strings.Contains(err.Error(), change.message) {
			t.Fatalf("expected %q, got %v", change.message, err)
		}
	}
}

func TestJetEngineStudioResolvesAllViews(t *testing.T) {
	file := "testdata/jet-engines.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	made, err := Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Things()) != 15 {
		t.Fatalf("jet studio has %d placements", len(made.Things()))
	}
	for _, kind := range []string{"f110", "yj93", "f119", "xa102", "f135"} {
		for _, view := range []string{"assembled", "exposed", "exploded"} {
			name := kind + "-" + view
			recipe, ok := made.Recipe(name)
			if !ok {
				t.Fatalf("missing %s", name)
			}
			if _, err := recipe.Construction(); err != nil || recipe.Kind() != kind {
				t.Fatalf("%s: resolution = %q, %v", name, recipe.Kind(), err)
			}
		}
	}
	invalid := strings.Replace(string(raw), "kind: yj93, component: exposed", "kind: yj93, component: fan", 1)
	if _, err := Read(file, []byte(invalid)); err == nil {
		t.Fatal("the turbojet accepted a separate fan component")
	}
}

func TestMechanicalEngineStudioResolvesItsAssemblies(t *testing.T) {
	file := "testdata/mechanical-engine-assemblies.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Things()) != 10 {
		t.Fatalf("studio has %d placements", len(scene.Things()))
	}
	piece := strings.Replace(string(raw), "kind: shvetsov-ash-73tk, component: exploded",
		"kind: shvetsov-ash-73tk, component: front-cylinder-1", 1)
	if _, err := Read(file, []byte(piece)); err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(piece, "front-cylinder-1", "front-cylinder-10", 1)
	if _, err := Read(file, []byte(bad)); err == nil || !strings.Contains(err.Error(), "has no module") {
		t.Fatalf("unknown cylinder did not fail assembly validation: %v", err)
	}
}

// TestBundleProfileSnapshotRejectsChangingSource checks that two engine
// recipes cannot attach different bytes under the same provenance path.
func TestBundleProfileSnapshotRejectsChangingSource(t *testing.T) {
	const fixture = "testdata/wide-v12.yaml"
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	profile := wideV12Profile(t)
	edit := "wide: {" + studioEngineRecipe + "}"
	scene := strings.Replace(string(raw), edit, `wide: {engine: {file: engines/wide-v12.yaml}}
    piston: {engine: {file: engines/wide-v12.yaml, component: piston, bank: left, cylinder: 3}}`, 1)
	if scene == string(raw) {
		t.Fatal("engine recipe fixture changed")
	}
	const asset = "bundle/engines/wide-v12.yaml"
	read := func(change bool) Set {
		t.Helper()
		var reads int
		made, err := ReadWithBundleAssets("bundle/studio.yaml", []byte(scene), func(name string) (string, []byte, error) {
			if name != "engines/wide-v12.yaml" {
				t.Fatalf("requested unexpected bundle profile %q", name)
			}
			reads++
			if change && reads > 1 {
				return asset, []byte(string(profile) + "\n# edited during reading\n"), nil
			}
			return asset, profile, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	want := map[string][32]byte{asset: sha256.Sum256(profile)}
	if got, err := read(false).ProfileSources(); err != nil || !maps.Equal(got, want) {
		t.Errorf("bundle profile snapshot = %v, %v; want %v", got, err, want)
	}
	got, err := read(true).ProfileSources()
	if got != nil || err == nil || !strings.Contains(err.Error(), "profile source changed while reading: "+asset) {
		t.Errorf("accepted a mixed bundle profile snapshot: %v, %v", got, err)
	}
}
