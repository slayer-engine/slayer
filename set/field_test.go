package set_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/slayer/set"
)

// fieldSchema is the line that names schema version 2, which a field is
// written in.
const fieldSchema = "\"$schema\": https://github.com/janearc/slayer/" +
	"schemas/ecosystem-v2.json\n"

// fieldDay is the lines that say the scene's day, which stages a field.
const fieldDay = "  date: \"2026-07-10\"\n  timeofday: 1300\n" +
	"  utc-offset: {value: 1, unit: h}\n"

// fieldTerrain is the line that says the scene's terrain, which a field
// is sown on.
const fieldTerrain = "  terrain: {from: fixture, file: fixture.tif, " +
	"west: 1001, north: 8999, across: 150, down: 100, step: 2}\n"

// fieldSaid is a field of maize, every key said.
const fieldSaid = `      the corn:
        crop: {species: zea-mays}
        area: {west: 1010, south: 8960, east: 1050, north: 8980}
        rows:
          heading: {value: 90, unit: deg}
          spacing: {value: 0.76, unit: m}
        spacing: {value: 0.2, unit: m}
        near: {value: 10, unit: m}
        far: {value: 40, unit: m}
        seed: 4
`

// fieldScene is a scene of a field on a terrain on a day in July, without
// its schema line.
const fieldScene = `scene:
  name: a field
  light: ambient
  location: {lat: 62.111, lon: -7.4271}
` + fieldDay + fieldTerrain + `  film: {width: 64, height: 48, rays: 1}
  cameras:
    view:
      location: {at: [1050, 8950, 30]}
      orientation: {look_at: [1060, 8960, 0]}
  set:
    fields:
` + fieldSaid

// readField is the set a field's scene says, its schema line first where
// it names one, with an edit made to its text, or the reader's refusal.
func readField(t *testing.T, schema bool, from, to string) (set.Set,
	error) {
	t.Helper()
	text := fieldScene
	if schema {
		text = fieldSchema + text
	}
	if !strings.Contains(text, from) {
		t.Fatalf("the field's scene has no %q to change", from)
	}
	return set.Read("field.yaml", []byte(strings.Replace(text, from, to, 1)))
}

// theField is the one field a set sows, or the test stops.
func theField(t *testing.T, made set.Set, err error) set.Field {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	fields := made.Fields()
	if len(fields) != 1 {
		t.Fatalf("%d fields", len(fields))
	}
	return fields[0]
}

// A field is read key for key, under schema version 2: its crop from the
// carried book, its rectangle as corners from its west and south round,
// its rows, spacing, levels and seed, and its growth on the scene's day.
func TestAFieldIsReadAsSaid(t *testing.T) {
	made, err := readField(t, true, "", "")
	field := theField(t, made, err)
	if field.Name() != "the corn" || field.Book() != "" ||
		field.Species() != "zea-mays" ||
		field.Profile().Species != "Zea mays" {
		t.Errorf("field %q of %s in %s, profile %q", field.Name(),
			field.Species(), field.Book(), field.Profile().Species)
	}
	corners := [][2]float64{{1010, 8960}, {1050, 8960}, {1050, 8980},
		{1010, 8980}}
	if !reflect.DeepEqual(field.Corners(), corners) {
		t.Errorf("corners %v, want %v", field.Corners(), corners)
	}
	if field.Heading() != 90 || field.Rows() != 0.76 ||
		field.Spacing() != 0.2 || field.Near() != 10 || field.Far() != 40 ||
		field.Seed() != 4 || field.Growth().Stage != cereals.Green {
		t.Errorf("heading %v, rows %v, spacing %v, near %v, far %v, seed "+
			"%v, growth %+v", field.Heading(), field.Rows(), field.Spacing(),
			field.Near(), field.Far(), field.Seed(), field.Growth())
	}
	if along := field.Along(); along[0] != 1 || along[1] > 1e-12 {
		t.Errorf("rows heading east run %v", along)
	}
}

// A field that says no levels' reaches has the cereals' own, and one of
// corners has them as said.
func TestAFieldLeavesOutItsLevels(t *testing.T) {
	made, err := readField(t, false, "        near: {value: 10, unit: m}\n"+
		"        far: {value: 40, unit: m}\n", "")
	field := theField(t, made, err)
	if field.Near() != cereals.DemoWithin || field.Far() != cereals.QuickWithin {
		t.Errorf("near %v and far %v", field.Near(), field.Far())
	}
	made, err = readField(t, true, "area: {west: 1010, south: 8960, east: "+
		"1050, north: 8980}", "corners: [[1010, 8960], [1050, 8960], "+
		"[1030, 8990]]")
	field = theField(t, made, err)
	corners := [][2]float64{{1010, 8960}, {1050, 8960}, {1030, 8990}}
	if !reflect.DeepEqual(field.Corners(), corners) {
		t.Errorf("corners %v, want %v", field.Corners(), corners)
	}
}

// A field is staged by the scene's date: bare in early May, ripe in late
// September, stubble in December.
func TestAFieldIsStagedByTheDate(t *testing.T) {
	for day, want := range map[string]string{"2026-05-05": cereals.Bare,
		"2026-09-23": cereals.Ripe, "2026-12-10": cereals.Stubble} {
		made, err := readField(t, false, "2026-07-10", day)
		if got := theField(t, made, err).Growth().Stage; got != want {
			t.Errorf("%s: %s, want %s", day, got, want)
		}
	}
}

// A field's crop may be from a book beside its set.
func TestAFieldsCropFromABookBesideItsSet(t *testing.T) {
	folder := t.TempDir()
	book := filepath.Join(folder, "crops.yaml")
	if err := os.WriteFile(book, cereals.Embedded(), 0o600); err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(fieldScene, "crop: {", "crop: {file: crops.yaml, ", 1)
	made, err := set.Read(filepath.Join(folder, "field.yaml"), []byte(text))
	if field := theField(t, made, err); field.Book() != "crops.yaml" ||
		field.Profile().Kind != "zea-mays" {
		t.Errorf("a crop from %s reads %q", field.Book(),
			field.Profile().Kind)
	}
}

// Anti: every key of a field is refused, with the reason, where it is
// left out when it must be said, said in the wrong unit or kind, or out
// of its bounds; a field whose crop is not in its book, whose outline
// holds no ground or is said twice, whose near is past its far or whose
// rows walk past the cap is refused; and so is one on a scene with no
// terrain or no date.
func TestAFieldRefusesWhatCannotBeRead(t *testing.T) {
	area := "area: {west: 1010, south: 8960, east: 1050, north: 8980}"
	for name, edit := range map[string]struct{ from, to, want string }{
		"no crop": {"        crop: {species: " +
			"zea-mays}\n", "", "this has no crop"},
		"no species": {"crop: {species: zea-mays}", "crop: {}", "this has no species"},
		"manufactory's book": {"crop: {", "crop: {file: \"@builtin\", ",
			"names manufactory's book"},
		"a species the book lacks": {"species: zea-mays",
			"species: oryza-sativa", "no cereal named \"oryza-sativa\""},
		"a book not there": {"crop: {", "crop: {file: nowhere.yaml, ",
			"crop's book"},
		"area and corners": {area, area + "\n        corners: [[1, 2], " +
			"[3, 4], [5, 7]]", "one of the two"},
		"no outline":  {"        " + area + "\n", "", "one of the two"},
		"two corners": {area, "corners: [[1, 2], [3, 4]]", "list of 3"},
		"a corner of three": {area, "corners: [[1, 2, 3], [3, 4], [5, 7]]",
			"[east, north]"},
		"a corner a word": {area, "corners: [[1, a], [3, 4], [5, 7]]",
			"corners takes a number"},
		"corners in a line": {area, "corners: [[0, 0], [1, 1], [2, 2]]",
			"hold no ground"},
		"east before west": {"east: 1050", "east: 1000",
			"east beyond its west"},
		"no rows": {"        rows:\n          heading: {value: 90, unit: " +
			"deg}\n          spacing: {value: 0.76, unit: m}\n", "",
			"this has no rows"},
		"rows without heading": {"          heading: {value: 90, unit: " +
			"deg}\n", "", "this has no heading"},
		"rows without spacing": {"          spacing: {value: 0.76, unit: " +
			"m}\n", "", "this has no spacing"},
		"heading in radians": {"{value: 90, unit: deg}",
			"{value: 1, unit: rad}", "unit takes"},
		"heading past a turn": {"{value: 90, unit: deg}",
			"{value: 400, unit: deg}", "value takes a number"},
		"rows too close": {"{value: 0.76, unit: m}", "{value: 0.05, unit: m}",
			"value takes a number"},
		"no spacing": {"        spacing: {value: 0.2, unit: m}\n", "",
			"this has no spacing"},
		"spacing too wide": {"spacing: {value: 0.2, unit: m}",
			"spacing: {value: 6, unit: m}", "value takes a number"},
		"near past far": {"near: {value: 10, unit: m}",
			"near: {value: 50, unit: m}", "farther than its far"},
		"far in feet": {"far: {value: 40, unit: m}",
			"far: {value: 40, unit: ft}", "unit takes"},
		"no seed":        {"        seed: 4\n", "", "this has no seed"},
		"seed of a part": {"seed: 4", "seed: 4.5", "whole number"},
		"a key it lacks": {"seed: 4", "seed: 4\n        width: 3", "width"},
		"a field a word": {fieldSaid, "      the corn: maize\n", "keys under"},
		"past the cap": {area, "area: {west: 0, south: 0, east: 1000, " +
			"north: 1000}", "past the most"},
		"no date":    {fieldDay, "", "the scene says none"},
		"no terrain": {fieldTerrain, "", "the set has none"},
	} {
		_, err := readField(t, false, edit.from, edit.to)
		mustHold(t, name, err, edit.want)
	}
}
