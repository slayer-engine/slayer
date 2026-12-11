package session

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

// the numbers the field ground tests are laid with
const (
	// fieldTestWest and fieldTestNorth are the test terrain's west and
	// north edges, metres, as its set says them.
	fieldTestWest  = 1001
	fieldTestNorth = 8999
	// fieldTestTolerance is how near two numbers must be to be one.
	fieldTestTolerance = 1e-9 // picked: a rounding
)

// fieldTestScene is a field of maize in July on the fixture's window: a
// rectangle inside the sward test's square of drawn ground once the
// window's edges are taken off, its rows running east.
const fieldTestScene = `scene:
  name: a field
  light: ambient
  location: {lat: 62.111, lon: -7.4271}
  date: "2026-07-30"
  timeofday: 1300
  utc-offset: {value: 1, unit: h}
  terrain: {from: fixture, file: fixture.tif, west: 1001, north: 8999,
    across: 150, down: 100, step: 2}
  film: {width: 64, height: 48, rays: 1}
  cameras:
    view:
      location: {at: [1005, -9, 3]}
      orientation: {look_at: [1006, -4, 0]}
  set:
    fields:
      the corn:
        crop: {species: zea-mays}
        area: {west: 1002, south: 8990, east: 1009, north: 8998}
        rows:
          heading: {value: 90, unit: deg}
          spacing: {value: 0.76, unit: m}
        spacing: {value: 0.2, unit: m}
        near: {value: 3, unit: m}
        far: {value: 6, unit: m}
        seed: 4
`

// fieldTestField is the test scene's field, its heading as given.
func fieldTestField(t *testing.T, heading string) set.Field {
	t.Helper()
	text := strings.Replace(fieldTestScene, "{value: 90, unit: deg}",
		"{value: "+heading+", unit: deg}", 1)
	made, err := set.Read("field.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return made.Fields()[0]
}

// A set's field is laid in the scene's metres: its corners east of the
// terrain's west edge and south of its north edge, its rows running east
// for a heading of 90 and north, which is less z, for one of nought.
func TestAFieldIsInTheScenesMetres(t *testing.T) {
	field := fieldOf(fieldTestField(t, "90"), fieldTestWest, fieldTestNorth)
	if field.Corners[0] != [2]float64{1, 9} || field.Corners[2] !=
		[2]float64{8, 1} {
		t.Errorf("corners %v", field.Corners)
	}
	if way := field.Along; way[0] != 1 || way[1] > fieldTestTolerance {
		t.Errorf("rows heading east run %v", way)
	}
	north := fieldOf(fieldTestField(t, "0"), fieldTestWest, fieldTestNorth)
	if way := north.Along; way[0] != 0 || way[1] != -1 {
		t.Errorf("rows heading north run %v", way)
	}
	if field.Growth.Stage != cereals.Tasselled || field.Seed != 4 {
		t.Errorf("the field is %+v, seed %v", field.Growth, field.Seed)
	}
}

// Every plant of a set's field stands on the drawn ground, a mesh that
// rises steeply east: its place on the mesh, and every point of its
// stalk's foot under it.
func TestAFieldStandsOnTheDrawnGround(t *testing.T) {
	ground := swardTestGround(t)
	field := fieldOf(fieldTestField(t, "90"), fieldTestWest, fieldTestNorth)
	laid, err := cereals.Lay(field, ground, maths.V(5, 6, 10))
	if err != nil {
		t.Fatal(err)
	}
	if laid.Plants() == 0 {
		t.Fatal("no plants stand")
	}
	for _, place := range laid.Places() {
		under, _, found := ground.Under(place.X, place.Z)
		if !found || under.Sub(place).Len() > fieldTestTolerance {
			t.Fatalf("a plant stands at %v, the ground at %v", place, under)
		}
	}
	for _, foot := range laid.Feet() {
		under, _, found := ground.Under(foot.X, foot.Z)
		if !found || foot.Y >= under.Y {
			t.Fatalf("a foot at %v stands over the ground at %v", foot,
				under)
		}
	}
}
