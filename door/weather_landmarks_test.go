package door

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// flowingSet is a set in the tree with a flowing body, a weather and a
// disc and a second camera.
const flowingSet = "../doc/examples/flowing-giant/landmark-views.yaml"

// slayer weather-landmarks --help shows the verb's help. Puzzlemouth
// keeps the verb's page for its documents and does not print it here,
// so the help line is what is held.
func TestWeatherLandmarksHelpIsShown(t *testing.T) {
	env, _ := cacheEnv(t)
	got := running(Tool(env), "weather-landmarks", "--help")
	if got.code != nothing || !strings.Contains(got.said,
		"slayer weather-landmarks [ARGS]: select weather features for a "+
			"camera comparison") {
		t.Fatalf("exit %d, said %s, wrong %s", got.code, got.said,
			got.wrongSaid)
	}
}

// a set whose weather was never kept is read as far as the cache, and
// refused there by name, with nothing said.
func TestWeatherLandmarksReachesTheKeptCheckpoint(t *testing.T) {
	env, _ := cacheEnv(t)
	t.Setenv("SLAYER_CACHE", t.TempDir())
	got := running(Tool(env), "weather-landmarks", flowingSet)
	if got.code == nothing || got.said != "" || !strings.Contains(
		got.wrongSaid, "scan: kept GPU checkpoint") {
		t.Fatalf("exit %d, said %q, wrong %q", got.code, got.said,
			got.wrongSaid)
	}
}

// the anti-test: a call with no set, two sets, or a set with no flowing
// body is refused by name, and says nothing.
// anti-test of TestWeatherLandmarksReachesTheKeptCheckpoint
func TestWeatherLandmarksRefusesWhatIsNotOneFlowingSet(t *testing.T) {
	env, _ := cacheEnv(t)
	for _, args := range [][]string{
		{"weather-landmarks"},
		{"weather-landmarks", flowingSet, flowingSet},
		{"weather-landmarks", binarySet},
	} {
		got := running(Tool(env), args...)
		if got.code == nothing || got.said != "" || !strings.Contains(
			got.wrongSaid, "scan: ") {
			t.Errorf("%q: exit %d, said %q, wrong %q", args, got.code,
				got.said, got.wrongSaid)
		}
	}
}

func Example_weatherLandmarks() {
	env, _ := NewEnv(Given{Context: context.Background(),
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now, Directory: "/"})
	got := running(Tool(env), "weather-landmarks")
	fmt.Println(got.code != nothing, got.wrongSaid)
	// Output: true slayer weather-landmarks: scan: say one SET
}
