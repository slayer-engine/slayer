package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/scene/sky"
)

// swarmSetPath is the swarm set, a copy kept beside these tests.
const swarmSetPath = "testdata/swarm.yaml"

// swarmSet is the swarm's set, with texts of it changed as asked, each as
// the text it was and the text it becomes, written to a fresh directory;
// it fails the test if the set holds no such text.
func swarmSet(t *testing.T, changes ...string) string {
	t.Helper()
	written, err := os.ReadFile(swarmSetPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(written)
	for at := 0; at+1 < len(changes); at += 2 {
		if !strings.Contains(text, changes[at]) {
			t.Fatalf("the swarm holds no %q", changes[at])
		}
		text = strings.Replace(text, changes[at], changes[at+1], 1)
	}
	path := filepath.Join(t.TempDir(), "swarm.yaml")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The swarm's set stages a star, its light and its sixty rings of panels,
// the haze, and a sky of stars whose dark is the set's own: one lamp, and
// a ball and a ring each for the things.
func TestTheSwarmSetStagesTheSwarm(t *testing.T) {
	given := smallAsked()
	given.set = swarmSetPath
	world, made, _, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(world.Things), 1+60; got != want {
		t.Errorf("the swarm stages %d things, want %d", got, want)
	}
	if got := len(world.Lamps); got != 1 || made.lamps != 1 {
		t.Errorf("the swarm stages %d lamps and tallies %d, want one",
			got, made.lamps)
	}
	if got := len(world.Volumes); got != 1 {
		t.Errorf("the swarm stages %d volumes, want its haze", got)
	}
	stars, starry := world.Sky.(sky.Stars)
	if !starry || stars.Seed != 7 || stars.Dark.R != 0.002 ||
		stars.Dark.B != 0.004 {
		t.Errorf("the swarm's sky is %+v", world.Sky)
	}
}

// A lantern that says too little to be drawn is refused by what it
// leaves out, and by its name.
func TestALanternThatSaysTooLittleIsRefused(t *testing.T) {
	for _, each := range []struct{ was, now, says string }{
		{"        swarm:\n          orbits: 60\n          panels: 120\n" +
			"          band-width: 0.4\n          turn: {value: 60, " +
			"unit: s}\n", "", "says no swarm"},
		{"        surface: {kelvin: 4800, green: 38}\n", "",
			"says no surface"},
		{"        radius: {value: 1, unit: m}\n", "", "says no radius"},
		{"        place: {at: origin}", "        east: 0\n        north: 0",
			"stands at the origin"},
	} {
		given := smallAsked()
		given.set = swarmSet(t, each.was, each.now)
		_, _, _, err := staged(given)
		if err == nil || !strings.Contains(err.Error(), each.says) ||
			!strings.Contains(err.Error(), "the lantern") {
			t.Errorf("%q: staged says %v, want it to name the lantern and "+
				"say %q", each.now, err, each.says)
		}
	}
}

// A lantern that says it does not turn holds its rings still, and a thing
// the manufactory makes that says place, which only a star and a lantern
// draw, is refused.
func TestOnlyAStarAndALanternSayPlace(t *testing.T) {
	given := smallAsked()
	given.set = swarmSet(t, "        place: {at: origin}",
		"        place: {at: origin}\n        turning: false")
	if _, _, _, err := staged(given); err != nil {
		t.Errorf("a lantern that does not turn is refused: %v", err)
	}
	given = smallAsked()
	given.set = swarmSet(t, "        kind: lantern", "        kind: can")
	if _, _, _, err := staged(given); err == nil {
		t.Error("a can that says swarm and surface was staged")
	}
}

// A length in kilometres is divided once by the metres in the world's
// unit, and numbers in thousands of kilometres come out of the same
// lengths written in kilometres in a world whose unit
// is a thousand kilometres: every one exactly, since a single division of
// two exact numbers is rounded once and to the number that is written.
func TestAThousandKilometreUnitKeepsTheNumbers(t *testing.T) {
	const thousandKilometres = 1e6
	for _, each := range []struct{ kilometres, want float64 }{
		{1840000, 1840}, {1472000, 1472}, {192000, 192}, {1000, 1},
		{100, 0.1}, {3600000, 3600}, {5200000, 5200}, {30000, 30},
		{9000, 9}, {45000, 45},
	} {
		got, err := worldLength(each.kilometres, "km", thousandKilometres)
		if err != nil || got != each.want {
			t.Errorf("%v km in a unit of 1e6 m is %v, %v; want %v",
				each.kilometres, got, err, each.want)
		}
	}
}

// A length in metres at a unit of one metre is itself, bit for bit, and a
// length in the radii of a star is refused, since this stage has none.
func TestALengthInMetresIsItselfAtAUnitOfOne(t *testing.T) {
	for _, metres := range []float64{1, 0.4, 14, 2.5, 0.05, 26.000000000000004} {
		if got, err := worldLength(metres, "m", 1); err != nil || got != metres {
			t.Errorf("%v m at one metre to the unit is %v, %v", metres, got, err)
		}
	}
	if _, err := worldLength(1, "radii", 1); err == nil {
		t.Error("a length in radii was drawn")
	}
}
