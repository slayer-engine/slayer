package named

import "testing"

func TestMosasaurReducedScatterKeepsPhysicalWater(t *testing.T) {
	full, fullIndex, _, err := hanaumaWater(false, false)
	if err != nil {
		t.Fatal(err)
	}
	reduced, reducedIndex, _, err := hanaumaWater(false, true)
	if err != nil {
		t.Fatal(err)
	}
	if fullIndex != reducedIndex || full.Extinction() != reduced.Extinction() ||
		full.Scattering() != reduced.Scattering() || full.Phase() != reduced.Phase() ||
		full.MaxInscatterDistanceMetres() != reduced.MaxInscatterDistanceMetres() {
		t.Fatalf("sample budget changed physical water: %v and %v", full, reduced)
	}
	if reduced.InscatterSteps() != 4 || reduced.DiffuseSkyInscatterSamples() != 2 ||
		full.InscatterSteps() != 8 || full.DiffuseSkyInscatterSamples() != 4 {
		t.Fatalf("unexpected sample budgets: %v and %v", full, reduced)
	}
}
