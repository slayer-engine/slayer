package authoring_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
	"gopkg.in/yaml.v3"
)

const valid = "version: 1\nworld: caprica\nscene: system.yaml\ncameras: {transfer: {name: transfer}}\n"

func TestCapricaAuthoring(t *testing.T) {
	exampleDir := filepath.Join("..", "..", "testdata", "caprica-binary")
	root, err := os.OpenRoot(exampleDir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	source, err := root.Open("vaults-authoring.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	doc, err := authoring.DecodeYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Cameras["local-city"].Name != "caprica-city-epoch" || doc.Cameras["transfer"].Name != "transfer" {
		t.Fatalf("unexpected cameras: %+v", doc.Cameras)
	}
	if !reflect.DeepEqual(doc.Cameras["underwater"].Anchor, []string{"caprica", "ocean"}) {
		t.Fatalf("unexpected underwater anchor: %v", doc.Cameras["underwater"].Anchor)
	}
	if doc.Entities["caprica"].Scale != vaults.ScalePlanetaryBody || doc.Entities["ocean"].Scale != vaults.ScaleLocale {
		t.Fatalf("unexpected Caprica scale labels: %q, %q", doc.Entities["caprica"].Scale, doc.Entities["ocean"].Scale)
	}
	if firstSchool := doc.Generators["school-fish"]; firstSchool.Parent != "school" ||
		firstSchool.Count == nil || *firstSchool.Count != 200 {
		t.Fatalf("unexpected first school: %+v", firstSchool)
	}
	set, err := doc.Scene.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer set.Close()
	var setNames struct {
		Scene struct{ Cameras map[string]yaml.Node }
	}
	if err := yaml.NewDecoder(set).Decode(&setNames); err != nil {
		t.Fatal(err)
	}
	for key, camera := range doc.Cameras {
		if _, exists := setNames.Scene.Cameras[camera.Name]; !exists {
			t.Errorf("camera %q refers to absent set camera %q", key, camera.Name)
		}
	}
	asset, err := doc.Entities["caprica-city-01"].Asset.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	asset.Close()

	companion, err := root.ReadFile("vaults-authoring.yaz")
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := authoring.DecodeYAZ(reading(companion))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, reopened) {
		t.Fatalf("companion authoring values differ: %+v", reopened)
	}

	var yaz, again, canonical bytes.Buffer
	if err := authoring.EncodeYAZ(&yaz, doc, nil); err != nil {
		t.Fatal(err)
	}
	if err := authoring.EncodeYAZ(&again, reopened, nil); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(yaz.Bytes(), again.Bytes()) {
		t.Fatal("round-tripped archive bytes changed")
	}
	if err := authoring.EncodeYAML(&canonical, reopened); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plainYAML(t, yaz.Bytes()), canonical.Bytes()) {
		t.Fatal("the archive's yaz.yaml differs from canonical YAML")
	}
}

func TestYAMLValidation(t *testing.T) {
	doc, err := authoring.DecodeYAML(strings.NewReader(valid + "generators: {test: {kind: city, version: v1, seed: 0}}\n"))
	if err != nil || doc.Generators["test"].Seed == nil || *doc.Generators["test"].Seed != 0 {
		t.Fatalf("explicit zero seed lost: %+v, %v", doc, err)
	}
	for name, input := range map[string]string{
		"multiple documents": valid + "---\n" + valid,
		"duplicate key":      valid + "world: caprica\n",
		"unknown key":        valid + "ships: {}\n",
		"old inline assets":  valid + "assets: {system.yaml: {sha256: x, text: y}}\n",
		"dangling pin":       valid + "pins: {lost: {entity: missing}}\n",
		"bad path":           strings.Replace(valid, "system.yaml", "../system.yaml", 1),
		"bad version":        strings.Replace(valid, "version: 1", "version: 2", 1),
		"tag":                strings.Replace(valid, "world: caprica", "world: !!str caprica", 1),
		"anchor and alias":   valid + "entities: {one: &e {kind: city}, two: *e}\n",
		"null":               valid + "entities: null\n",
		"string coercion":    valid + "generators: {test: {kind: city, version: 1}}\n",
		"integer coercion":   valid + "generators: {test: {kind: city, version: v1, seed: 1.5}}\n",
		"empty asset":        valid + "entities: {city: {kind: city, asset: ''}}\n",
		"missing camera":     strings.Replace(valid, "{transfer: {name: transfer}}", "{}", 1),
		"invalid UTF-8":      valid + "#\xff\n",
		"cycle":              valid + "entities: {one: {kind: city, parent: two}, two: {kind: city, parent: one}}\n",
		"missing parent":     valid + "entities: {city: {kind: city, parent: planet}}\n",
		"missing gen parent": valid + "generators: {test: {kind: fish, version: v1, parent: school}}\n",
		"count overflow":     valid + "generators: {test: {kind: fish, version: v1, count: 4294967296}}\n",
		"unknown scale":      valid + "entities: {city: {kind: city, scale: city-scale}}\n",
		"wrong anchor path": strings.Replace(valid, "name: transfer", "name: transfer, anchor: [ocean]", 1) +
			"entities: {caprica: {kind: planet}, ocean: {kind: ocean, parent: caprica}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := authoring.DecodeYAML(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid YAML")
			}
		})
	}
}

func TestScaleAllowsSkippedAndSharedTiers(t *testing.T) {
	_, err := authoring.DecodeYAML(strings.NewReader(valid + `
entities:
  galaxy: {kind: galaxy, scale: galaxy}
  planet: {kind: planet, scale: planetary-body, parent: galaxy}
  moon: {kind: moon, scale: planetary-body, parent: planet}
  moonlet: {kind: moon, scale: planetary-body, parent: moon}
  city: {kind: city, parent: planet}
`))
	if err != nil {
		t.Fatal(err)
	}
}

// shotCamera is a view of a named scene with a when, written as a scene
// writes the keys: a bare date, a plain clock time and an offset in hours.
const shotCamera = "{name: transfer, scene: system.yaml, when: {date: " +
	"2026-03-20, timeofday: 830, utc-offset: {value: -4, unit: h}}}"

// A view's when is read with the scene keys' own YAML forms, and comes
// back the same through the codec.
func TestWhenIsReadAsTheSceneKeysWriteIt(t *testing.T) {
	input := strings.Replace(valid, "{name: transfer}", shotCamera, 1)
	doc, err := authoring.DecodeYAML(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	when := doc.Cameras["transfer"].When
	if when == nil || when.Date != "2026-03-20" || when.TimeOfDay == nil ||
		*when.TimeOfDay != 830 || when.Offset == nil ||
		when.Offset.Value == nil || *when.Offset.Value != -4 ||
		when.Offset.Unit != "h" {
		t.Fatalf("the when was not read as written: %+v", when)
	}
	var encoded bytes.Buffer
	if err := authoring.EncodeYAML(&encoded, doc); err != nil {
		t.Fatal(err)
	}
	again, err := authoring.DecodeYAML(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, again) {
		t.Fatalf("the when changed through the codec: %+v", again.Cameras)
	}
}

// the anti-test: a when that leaves out a key, writes a clock time as
// text, as a float or with a leading zero or a base, says a key a when
// does not take, or stands on a view with no scene, is refused.
// anti-test of TestWhenIsReadAsTheSceneKeysWriteIt
func TestWhenRefusesWhatIsNotAMoment(t *testing.T) {
	const view = "{name: transfer, scene: system.yaml, when: {date: '2026-03-20', "
	const offset = "utc-offset: {value: -4, unit: h}"
	for name, camera := range map[string]string{
		"no clock time":    view + offset + "}}",
		"no offset":        view + "timeofday: 830}}",
		"no unit":          view + "timeofday: 830, utc-offset: {value: -4}}}",
		"clock as text":    view + "timeofday: noon, " + offset + "}}",
		"clock as a float": view + "timeofday: 830.0, " + offset + "}}",
		"float-looking":    view + "timeofday: 0830, " + offset + "}}",
		"octal-looking":    view + "timeofday: 0730, " + offset + "}}",
		"hexadecimal":      view + "timeofday: 0x33e, " + offset + "}}",
		"unknown key":      view + "timeofday: 830, " + offset + ", sun: up}}",
		"space route": "{name: transfer, when: {date: '2026-03-20', " +
			"timeofday: 830, " + offset + "}}",
	} {
		t.Run(name, func(t *testing.T) {
			input := strings.Replace(valid, "{name: transfer}", camera, 1)
			if _, err := authoring.DecodeYAML(strings.NewReader(input)); err == nil {
				t.Fatal("accepted a when that is not a moment")
			}
		})
	}
}

func TestAssetPathConfinedToDocumentDirectory(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.yaml")
	if err := os.WriteFile(outside, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "escape.yaml")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, path := range []authoring.AssetPath{"escape.yaml", "../outside.yaml", "/outside.yaml", "a\\b.yaml", "http://elsewhere/"} {
		file, err := path.Open(root)
		if err == nil {
			file.Close()
			t.Errorf("opened out-of-root path %q", path)
		}
	}
}
