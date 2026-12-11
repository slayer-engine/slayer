package dispatch

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/slayerconfig"
)

// noon is a clock that always says the same time.
func noon() time.Time {
	return time.Date(2026, time.March, 4, 12, 0, 0, 0, time.UTC)
}

// logged is the lines of a log file, each as the fields it holds.
func logged(t *testing.T, path string) []map[string]any {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var lines []map[string]any
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var fields map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &fields); err != nil {
			t.Fatalf("a line of the log is not JSON: %v", err)
		}
		lines = append(lines, fields)
	}
	return lines
}

// loggingDispatcher is a dispatcher with the default words and tiers
// whose log is a file in a folder of the test's own.
func loggingDispatcher(t *testing.T) (Dispatcher, string) {
	t.Helper()
	words, err := DefaultWords()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "deep", "decisions.jsonl")
	return Dispatcher{Words: words, Tiers: DefaultTiers(),
		Log: &Log{Path: path, Now: noon}}, path
}

func TestADecisionIsOneLineWithItsFields(t *testing.T) {
	dispatcher, path := loggingDispatcher(t)
	request := "Move the red box 2 m to the left."
	scene := Scene{Objects: []Object{{Name: "red box"}}}
	if _, err := dispatcher.Decide(request, scene, ""); err != nil {
		t.Fatal(err)
	}
	lines := logged(t, path)
	if len(lines) != 1 {
		t.Fatalf("a decision wrote %d lines", len(lines))
	}
	line := lines[0]
	features, _ := line["features"].(map[string]any)
	if line["event"] != "decision" || line["request"] != request ||
		line["wanted"] != "middle" || line["tier"] != "large" ||
		line["score"] != float64(7) ||
		line["time"] != "2026-03-04T12:00:00Z" ||
		line["escalation"] != "" || line["outcome"] != "" ||
		features["kind"] != "object-move" ||
		features["quantities"] != float64(1) ||
		features["directions"] != float64(1) ||
		features["objects"] != float64(1) || features["back"] != false {
		t.Errorf("the line is %v", line)
	}
}

func TestAnOutcomeIsOneMoreLineAndNamesTheEscalation(t *testing.T) {
	dispatcher, path := loggingDispatcher(t)
	decision, err := dispatcher.Decide("Add a lamp.", Scene{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = dispatcher.Report(decision, OutcomeMismatch); err != nil {
		t.Fatal(err)
	}
	moved := Decision{Request: "Move it.", Wanted: DefaultTiers()[0],
		Tier: DefaultTiers()[0]}
	next, found, err := dispatcher.Report(moved, OutcomeAssessRefused)
	if err != nil || !found || next.Name != "large" {
		t.Fatalf("got %q, %v, %v", next.Name, found, err)
	}
	lines := logged(t, path)
	if len(lines) != 3 {
		t.Fatalf("a decision and two outcomes wrote %d lines", len(lines))
	}
	top, up := lines[1], lines[2]
	if top["event"] != "outcome" || top["outcome"] != "edit-mismatch" ||
		top["escalation"] != "" || top["tier"] != "large" {
		t.Errorf("the top tier's outcome line is %v", top)
	}
	if up["outcome"] != "assess-refused" || up["escalation"] != "large" ||
		up["wanted"] != "small" || up["tier"] != "small" {
		t.Errorf("the escalating outcome line is %v", up)
	}
}

// anti-test of TestADecisionIsOneLineWithItsFields
func TestADispatcherWithNoLogWritesNothing(t *testing.T) {
	dispatcher, path := loggingDispatcher(t)
	dispatcher.Log = nil
	if _, err := dispatcher.Decide("Add a lamp.", Scene{}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Error("a dispatcher with no log made the log's folder")
	}
}

func TestTheLogPathIsTheSettingOrUnderTheCacheHome(t *testing.T) {
	cache := t.TempDir()
	lookup := func(name string) (string, bool) {
		return cache, name == "SLAYER_CACHE"
	}
	got, err := LogPath(slayerconfig.Settings{}, lookup)
	want := filepath.Join(cache, "dispatch", "decisions.jsonl")
	if err != nil || got != want {
		t.Errorf("the default log is %q, %v, not %q", got, err, want)
	}
	named := filepath.Join(t.TempDir(), "mine.jsonl")
	got, err = LogPath(slayerconfig.Settings{DispatchLog: named}, lookup)
	if err != nil || got != named {
		t.Errorf("the named log is %q, %v, not %q", got, err, named)
	}
}

// anti-test of TestTheLogPathIsTheSettingOrUnderTheCacheHome
func TestTheLogPathIsRefusedWhereNothingSaysWhere(t *testing.T) {
	none := func(string) (string, bool) { return "", false }
	if _, err := LogPath(slayerconfig.Settings{}, none); err == nil ||
		!strings.Contains(err.Error(), "SLAYER_CACHE") {
		t.Errorf("no setting and no cache home gave %v", err)
	}
	relative := slayerconfig.Settings{DispatchLog: "decisions.jsonl"}
	if _, err := LogPath(relative, none); err == nil {
		t.Error("a relative log path was accepted")
	}
}
