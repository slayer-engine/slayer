package set_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/set"
)

// swardSaid is a sward on the shore's sand, every key said: the lines
// that follow the sand's slope.
const swardSaid = `          sward:
            height: {value: 0.08, unit: m}
            spread: 0.4
            width: {value: 0.003, unit: m}
            density: 6000
            bend: 0.5
            colours: [[0.1, 0.18, 0.04], [0.13, 0.21, 0.06]]
            dry: {share: 0.1, reflectance: [0.3, 0.27, 0.15]}
            tussocks: {share: 0.02, height: {value: 0.25, unit: m}}
            near: {value: 20, unit: m}
            seed: 9
`

// swardShore is the shore's cover with the sward on its sand.
var swardShore = shoreCover + swardSaid

// readSward is the sand's sward from a cover's text, and whether it says
// one, or the reader's refusal.
func readSward(t *testing.T, cover string) (set.CoverSward, bool, error) {
	t.Helper()
	made, err := legacyLaser(t, byMetres, byMetres+cover)
	if err != nil {
		return set.CoverSward{}, false, err
	}
	ground, _ := made.Ground()
	_, layers, _ := ground.Cover()
	sward, said := layers[1].Sward()
	return sward, said, nil
}

// A surface's sward is read key for key: heights and widths in metres,
// shares, the density, every colour in order, the straw, the tussocks,
// the reach and the seed.
func TestCoverSwardIsReadAsSaid(t *testing.T) {
	sward, said, err := readSward(t, swardShore)
	if err != nil || !said {
		t.Fatalf("said %v, err %v", said, err)
	}
	want := set.CoverSward{Height: 0.08, Spread: 0.4, Width: 0.003,
		Density: 6000, Bend: 0.5, Dry: 0.1, Straw: [3]float64{0.3, 0.27,
			0.15}, Tussocks: 0.02, TussockHeight: 0.25, Near: 20, Seed: 9,
		Colours: [][3]float64{{0.1, 0.18, 0.04}, {0.13, 0.21, 0.06}}}
	if !reflect.DeepEqual(sward, want) {
		t.Errorf("sward %+v, want %+v", sward, want)
	}
}

// The keys a sward may leave out are nought where it does: no spread, no
// bend, no straw, no tussocks, seed nought.
func TestCoverSwardLeavesOutWhatItMay(t *testing.T) {
	least := "          sward:\n" +
		"            height: {value: 0.08, unit: m}\n" +
		"            width: {value: 0.003, unit: m}\n" +
		"            density: 6000\n" +
		"            colours: [[0.1, 0.18, 0.04]]\n" +
		"            near: {value: 20, unit: m}\n"
	sward, said, err := readSward(t, shoreCover+least)
	if err != nil || !said {
		t.Fatalf("said %v, err %v", said, err)
	}
	if sward.Spread != 0 || sward.Bend != 0 || sward.Dry != 0 ||
		sward.Tussocks != 0 || sward.TussockHeight != 0 || sward.Seed != 0 {
		t.Errorf("a sward that leaves keys out reads %+v", sward)
	}
}

// Anti: a surface that says no sward grows none, and the copy of the
// colours a sward hands out is the caller's own.
func TestCoverWithoutSwardGrowsNone(t *testing.T) {
	_, said, err := readSward(t, shoreCover)
	if err != nil || said {
		t.Errorf("a cover with no sward says one: %v, err %v", said, err)
	}
	sward, _, err := readSward(t, swardShore)
	if err != nil {
		t.Fatal(err)
	}
	sward.Colours[0] = [3]float64{1, 1, 1}
	again, _, _ := readSward(t, swardShore)
	if again.Colours[0] == sward.Colours[0] {
		t.Error("a change to the handed colours reached the set")
	}
}

// Anti: every key of a sward is refused, with the reason, where it is
// left out when it must be said, said in the wrong unit or kind, or out
// of its bounds; and a key a sward does not take is refused by name.
func TestCoverSwardRefusesWhatCannotBeRead(t *testing.T) {
	for name, edit := range map[string]struct{ from, to, want string }{
		"no height": {"            height: {value: 0.08, unit: m}\n", "",
			"this has no height"},
		"height in feet": {"{value: 0.08, unit: m}", "{value: 0.08, " +
			"unit: ft}", "unit takes"},
		"height of none": {"{value: 0.08, unit: m}", "{value: 0, unit: m}",
			"value takes a number"},
		"height past two metres": {"{value: 0.08, unit: m}",
			"{value: 3, unit: m}", "value takes a number"},
		"spread of a whole": {"spread: 0.4", "spread: 1", "spread takes"},
		"spread under none": {"spread: 0.4", "spread: -0.1",
			"spread takes"},
		"no width": {"            width: {value: 0.003, unit: m}\n", "",
			"this has no width"},
		"width of a hand": {"{value: 0.003, unit: m}",
			"{value: 0.1, unit: m}", "value takes a number"},
		"no density": {"            density: 6000\n", "",
			"this has no density"},
		"density of none":  {"density: 6000", "density: 0", "density takes"},
		"density past all": {"density: 6000", "density: 50000", "density"},
		"bend past whole":  {"bend: 0.5", "bend: 1.5", "bend takes"},
		"no colours": {"            colours: [[0.1, 0.18, 0.04], " +
			"[0.13, 0.21, 0.06]]\n", "", "this has no colours"},
		"colours empty": {"[[0.1, 0.18, 0.04], [0.13, 0.21, 0.06]]", "[]",
			"list of one to"},
		"colours a word": {"[[0.1, 0.18, 0.04], [0.13, 0.21, 0.06]]",
			"green", "list of one to"},
		"colour of two numbers": {"[0.13, 0.21, 0.06]", "[0.13, 0.21]",
			"three numbers"},
		"colour past one": {"[0.13, 0.21, 0.06]", "[0.13, 1.21, 0.06]",
			"colours takes a number"},
		"dry without straw": {"{share: 0.1, reflectance: [0.3, 0.27, " +
			"0.15]}", "{share: 0.1}", "this has no reflectance"},
		"dry past whole": {"{share: 0.1,", "{share: 2,", "share takes"},
		"tussocks without height": {"{share: 0.02, height: {value: 0.25, " +
			"unit: m}}", "{share: 0.02}", "this has no height"},
		"tussocks without share": {"{share: 0.02, height:", "{height:",
			"this has no share"},
		"no near": {"            near: {value: 20, unit: m}\n", "",
			"this has no near"},
		"near past sixty": {"{value: 20, unit: m}", "{value: 90, unit: m}",
			"value takes a number"},
		"near in degrees": {"{value: 20, unit: m}",
			"{value: 20, unit: deg}", "unit takes"},
		"seed of a part":  {"seed: 9", "seed: 9.5", "whole number"},
		"seed under none": {"seed: 9", "seed: -1", "seed takes"},
		"a key it does not take": {"seed: 9", "seed: 9\n            " +
			"length: 3", "length"},
		"sward a word": {swardSaid, "          sward: lawn\n",
			"keys under it"},
		"a ninth colour": {"[[0.1, 0.18, 0.04], [0.13, 0.21, 0.06]]",
			"[[0.1, 0.1, 0.1], [0.1, 0.1, 0.1], [0.1, 0.1, 0.1], " +
				"[0.1, 0.1, 0.1], [0.1, 0.1, 0.1], [0.1, 0.1, 0.1], " +
				"[0.1, 0.1, 0.1], [0.1, 0.1, 0.1], [0.1, 0.1, 0.1]]",
			"list of one to 8"},
		"dry without share": {"{share: 0.1, reflectance:", "{reflectance:",
			"this has no share"},
		"straw past one": {"reflectance: [0.3, 0.27, 0.15]",
			"reflectance: [0.3, 1.27, 0.15]", "reflectance takes a number"},
		"tussocks past whole": {"{share: 0.02, height:", "{share: 1.5, " +
			"height:", "share takes"},
		"tussock height in feet": {"height: {value: 0.25, unit: m}}",
			"height: {value: 0.25, unit: ft}}", "unit takes"},
		"tussock height past two metres": {"height: {value: 0.25, unit: m}}",
			"height: {value: 2.5, unit: m}}", "value takes a number"},
		"past the most tufts": {"density: 6000", "density: 40000",
			"past the most"},
	} {
		if !strings.Contains(swardShore, edit.from) {
			t.Fatalf("%s: the sward has no %q to change", name, edit.from)
		}
		_, _, err := readSward(t, strings.Replace(swardShore, edit.from,
			edit.to, 1))
		mustHold(t, name, err, edit.want)
	}
}
