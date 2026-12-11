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

// savedManifest is a census of one case that was never run.
const savedManifest = `{"version":1,"identity":{"executable_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"options":{"scene_selection":"all","mode_selection":"all","width":1,"height":1,"times_ns":[0]},"cases":[{"scene":1,"samples_per_side":1,"mode":{"name":"cpu","fidelity":"reference","definition":"CPU visible-light reference"},"status":"not-run"}]}`

// savedCensus is a folder holding a census manifest.
func savedCensus(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(path, []byte(savedManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestLightingCensusPrintsAMissingReferenceAsData checks that a case
// with no frames is printed as missing, not dropped.
func TestLightingCensusPrintsAMissingReferenceAsData(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "lighting-census", "--root", savedCensus(t),
		"--reference", "cpu")
	if got.code != nothing || !strings.Contains(got.said, `"status": "missing"`) {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said, got.wrongSaid)
	}
}

// TestLightingCensusDefaultsToTheCPUReference checks that a call with
// no --reference compares against the cpu mode.
// anti-test of TestLightingCensusRefusesAnApproximateReference
func TestLightingCensusDefaultsToTheCPUReference(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "lighting-census", "--root", savedCensus(t))
	if got.code != nothing || !strings.Contains(got.said,
		`"reference": "`+lightingDefaultReference+`"`) {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said, got.wrongSaid)
	}
}

// TestLightingCensusRefusesAnApproximateReference checks that
// approximate lighting is not a reference.
// anti-test of TestLightingCensusPrintsAMissingReferenceAsData
func TestLightingCensusRefusesAnApproximateReference(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "lighting-census", "--root", t.TempDir(),
		"--reference", "gpu-fast-lighting")
	if got.code == nothing {
		t.Fatal("accepted approximate lighting as a reference")
	}
}

// TestLightingCensusRefusesAMissingRootAndExtraWords checks that the
// verb turns away a call with no root, extra words or an unknown flag.
// anti-test of TestLightingCensusPrintsAMissingReferenceAsData
func TestLightingCensusRefusesAMissingRootAndExtraWords(t *testing.T) {
	env, _ := cacheEnv(t)
	for _, args := range [][]string{
		{"lighting-census"},
		{"lighting-census", "--root", t.TempDir(), "extra"},
		{"lighting-census", "--unknown"},
	} {
		if got := running(Tool(env), args...); got.code == nothing {
			t.Fatalf("accepted invalid arguments %q", args)
		}
	}
}

func Example_lightingCensus() {
	home, _ := os.MkdirTemp("", "lighting-example")
	defer os.RemoveAll(home)
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(name string) (string, bool) {
			return home, name == "SLAYER_CACHE"
		}, Now: func() time.Time { return time.Now() }, Directory: home})
	got := running(Tool(env), "lighting-census")
	fmt.Println(got.code != nothing, strings.Contains(got.wrongSaid, "--root"))
	// Output: true true
}
