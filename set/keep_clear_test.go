package set_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/set"
)

// clearOutline is the line of ground kept clear for a walk: a strip 4 m
// wide from east 1010 to 1040 along north 8970.
const clearOutline = "        outline: [[1010, 8968], [1040, 8968], " +
	"[1040, 8972], [1010, 8972]]\n"

// clearWalk is the walk kept clear, for its own arbor and any fern.
const clearWalk = "    clear:\n      the walk:\n" + clearOutline +
	"        for: [the arbor, fern]\n"

// clearThings is a person beside the walk, its arbor on it and a fern of
// the recipe fern on it.
const clearThings = `    things:
      the beside mark: {kind: human-scale-2m, seed: 1, east: 1020, north: 8980}
      the arbor: {kind: human-scale-2m, seed: 2, east: 1015, north: 8970}
      a bank fern: {recipe: fern, seed: 3, east: 1030, north: 8971}
`

// clearRecipes is the recipe of the fern on the walk.
const clearRecipes = `  recipes:
    fern: {plant: {family: fern, species: fern}}
`

// clearScene is a scene on a terrain with ground kept clear for a walk,
// what stands about it, and a field north of it, without its schema line.
var clearScene = `scene:
  name: a walk kept clear
  light: ambient
  location: {lat: 62.111, lon: -7.4271}
` + fieldDay + fieldTerrain + clearRecipes +
	`  film: {width: 64, height: 48, rays: 1}
  cameras:
    view:
      location: {at: [1050, 8950, 30]}
      orientation: {look_at: [1060, 8960, 0]}
  set:
` + clearWalk + clearThings + "    fields:\n" +
	strings.Replace(fieldSaid, "south: 8960", "south: 8974", 1)

// clearTerrain is the fixture terrain written as a block, with a strew
// and a flight of terraces from north 8940 to a northing said by NORTH.
const clearTerrain = `  terrain:
    from: fixture
    file: fixture.tif
    west: 1001
    north: 8999
    across: 150
    down: 100
    step: 2
    strew:
      density: 1
      sizes:
        smallest: {value: 0.05, unit: m}
        largest: {value: 0.5, unit: m}
        power: 2.5
      steep: {flat: 0.1, from: 0.5, until: 1.5, uphill: {value: 5, unit: m}}
      reach: 60
      sink: {least: 0.2, most: 0.4}
      colours: [[0.07, 0.07, 0.065]]
      source: "picked, for a test"
    terraces:
      the flight:
        outline: [[1010, 8940], [1050, 8940], [1050, NORTH], [1010, NORTH]]
        tread: {value: 4, unit: m}
        batter: 0.2
        stone: {value: 0.4, unit: m}
        cope: {value: 0.6, unit: m}
        grade: 0.4
        soil: {name: grass, reflectance: [0.12, 0.2, 0.05], source: "picked"}
        tilled: {name: earth, reflectance: [0.07, 0.05, 0.035], source: "picked"}
`

// readClear is the set clearScene says with an edit made to its text, or
// the reader's refusal.
func readClear(t *testing.T, from, to string) (set.Set, error) {
	t.Helper()
	if !strings.Contains(clearScene, from) {
		t.Fatalf("the scene has no %q to change", from)
	}
	return set.Read("clear.yaml", []byte(fieldSchema+
		strings.Replace(clearScene, from, to, 1)))
}

// readTerraced is the set clearScene says on a terrain whose flight of
// terraces reaches north to a northing, or the reader's refusal.
func readTerraced(t *testing.T, north string) (set.Set, error) {
	t.Helper()
	return readClear(t, fieldTerrain,
		strings.ReplaceAll(clearTerrain, "NORTH", north))
}

// refusedNaming fails the test unless an error is a refusal that names
// each of some names, quoted.
func refusedNaming(t *testing.T, err error, names ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("read, where %q should be refused", names)
	}
	for _, name := range names {
		if !strings.Contains(err.Error(), `"`+name+`"`) {
			t.Errorf("the refusal does not name %q: %v", name, err)
		}
	}
}

// TestGroundKeptClearTakesWhatItIsFor reads a walk kept clear with its
// own arbor on it by name and a fern by its recipe, and a person beside it.
func TestGroundKeptClearTakesWhatItIsFor(t *testing.T) {
	made, err := readClear(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	areas := made.Clearings()
	if len(areas) != 1 || areas[0].Name != "the walk" ||
		len(areas[0].Outline) != 4 || len(areas[0].For) != 2 {
		t.Fatalf("the ground kept clear is %+v", areas)
	}
}

// TestGroundKeptClearTakesAFlightBesideIt reads a flight of terraces whose
// outline stops 2 m short of the walk.
func TestGroundKeptClearTakesAFlightBesideIt(t *testing.T) {
	if _, err := readTerraced(t, "8966"); err != nil {
		t.Fatal(err)
	}
}

// TestGroundKeptClearRefusesAThingStandingInIt moves the person onto the
// walk, and finds the set refused, naming the walk and the person.
func TestGroundKeptClearRefusesAThingStandingInIt(t *testing.T) {
	_, err := readClear(t, "east: 1020, north: 8980",
		"east: 1020, north: 8971")
	refusedNaming(t, err, "the walk", "the beside mark")
}

// TestGroundKeptClearRefusesAThingByAbsolutePosition stands the person on
// the walk by an absolute position, and finds the set refused.
func TestGroundKeptClearRefusesAThingByAbsolutePosition(t *testing.T) {
	_, err := readClear(t, "east: 1020, north: 8980",
		"position: {east: {value: 1025, unit: m}, north: {value: 8969, "+
			"unit: m}, up: {value: 40, unit: m}}")
	refusedNaming(t, err, "the walk", "the beside mark")
}

// TestGroundKeptClearRefusesAFieldOverIt reaches the field south across
// the walk, and finds the set refused, naming the field.
func TestGroundKeptClearRefusesAFieldOverIt(t *testing.T) {
	_, err := readClear(t, "south: 8974", "south: 8960")
	refusedNaming(t, err, "the walk", "the corn")
}

// TestGroundKeptClearRefusesAFlightOverIt reaches the flight of terraces
// north over the walk, and finds the set refused, naming the flight.
func TestGroundKeptClearRefusesAFlightOverIt(t *testing.T) {
	_, err := readTerraced(t, "8969")
	refusedNaming(t, err, "the walk", "the flight")
}

// TestGroundKeptClearRefusesAFlightAcrossIt lays the flight north across
// a walk wider than it, so no corner of either lies in the other, and
// finds the set refused: their sides cross.
func TestGroundKeptClearRefusesAFlightAcrossIt(t *testing.T) {
	text := strings.Replace(clearScene, clearOutline, "        outline: "+
		"[[1000, 8968], [1060, 8968], [1060, 8972], [1000, 8972]]\n", 1)
	text = strings.Replace(text, fieldTerrain,
		strings.ReplaceAll(clearTerrain, "NORTH", "8980"), 1)
	_, err := set.Read("clear.yaml", []byte(fieldSchema+text))
	refusedNaming(t, err, "the walk", "the flight")
}

// TestGroundKeptClearSaysItsOutline refuses an area with no outline.
func TestGroundKeptClearSaysItsOutline(t *testing.T) {
	_, err := readClear(t, clearOutline, "")
	if err == nil || !strings.Contains(err.Error(), "outline") {
		t.Fatalf("ground kept clear with no outline was read: %v", err)
	}
}

// TestGroundKeptClearRefusesAnOutlineOfTwoCorners refuses an area whose
// outline is a line, two corners.
func TestGroundKeptClearRefusesAnOutlineOfTwoCorners(t *testing.T) {
	_, err := readClear(t, clearOutline,
		"        outline: [[1010, 8968], [1040, 8968]]\n")
	if err == nil {
		t.Fatal("an outline of two corners was read")
	}
}
