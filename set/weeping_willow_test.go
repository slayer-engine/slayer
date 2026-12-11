package set

import "testing"

// The weeping willow is a species of the seasonal family's book, so a set
// places it through a plant recipe at every season and leaf stage it
// says; it is not a kind of the manufactory, so a set that places it by
// kind is refused.
func TestAWeepingWillowIsPlacedByItsSpecies(t *testing.T) {
	willow := ConstructorOf("salix-sepulcralis")
	if willow.block != "plant" || willow.family != "seasonal" {
		t.Fatalf("the willow is %q %q", willow.block, willow.family)
	}
	for _, season := range []string{"leaf-out", "summer", "autumn",
		"winter"} {
		text, made, err := willow.Place("31", []Option{{"season", season}})
		if err != nil {
			t.Errorf("in %s: %v\n%s", season, err, text)
			continue
		}
		recipe, found := made.Recipe("salix-sepulcralis")
		if !found || recipe.PlantSpecies() != "salix-sepulcralis" {
			t.Errorf("in %s the set has no willow recipe", season)
		}
	}
	byKind := Constructor{Kind: "salix-sepulcralis"}
	if _, _, err := byKind.Place("31", nil); err == nil {
		t.Error("a willow placed by kind was read")
	}
}
