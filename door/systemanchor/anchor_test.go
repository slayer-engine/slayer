package systemanchor

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// binarySet is a set in the tree with a binary in its world.
const binarySet = "../../doc/examples/system-book/binary-overhead-v1.yaml"

// Locate writes the primary, the companion and the luminosity, in that
// order.
func TestLocateWritesThePositionsInOrder(t *testing.T) {
	var out bytes.Buffer
	if err := Locate(binarySet, &out); err != nil {
		t.Fatal(err)
	}
	last := -1
	for _, name := range []string{"primary_world=", "companion_world=",
		"primary_luminosity_solar="} {
		at := strings.Index(out.String(), name)
		if at <= last {
			t.Fatalf("%s is not after the one before it: %q", name,
				out.String())
		}
		last = at
	}
}

// the anti-test: a file that is not there is refused, and nothing is
// written.
// anti-test of TestLocateWritesThePositionsInOrder
func TestLocateRefusesAMissingFile(t *testing.T) {
	var out bytes.Buffer
	missing := filepath.Join(t.TempDir(), "none.yaml")
	if err := Locate(missing, &out); err == nil || out.Len() != 0 {
		t.Fatalf("a missing set gave %v and wrote %q", err, out.String())
	}
}
