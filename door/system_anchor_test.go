package door

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// binarySet is a set in the tree with a binary in its world.
const binarySet = "../doc/examples/system-book/binary-overhead-v1.yaml"

// noBinarySet is a set in the tree whose world has no binary.
const noBinarySet = "../doc/examples/flowing-giant/landmark-views.yaml"

// slayer system-anchor --help shows the verb's help. Puzzlemouth keeps
// the verb's page for its documents and does not print it here, so the
// help line is what is held.
func TestSystemAnchorHelpIsShown(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "system-anchor", "--help")
	if got.code != nothing || !strings.Contains(got.said,
		"slayer system-anchor [ARGS]: report a binary's still positions") {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said,
			got.wrongSaid)
	}
}

// slayer system-anchor SET reports the binary's positions and writes
// nothing.
func TestSystemAnchorReportsTheBinary(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "system-anchor", binarySet)
	for _, want := range []string{"primary_world=", "companion_world=",
		"primary_luminosity_solar="} {
		if got.code != nothing || !strings.Contains(got.said, want) {
			t.Fatalf("no %s: exit %d, said %s, wrong %s", want,
				got.code, got.said, got.wrongSaid)
		}
	}
}

// the anti-test: a call with no set, two sets, or a set with no binary
// is refused by name, and says nothing.
// anti-test of TestSystemAnchorReportsTheBinary
func TestSystemAnchorRefusesWhatIsNotOneBinarySet(t *testing.T) {
	env, _ := cacheEnv(t)
	for _, each := range []struct {
		args []string
		said string
	}{
		{[]string{"system-anchor"}, "system-anchor: say one SET"},
		{[]string{"system-anchor", binarySet, binarySet},
			"system-anchor: say one SET"},
		{[]string{"system-anchor", noBinarySet},
			"system-anchor: needs a world with a binary"},
	} {
		got := running(Tool(env), each.args...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, each.said) {
			t.Errorf("%q: exit %d, said %q, wrong %q", each.args,
				got.code, got.said, got.wrongSaid)
		}
	}
}

func Example_systemAnchor() {
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: "/"})
	got := running(Tool(env), "system-anchor", binarySet)
	fmt.Println(got.code == nothing,
		strings.HasPrefix(got.said, "primary_world="))
	// Output: true true
}
