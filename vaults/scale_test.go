package vaults_test

import (
	"slices"
	"testing"

	"github.com/slayer-engine/slayer/vaults"
)

func TestScaleLadder(t *testing.T) {
	want := []vaults.Scale{
		"universe", "supercluster", "local-cluster", "galaxy",
		"stellar-neighborhood", "locally-bound-system", "planetary-body",
		"terrestrial", "locale", "parque", "sitcom", "ronin",
	}
	got := vaults.ScaleLadder()
	if !slices.Equal(got, want) {
		t.Fatalf("scale ladder got %v, want %v", got, want)
	}
	for index, scale := range got {
		if rank, ok := scale.Rank(); !ok || rank != index {
			t.Errorf("rank(%q) got %d, %t, want %d, true", scale, rank, ok, index)
		}
	}
	got[0] = ""
	if !slices.Equal(vaults.ScaleLadder(), want) {
		t.Fatal("editing the returned slice changed the ladder")
	}
	if vaults.Scale("").Valid() || vaults.Scale("moon").Valid() {
		t.Fatal("accepted an unspecified or unknown tier")
	}
}
