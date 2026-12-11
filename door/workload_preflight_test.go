package door

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/slayer/render/workload"
)

// preflightIdentity is the identity the verb's tests store a peak for.
func preflightIdentity() workload.Identity {
	return workload.Identity{Source: strings.Repeat("a", 64),
		Build: strings.Repeat("b", 64), Device: strings.Repeat("c", 64),
		Render: strings.Repeat("d", 64), Probe: strings.Repeat("e", 64)}
}

// preflightFiles is a cache folder holding a peak of 120 bytes for the
// tests' identity, and the file that names the identity.
func preflightFiles(t *testing.T) (string, string) {
	t.Helper()
	cache, path := t.TempDir(), filepath.Join(t.TempDir(), "identity.json")
	raw, err := json.Marshal(preflightIdentity())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, private); err != nil {
		t.Fatal(err)
	}
	store, err := workload.Open(cache, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	physical, peak := uint64(100), uint64(120)
	err = store.Record(preflightIdentity(), []workload.Observation{{
		Run: "preflight-run", Sample: "cold", At: time.Unix(1_700_000_000, 0),
		Cache: "cold", Wall: time.Second, Physical: &physical,
		PhysicalPeak: &peak}})
	if err != nil {
		t.Fatal(err)
	}
	return cache, path
}

// preflightWords is the verb's words, with the seven flags: the two
// files and the host's five numbers, 1000 bytes of memory and 500 in
// use, two more processes of eight frames, and 50 of headroom.
func preflightWords(cache, path string) []string {
	return []string{"workload-preflight", "--cache-home", cache,
		"--identity-file", path, "--capacity-bytes", "1000",
		"--current-use-bytes", "500", "--processes", "2",
		"--frames-per-process", "8", "--headroom-bytes", "50"}
}

// TestWorkloadPreflightHelpShowsTheVerb checks that the verb's help has
// its line and every one of its flags, and that its page, which the
// help does not print, is the verb's own.
func TestWorkloadPreflightHelpShowsTheVerb(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "workload-preflight", "--help")
	if got.code != nothing {
		t.Fatalf("--help gave %d: %s", got.code, got.wrongSaid)
	}
	if !strings.HasPrefix(workloadPreflightHelp, "# workload-preflight\n") {
		t.Errorf("the page is not the verb's: %q", workloadPreflightHelp)
	}
	for _, each := range []string{"slayer workload-preflight",
		"evidence-based memory preflight advice", preflightCacheFlag,
		preflightIdentityFlag, preflightCapacityFlag, preflightUseFlag,
		preflightProcessesFlag, preflightFramesFlag,
		preflightHeadroomFlag} {
		if !strings.Contains(got.said, each) {
			t.Errorf("the help does not say %q: %s", each, got.said)
		}
	}
}

// TestWorkloadPreflightComparesAStoredPeak checks that the verb reaches
// the stored peak and the host numbers: 500 in use, two more
// processes of 120 each and 50 of headroom make 790 of 1000.
func TestWorkloadPreflightComparesAStoredPeak(t *testing.T) {
	cache, path := preflightFiles(t)
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), preflightWords(cache, path)...)
	if got.code != nothing {
		t.Fatalf("exit %d: %s", got.code, got.wrongSaid)
	}
	var report workload.EstimateReport
	if err := json.Unmarshal([]byte(got.said), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != workload.EstimateWithinCapacity ||
		report.RequiredBytes == nil || *report.RequiredBytes != 790 ||
		report.AdditionalProcesses != 2 || report.FramesPerProcess != 8 {
		t.Fatalf("report = %+v", report)
	}
}

// TestWorkloadPreflightWithNoStoredPeakStaysUnknown checks that an
// identity with nothing stored gives no number and a clean exit.
// anti-test of TestWorkloadPreflightComparesAStoredPeak
func TestWorkloadPreflightWithNoStoredPeakStaysUnknown(t *testing.T) {
	_, path := preflightFiles(t)
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), preflightWords(t.TempDir(), path)...)
	if got.code != nothing {
		t.Fatalf("exit %d: %s", got.code, got.wrongSaid)
	}
	var report workload.EstimateReport
	if err := json.Unmarshal([]byte(got.said), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != workload.EstimateUnknown ||
		report.RequiredBytes != nil {
		t.Fatalf("nothing was stored and the report gave %+v", report)
	}
}

// TestWorkloadPreflightRefusesWhatIsNotAskedRight checks that a missing
// flag, a flag that is not a number and an extra word are each refused
// by name, and that nothing is written.
// anti-test of TestWorkloadPreflightComparesAStoredPeak
func TestWorkloadPreflightRefusesWhatIsNotAskedRight(t *testing.T) {
	cache, path := preflightFiles(t)
	env := envIn(t, context.Background(), t.TempDir())
	good := preflightWords(cache, path)
	notANumber := append([]string{}, good...)
	notANumber[len(notANumber)-1] = "not-an-integer"
	for _, each := range []struct {
		words []string
		said  string
	}{
		{good[:len(good)-2], "--headroom-bytes is required"},
		{notANumber, "unsigned integer"},
		{append(append([]string{}, good...), "extra"),
			"takes no positional arguments"},
	} {
		got := running(Tool(env), each.words...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, each.said) {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words,
				got.code, got.said, got.wrongSaid)
		}
	}
}

func Example_workloadPreflight() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now})
	got := running(Tool(env), "workload-preflight")
	fmt.Println(got.code != nothing,
		strings.Contains(got.wrongSaid, "--capacity-bytes is required"))
	// Output: true true
}
