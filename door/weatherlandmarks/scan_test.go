package weatherlandmarks

import (
	"bytes"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
)

// flowingSet is a set in the tree with a flowing body, a weather and a
// disc and a second camera.
const flowingSet = "../../doc/examples/flowing-giant/landmark-views.yaml"

// scanned runs Scan as a verb of a small tool, on the arguments given.
func scanned(args ...string) (code int, said, wrongSaid string) {
	made := pzm.New("weatherlandmarks", "test the scan", pzm.Build(""),
		pzm.Built(""), pzm.Who(""), pzm.Sessions(""))
	facts := verb.NewFacts(verb.WritesNothing, verb.LeavesAlone,
		verb.ThisMachine, verb.NoOne, verb.FullCPU)
	made.Verb("scan", verb.NoShort, "scan a set", "# scan\n\nscan SET\n",
		"Example_scan", facts, Scan)
	var out, wrong bytes.Buffer
	code = made.Run(append([]string{"scan"}, args...), &out, &wrong)
	return code, out.String(), wrong.String()
}

// a set whose weather was never kept is read as far as the cache and
// refused there, and nothing is written.
func TestScanRefusesAWeatherNeverKept(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	code, said, wrong := scanned(flowingSet)
	if code == 0 || said != "" || !strings.Contains(wrong,
		"scan: kept GPU checkpoint") {
		t.Fatalf("exit %d, said %q, wrong %q", code, said, wrong)
	}
}

// the anti-test: no set, two sets and a set that is not there are
// refused, and nothing is written.
// anti-test of TestScanRefusesAWeatherNeverKept
func TestScanRefusesWhatIsNotOneSet(t *testing.T) {
	for _, args := range [][]string{{}, {flowingSet, flowingSet},
		{t.TempDir() + "/none.yaml"}} {
		code, said, wrong := scanned(args...)
		if code == 0 || said != "" || wrong == "" {
			t.Errorf("%q: exit %d, said %q, wrong %q", args, code, said,
				wrong)
		}
	}
}
