package door

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// demoUsage is the exit number Puzzlemouth gives a call that is badly
// formed, as an unknown flag is. Defined by Puzzlemouth.
const demoUsage = 2

// demoRun runs slayer demo with the words given, in an environment that
// names nothing, and so draws nothing outside what the call says.
func demoRun(args ...string) ran {
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: "/"})
	return running(Tool(env), append([]string{"demo"}, args...)...)
}

// slayer demo --help shows the verb's help. Puzzlemouth keeps the
// verb's page for its documents and does not print it here, so the help
// line is what is held.
func TestDemoHelpIsShown(t *testing.T) {
	got := demoRun("--help")
	if got.code != nothing || !strings.Contains(got.said,
		"slayer demo [ARGS]: list and draw smokes and named demos") {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said,
			got.wrongSaid)
	}
}

// slayer demo list names the smokes and every shipped demo.
func TestDemoListNamesTheSmokesAndEveryShippedDemo(t *testing.T) {
	got := demoRun("list")
	if got.code != nothing {
		t.Fatal(got.said, got.wrongSaid)
	}
	for _, name := range []string{"orbital:", "ring:", "hillside:",
		"moonrise:", "camera:", "1:", "38:", "SLAYER_MARBLE"} {
		if !strings.Contains(got.said, name) {
			t.Fatalf("catalogue omitted %s", name)
		}
	}
}

// slayer demo show says what it would draw with --dry-run, and a
// refusal creates no output.
func TestDemoDryRunsAndRefusalsCreateNoOutput(t *testing.T) {
	for _, args := range [][]string{
		{"show", "1", "--dry-run"}, {"show", "orbital", "--dry-run"},
		{"show", "camera", "--dry-run"},
		{"show", "1", "--width", "3840", "--height", "2160", "--dry-run"},
		{"show"}, {"show", "1", "extra"},
		{"show", "1", "--width", "3841"}, {"show", "1", "--height", "0"},
		{"show", "1", "--height", "2161"}, {"show", "1", "--rays", "0"},
		{"show", "1", "--rays", "5"}, {"show", "1", "--width", "thing"},
		{"show", "no-such-demo"}, {"show", "99999"},
		{"show", "1", "--width", "-1"}, {"show", "1", "--cells", "0x0"},
		{"show", "orbital", "--width", "0"}, {"show", "38"},
	} {
		directory := filepath.Join(t.TempDir(), "output")
		args = append(args, "--out", directory)
		got := demoRun(args...)
		dry := strings.Contains(strings.Join(args, " "), "--dry-run")
		if dry && got.code != nothing || !dry && got.code == nothing {
			t.Fatalf("%v: %d %s %s", args, got.code, got.said,
				got.wrongSaid)
		}
		if _, err := os.Stat(directory); !os.IsNotExist(err) {
			t.Fatalf("%v created output", args)
		}
	}
	got := demoRun("show", "1", "--out", "")
	if got.code == nothing ||
		!strings.Contains(got.wrongSaid, "out needs a directory") {
		t.Fatal("empty output directory was not refused", got.code,
			got.wrongSaid)
	}
	got = demoRun("show", "1", "--unknown")
	if got.code != demoUsage ||
		!strings.Contains(got.wrongSaid, "unknown flag") {
		t.Fatal(got.code, got.wrongSaid)
	}
}

// the word show is reached: it says the smoke it would draw.
func TestDemoShowIsReached(t *testing.T) {
	got := demoRun("show", "1", "--dry-run", "--out", "here")
	if got.code != nothing || !strings.Contains(got.said,
		"would draw smoke 1, a ball on a floor -> here") {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said,
			got.wrongSaid)
	}
}

// the anti-test: a call with no word, or one demo does not take, is
// refused and says the words; list takes no argument and no flag of
// show's, and says nothing.
// anti-test of TestDemoListNamesTheSmokesAndEveryShippedDemo
func TestDemoRefusesWhatIsNotAWordOfDemo(t *testing.T) {
	for _, each := range []struct {
		args []string
		said string
	}{
		{nil, "no word given; the words are list, show"},
		{[]string{"draw"}, "draw is not a word of demo; the words are " +
			"list, show"},
		{[]string{"list", "orbital"}, "list takes no arguments"},
		{[]string{"list", "--width", "8"},
			"list takes no flags; --width belongs to show"},
	} {
		got := demoRun(each.args...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, "slayer demo: "+each.said) {
			t.Errorf("%q: exit %d, said %q, wrong %q", each.args,
				got.code, got.said, got.wrongSaid)
		}
	}
}

// the preview budget refuses before even a dry run, and creates no
// output.
func TestDemoPreviewBudgetRefusesBeforeEvenADryRun(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "output")
	got := demoRun("show", "1", "--width", "3840", "--height", "2160",
		"--rays", "2", "--dry-run", "--out", directory)
	if got.code == nothing ||
		!strings.Contains(got.wrongSaid, "sample budget") {
		t.Fatal("oversized preview was not explained", got.code,
			got.wrongSaid)
	}
	if _, err := os.Stat(directory); !os.IsNotExist(err) {
		t.Fatal("budget refusal created output", err)
	}
}

// an unknown selector is refused with a reason, pointing at slayer demo
// list.
func TestDemoUnknownSelectorsExplainTheRefusal(t *testing.T) {
	for _, sample := range []struct{ selector, reason string }{
		{"99999", "no smoke 99999; use slayer demo list"},
		{"no-such-demo", "no demo \"no-such-demo\"; use slayer demo list"},
	} {
		got := demoRun("show", sample.selector, "--dry-run")
		if got.code == nothing ||
			!strings.Contains(got.wrongSaid, sample.reason) {
			t.Fatal("selector refusal was not explained", got.code,
				got.wrongSaid)
		}
	}
}

func Example_demo() {
	got := demoRun("show", "1", "--dry-run")
	fmt.Println(got.code, strings.Contains(got.said, "would draw smoke 1"))
	// Output: 0 true
}

func Example_demoList() {
	got := demoRun("list")
	fmt.Println(got.code, strings.Contains(got.said, "orbital:"))
	// Output: 0 true
}
