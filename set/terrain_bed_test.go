package set_test

import "testing"

// bedSaid is a terrain's bed: a shelf falling at 0.05 from the shore to
// thirty metres under its sea.
const bedSaid = "    bed: {depth: {value: 30, unit: m}, slope: 0.05}\n"

// A terrain that says its sea and its bed gives both.
func TestTerrainSaysItsBed(t *testing.T) {
	made, err := legacyLaser(t, byMetres, byMetres+seaSaid+bedSaid)
	if err != nil {
		t.Fatal(err)
	}
	ground, _ := made.Ground()
	depth, slope, said := ground.Bed()
	if !said || depth != 30 || slope != 0.05 { // picked: what bedSaid says
		t.Errorf("bed %v at %v, said %v, want 30 at 0.05", depth, slope,
			said)
	}
}

// Anti: a terrain that says no bed says none.
func TestTerrainWithoutABedSaysNone(t *testing.T) {
	made, err := legacyLaser(t, byMetres, byMetres+seaSaid)
	if err != nil {
		t.Fatal(err)
	}
	ground, _ := made.Ground()
	if depth, slope, said := ground.Bed(); said || depth != 0 || slope != 0 {
		t.Errorf("bed %v at %v, said %v, want none", depth, slope, said)
	}
}

// Anti: a bed with no sea to lay it under is refused, and so is a bed of
// no depth, a shelf of no slope, and a bed that leaves either out.
func TestTerrainRefusesABedItCannotLay(t *testing.T) {
	for name, edit := range map[string]struct{ lines, want string }{
		"no sea": {bedSaid, "says its bed and no sea"},
		"no depth": {seaSaid + "    bed: {depth: {value: 0, unit: m}, " +
			"slope: 0.05}\n", "bed of 0 m lays the drowned ground"},
		"no slope": {seaSaid + "    bed: {depth: {value: 30, unit: m}, " +
			"slope: 0}\n", "a slope of 0 never leaves the sea's level"},
		"slope left out": {seaSaid +
			"    bed: {depth: {value: 30, unit: m}}\n", "slope"},
		"depth left out": {seaSaid + "    bed: {slope: 0.05}\n", "depth"},
	} {
		_, err := legacyLaser(t, byMetres, byMetres+edit.lines)
		mustHold(t, name, err, edit.want)
	}
}
