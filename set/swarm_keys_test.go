package set

import (
	"strings"
	"testing"
	"time"
)

// oneSwarm is a swarm as a set says it, flow style, with every key.
const oneSwarm = "{orbits: 60, panels: 120, band-width: 0.4, wear: 0.25, " +
	"glass: 1.5, spread: 2, narrowest: 0.1, turn: {value: 60, unit: s}, " +
	"fastest: {value: 5, unit: s}}"

// aLantern is a lantern with its star and its swarm, the keys after it
// added.
func aLantern(more string) string {
	return one("lamp", "lantern", "        radius: {value: 1, unit: m}\n"+
		"        surface: {kelvin: 4800, green: 38}\n"+
		"        swarm: "+oneSwarm+"\n"+more)
}

// A lantern's radius, surface and swarm are read into the thing, and a star
// by itself says a radius and a surface.
func TestALanternSaysItsStarAndItsSwarm(t *testing.T) {
	made, err := readV2(aLantern("        turning: true\n") +
		"      sun:\n        kind: star\n        seed: 2\n" +
		"        place: {at: origin}\n" +
		"        radius: {value: 695700, unit: km}\n" +
		"        surface: {kelvin: 5772, green: 40}\n")
	if err != nil {
		t.Fatal(err)
	}
	lamp, sun := made.Things()[0], made.Things()[1]
	swarm, said := lamp.Swarm()
	want := Swarm{Orbits: 60, Panels: 120, BandWidth: 0.4, Wear: 0.25,
		Glass: 1.5, Spread: 2, Narrowest: 0.1, Turn: time.Minute,
		Fastest: 5 * time.Second}
	if !said || swarm != want {
		t.Errorf("the swarm is %+v, %v; want %+v", swarm, said, want)
	}
	if value, unit, has := lamp.Radius(); !has || value != 1 || unit != "m" {
		t.Errorf("the lantern's radius is %v %q, %v", value, unit, has)
	}
	if surface, has := lamp.Surface(); !has ||
		surface != (Surface{Kelvin: 4800, Green: 38}) {
		t.Errorf("the lantern's surface is %+v, %v", surface, has)
	}
	if turns, has := lamp.Turning(); !has || !turns {
		t.Errorf("the lantern turns: %v, %v", turns, has)
	}
	if lamp.PlacedAt() != "origin" {
		t.Errorf("the lantern stands at %q", lamp.PlacedAt())
	}
	if _, has := sun.Swarm(); has {
		t.Error("a star says a swarm it never said")
	}
	if value, unit, _ := sun.Radius(); value != 695700 || unit != "km" {
		t.Errorf("the star's radius is %v %q", value, unit)
	}
}

// A swarm that leaves out a key it needs, or says a number outside what a
// swarm can be, is refused, by the key.
func TestASwarmRefusesWhatItCannotHold(t *testing.T) {
	for _, each := range []struct{ was, now, says string }{
		{"orbits: 60, ", "", "orbits"},
		{"panels: 120, ", "", "panels"},
		{"band-width: 0.4, ", "", "band-width"},
		{"turn: {value: 60, unit: s}, ", "", "turn"},
		{"orbits: 60", "orbits: 0", "orbits"},
		{"orbits: 60", "orbits: 2.5", "orbits"},
		{"panels: 120", "panels: -1", "panels"},
		{"wear: 0.25", "wear: 1.5", "wear"},
		{"glass: 1.5", "glass: -1", "glass"},
		{"turn: {value: 60, unit: s}", "turn: {value: 60, unit: min}", "unit"},
		{"turn: {value: 60, unit: s}", "turn: 60", "turn"},
		{"turn: {value: 60, unit: s}", "turn: {value: 1e10, unit: s}", "value"},
		{"band-width: 0.4", "band-width: wide", "band-width"},
		{"spread: 2", "spread: -2", "spread"},
		{"spread: 2", "stretch: 2", "stretch"},
	} {
		text := strings.Replace(aLantern(""), each.was, each.now, 1)
		_, err := readV2(text)
		if err == nil || !strings.Contains(err.Error(), each.says) {
			t.Errorf("%q to %q: read says %v, want a refusal naming %q",
				each.was, each.now, err, each.says)
		}
	}
}

// A surface that leaves out its temperature or its brightness, or says
// one a star cannot have, is refused.
func TestASurfaceRefusesWhatItCannotHold(t *testing.T) {
	for _, each := range []struct{ was, now string }{
		{"kelvin: 4800, ", ""},
		{", green: 38", ""},
		{"kelvin: 4800", "kelvin: 0"},
		{"kelvin: 4800", "kelvin: 1e7"},
		{"green: 38", "green: 0"},
		{"green: 38", "green: -5"},
	} {
		text := strings.Replace(aLantern(""), each.was, each.now, 1)
		if _, err := readV2(text); err == nil {
			t.Errorf("a surface of %q was taken", each.now)
		}
	}
}

// A list of temperatures is read in the order written, a range is read as
// a range, and a list that is empty or holds a temperature a light cannot
// have is refused.
func TestLightsTakeAListOfTemperatures(t *testing.T) {
	made, err := readV2(one("ring", "culture-orbital",
		"        lights: {kelvin: [1900, 2300, 2700, 3200]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	listed, has := made.Things()[0].Temperatures()
	if !has || len(listed) != 4 || listed[0] != 1900 || listed[1] != 2300 ||
		listed[2] != 2700 || listed[3] != 3200 {
		t.Errorf("the temperatures are %v, %v", listed, has)
	}
	made, err = readV2(one("ring", "culture-orbital",
		"        lights: {kelvin: {from: 1900, to: 3200}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, has := made.Things()[0].Temperatures(); has {
		t.Error("a range is listed as temperatures")
	}
	for _, mistake := range []string{"[]", "[0]", "[1900, 2e6]", "[1900, hot]"} {
		_, err := readV2(one("ring", "culture-orbital",
			"        lights: {kelvin: "+mistake+"}\n"))
		if err == nil {
			t.Errorf("the temperatures %s were taken", mistake)
		}
	}
}

// aDarkSky is a world half whose stars say a dark, flow style.
const aDarkSky = "  setting: space\n  world:\n    unit: 1\n    sky:\n" +
	"      stars: {seed: 7, share: 0, size: 0, bright: 0, " +
	"dark: {srgb_linear: [0.002, 0.002, 0.004]}}\n      source: eye\n"

// A sky of stars says the colour between them, and says none where the set
// does not.
func TestStarsSayTheColourBetweenThem(t *testing.T) {
	made, err := readV2(aDarkSky)
	if err != nil {
		t.Fatal(err)
	}
	world, _ := made.World()
	sky, _ := world.Sky()
	stars, _ := sky.Starry()
	dark, said := stars.Dark()
	red, green, blue := dark.Linear()
	if !said || red != 0.002 || green != 0.002 || blue != 0.004 {
		t.Errorf("the dark is %v %v %v, %v", red, green, blue, said)
	}
	made, err = readV2(strings.Replace(aDarkSky,
		", dark: {srgb_linear: [0.002, 0.002, 0.004]}", "", 1))
	if err != nil {
		t.Fatal(err)
	}
	world, _ = made.World()
	sky, _ = world.Sky()
	stars, _ = sky.Starry()
	if _, said := stars.Dark(); said {
		t.Error("a sky that says no dark has one")
	}
}

// A dark that is no colour is refused, and so is one in a file that does
// not name schema version 2.
func TestADarkSkyRefusesWhatItCannotBe(t *testing.T) {
	for _, now := range []string{"dark: 0.1", "dark: {srgb_linear: [0, 0]}",
		"dark: {srgb_linear: [0, 0, -1]}"} {
		text := strings.Replace(aDarkSky,
			"dark: {srgb_linear: [0.002, 0.002, 0.004]}", now, 1)
		if _, err := readV2(text); err == nil {
			t.Errorf("%q was taken", now)
		}
	}
	source := strings.Replace(v2Text(defaultFilm, aDarkSky), ecosystemV2Schema,
		EcosystemSchema, 1)
	if _, err := Read("t.yaml", []byte(source)); err == nil {
		t.Error("a file of schema version 1 took a dark")
	}
}
