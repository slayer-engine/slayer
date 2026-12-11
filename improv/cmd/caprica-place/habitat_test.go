package main

import (
	"slices"
	"testing"
)

func TestHabitatChecksTheShallowTileAcrossAFootprint(t *testing.T) {
	// The centre is over 13 m of water. The footprint also reaches a
	// neighbouring 9 m tile, where an 8 m centre has no clearance below it.
	site := habitatSite{East: 0, North: 5, Depth: 8}
	site.check(nil)
	if site.Shallowest == nil || *site.Shallowest != 9 ||
		!slices.Equal(site.Reasons, []string{"floor_clearance"}) {
		t.Fatalf("site did not use the neighbouring tile: %+v", site)
	}
}
