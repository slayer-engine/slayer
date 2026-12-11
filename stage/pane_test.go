package stage_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

// A clear material that says it is a pane is staged as a pane, and the
// anti-test, one that says it is not is staged as no pane.
func TestAClearPaneIsStagedAsAPane(t *testing.T) {
	raw, err := os.ReadFile("../set/testdata/built.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, pane := range []bool{true, false} {
		source := strings.Replace(string(raw),
			"      grass:\n"+
				"        colour: {srgb_linear: [0.05, 0.06, 0.04]}\n"+
				"        source: eye\n",
			"      grass:\n"+
				fmt.Sprintf("        clear: {through: 1, index: 1.52, "+
					"gloss: 1, pane: %t}\n", pane)+
				"        source: eye\n", 1)
		read, err := set.Read("pane-world.yaml", []byte(source))
		if err != nil {
			t.Fatal(err)
		}
		said, _ := read.World()
		world, err := stage.World(said)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, each := range world.Things {
			if each.Material != nil && each.Material.Name == "grass" {
				found = true
				if each.Material.Pane != pane {
					t.Errorf("a material saying pane %t is staged as pane %t",
						pane, each.Material.Pane)
				}
			}
		}
		if !found {
			t.Fatal("the staged world has no thing wearing the clear material")
		}
	}
}
