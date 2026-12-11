//go:build draw

package session

import (
	"os"
	"strings"
	"testing"
)

// melancholiaFires is how many fires Melancholia burns: the bonfire, four
// named trees, and ten trees of the east rim. Counted by hand from the set.
const melancholiaFires = 15

// retainedFireState stages a set once and reports the total and retained
// fire counts and any refusal to animate it.
func retainedFireState(t *testing.T, path string) (int, int, string) {
	t.Helper()
	given := mustParse(t)
	given.set = path
	_, made, prepared, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.live == nil {
		t.Fatal("fire fixture staged with no retained scene")
	}
	defer prepared.live.closeBeds()
	return made.burning, len(prepared.live.fires), prepared.live.unsupported
}

// TestMelancholiaFireIsRecipesOnly verifies its fifteen retained recipe
// fires and their suitability for sequences.
func TestMelancholiaFireIsRecipesOnly(t *testing.T) {
	if os.Getenv("SLAYER_SHELF") == "" || testing.Short() {
		t.Skip("no shelf named by SLAYER_SHELF, or short")
	}
	const path = "../sets/melancholia.yaml"
	burning, fires, why := retainedFireState(t, path)
	if burning != melancholiaFires || fires != burning || why != "" {
		t.Fatalf("Melancholia has %d fires and retains %d, refused for %q; want %d retained fires",
			burning, fires, why, melancholiaFires)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "alight:") {
		t.Fatal("Melancholia's set says alight: use a fire recipe")
	}
}

// TestLegacyAlightTreeIsRefusedForSequence checks the legacy tree
// separately using the local terrain fixture.
func TestLegacyAlightTreeIsRefusedForSequence(t *testing.T) {
	path := onFixture(t, "", "")
	burning, fires, why := retainedFireState(t, path)
	if burning != 1 || fires != 0 || !strings.Contains(why, "use fire recipes") {
		t.Fatalf("alight tree has %d fires and retains %d, refused for %q", burning, fires, why)
	}
}
