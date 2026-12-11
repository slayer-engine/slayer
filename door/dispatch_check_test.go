package door

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

// dispatchTool is the slayer tool with no settings file of its own, so
// dispatch-check uses the default tiers.
func dispatchTool(t *testing.T) (run func(args ...string) (string, int)) {
	t.Helper()
	t.Setenv("SLAYER_CONFIG", t.TempDir()+"/none")
	here, _ := os.Getwd()
	env, err := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         noon, Directory: here})
	if err != nil {
		t.Fatal(err)
	}
	return func(args ...string) (string, int) {
		var out bytes.Buffer
		code := Tool(env).Run(args, &out, &out)
		return out.String(), code
	}
}

func TestDispatchCheckSaysEachCaseAndEachTier(t *testing.T) {
	run := dispatchTool(t)
	said, code := run("dispatch-check", "--scene",
		"dispatch/testdata/scene.yaml",
		"dispatch/testdata/cases.json")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, said)
	}
	for _, want := range []string{"portrait", "tier=small",
		"add-a-cube", "tier=large", "4 cases",
		"middle   (no model)"} {
		if !strings.Contains(said, want) {
			t.Errorf("the report does not hold %q:\n%s", want, said)
		}
	}
}

// anti-test of TestDispatchCheckSaysEachCaseAndEachTier
func TestDispatchCheckFailsWhenACaseMissesTheExpectedTier(t *testing.T) {
	run := dispatchTool(t)
	said, code := run("dispatch-check", "--expect", "small", "--scene",
		"dispatch/testdata/scene.yaml",
		"dispatch/testdata/cases.json")
	if code == 0 || !strings.Contains(said, "MISSED, wanted small") {
		t.Errorf("exit %d for cases that missed: %s", code, said)
	}
}

// anti-test of TestDispatchCheckSaysEachCaseAndEachTier
func TestDispatchCheckWantsCases(t *testing.T) {
	run := dispatchTool(t)
	if said, code := run("dispatch-check"); code == 0 {
		t.Errorf("no cases file was accepted: %s", said)
	}
	if said, code := run("dispatch-check",
		"dispatch/testdata/missing.json"); code == 0 {
		t.Errorf("a cases file that is not there was accepted: %s", said)
	}
}

// dispatch-check's example: the cases of the dispatcher's own testdata.
func Example_dispatchCheck() {
	held, had := os.LookupEnv("SLAYER_CONFIG")
	os.Setenv("SLAYER_CONFIG", filepath.Join(os.TempDir(), "no-slayer-config"))
	defer func() {
		if had {
			os.Setenv("SLAYER_CONFIG", held)
		} else {
			os.Unsetenv("SLAYER_CONFIG")
		}
	}()
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         noon, Directory: here})
	Tool(env).Run([]string{"dispatch-check", "--scene",
		"dispatch/testdata/scene.yaml",
		"dispatch/testdata/cases.json"}, os.Stdout, os.Stdout)
	// Output:
	// portrait                           film        expected=film        quantities=3 directions=0 objects=0 back=false score=4   tier=small
	// west-down                          film        expected=film+camera quantities=5 directions=2 objects=1 back=false score=10  tier=small
	// add-a-cube                         compose     quantities=0 directions=1 objects=1 back=false score=9   tier=large
	// move-it-again                      object-move quantities=1 directions=0 objects=0 back=true  score=6   tier=middle answered=large
	//
	// 4 cases
	// small    ollama/qwen3:0.6b from 0: 2 cases wanted, scores 4 to 10
	// middle   (no model) from 12: 1 cases wanted, scores 6 to 6
	// large    bonsai/Ternary-Bonsai-27B-Abliterated-LowDeg-Q2_0.gguf from 24: 1 cases wanted, scores 9 to 9
	// kind agrees with the expected edit: 2 of 2 cases that carry one
}

func TestDispatchSourceWithholdsPartialRead(t *testing.T) {
	failure := errors.New("input interrupted")
	input := io.MultiReader(strings.NewReader("partial case"), iotest.ErrReader(failure))
	source, err := sourceOf("-", input)
	if source != nil || !errors.Is(err, failure) {
		t.Fatalf("source = %v, error = %v; want no source and %v", source, err, failure)
	}
}
