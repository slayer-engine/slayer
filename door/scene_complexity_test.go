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
)

// complexityRow is the parts of a scene-complexity row the tests read.
type complexityRow struct {
	Job        string `json:"job"`
	Scene      string `json:"scene"`
	Frame      int    `json:"frame"`
	FrameCount int    `json:"frame_count"`
	Error      string `json:"error"`
	Build      struct {
		Version string `json:"version"`
	} `json:"build"`
}

// smokeJob is a job file of the first smoke, drawn by the CPU.
func smokeJob(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "job.yaml")
	text := jobLine + "scene: {smoke: 1}\nrenderer: cpu\n"
	if err := os.WriteFile(path, []byte(text), private); err != nil {
		t.Fatal(err)
	}
	return path
}

// complexityRows are the rows a call wrote, one to a line.
func complexityRows(t *testing.T, said string) []complexityRow {
	t.Helper()
	var rows []complexityRow
	for _, line := range strings.Split(strings.TrimSpace(said), "\n") {
		var each complexityRow
		if err := json.Unmarshal([]byte(line), &each); err != nil {
			t.Fatalf("a row is not JSON: %q: %v", line, err)
		}
		rows = append(rows, each)
	}
	return rows
}

// TestSceneComplexityHelpShowsTheVerb checks that the verb's help has
// its line and both of its flags, and that its page, which the help
// does not print, is the verb's own.
func TestSceneComplexityHelpShowsTheVerb(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	got := running(Tool(env), "scene-complexity", "--help")
	if got.code != nothing {
		t.Fatalf("--help gave %d: %s", got.code, got.wrongSaid)
	}
	if !strings.HasPrefix(sceneComplexityHelp, "# scene-complexity\n") {
		t.Errorf("the page is not the verb's: %q", sceneComplexityHelp)
	}
	for _, each := range []string{"slayer scene-complexity",
		"constructed scene geometry without drawing",
		"--" + complexityFramesFlag, "--" + complexityAllFlag} {
		if !strings.Contains(got.said, each) {
			t.Errorf("the help does not say %q: %s", each, got.said)
		}
	}
}

// TestSceneComplexityReportsAJobsFrame checks that the verb reaches the
// report: a row for the one frame of a smoke, under the build's stamp,
// with frame 0 by default and with --all.
func TestSceneComplexityReportsAJobsFrame(t *testing.T) {
	given := Given{Context: context.Background(), Now: noon,
		Directory: t.TempDir(), Build: "v0.0.1"}
	env := envAt(t, given)
	for _, flags := range [][]string{nil, {"--all"}, {"--frames", "last"}} {
		words := append([]string{"scene-complexity", smokeJob(t)}, flags...)
		got := running(Tool(env), words...)
		if got.code != nothing {
			t.Fatalf("%q gave %d: %s", words, got.code, got.wrongSaid)
		}
		rows := complexityRows(t, got.said)
		if len(rows) != one || rows[nothing].Scene != "smoke:1" ||
			rows[nothing].FrameCount != one || rows[nothing].Error != "" ||
			rows[nothing].Build.Version != "v0.0.1" {
			t.Errorf("%q gave %+v", words, rows)
		}
	}
}

// TestSceneComplexityKeepsAFailureAsARow checks that a frame out of
// range and a job not there each leave an error row and a failed exit,
// and that the job before them is still reported.
// anti-test of TestSceneComplexityReportsAJobsFrame
func TestSceneComplexityKeepsAFailureAsARow(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	for _, words := range [][]string{
		{"scene-complexity", smokeJob(t), "--frames", "7"},
		{"scene-complexity", smokeJob(t), missing},
	} {
		got := running(Tool(env), words...)
		rows := complexityRows(t, got.said)
		last := rows[len(rows)-one]
		if got.code == nothing || last.Error == "" ||
			!strings.Contains(got.wrongSaid, "failed") {
			t.Errorf("%q gave %d, %+v, %q", words, got.code, rows,
				got.wrongSaid)
		}
	}
}

// TestSceneComplexityRefusesAskedWrong checks that no job file, and
// --all with --frames, are refused by name before any job is opened.
// anti-test of TestSceneComplexityReportsAJobsFrame
func TestSceneComplexityRefusesAskedWrong(t *testing.T) {
	env := envIn(t, context.Background(), t.TempDir())
	for _, each := range []struct {
		words []string
		said  string
	}{
		{[]string{"scene-complexity"}, "needs one or more job files"},
		{[]string{"scene-complexity", smokeJob(t), "--all", "--frames",
			"0"}, "use either --all or --frames"},
	} {
		got := running(Tool(env), each.words...)
		if got.code == nothing || got.said != "" ||
			!strings.Contains(got.wrongSaid, each.said) {
			t.Errorf("%q gave %d, said %q, wrong %q", each.words, got.code,
				got.said, got.wrongSaid)
		}
	}
}

func Example_sceneComplexity() {
	here, _ := os.Getwd()
	env, _ := NewEnv(Given{Context: context.Background(), Directory: here,
		Environment: func(string) (string, bool) { return "", false },
		Now:         time.Now})
	got := running(Tool(env), "scene-complexity")
	fmt.Println(got.code != nothing,
		strings.Contains(got.wrongSaid, "needs one or more job files"))
	// Output: true true
}
