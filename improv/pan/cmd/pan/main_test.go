package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/pzm"
)

// The measured use's film: a high definition frame over a still a third
// larger each way, at the rate films run at, over the first bars of the
// tune. Picked by the author, 2026-12-09, by what takes the processor
// time to be measured at a quarter of a core.
const (
	workloadWidth  = 1280
	workloadHeight = 720
	workloadStill  = workloadWidth * 4 / 3
	workloadRate   = 24
	workloadBars   = 1
)

// workloadScript writes a still and a script of one shot across it, a
// film of workloadBars bars of the tune, and gives the script's path.
func workloadScript(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	still := image.NewRGBA(image.Rect(0, 0, workloadStill,
		workloadStill*workloadHeight/workloadWidth))
	for y := range still.Bounds().Dy() {
		for x := range still.Bounds().Dx() {
			still.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90,
				A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, still); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "still.png"),
		encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	text := fmt.Sprintf("size: {width: %d, height: %d}\nfps: %d\n"+
		"sound: {score: \"@crypt\", voicing: \"@crypt-dmg\", "+
		"bars: [1, %d]}\nshots:\n  - {still: still.png, bars: %d, "+
		"from: [0, 0], to: [1, 1]}\n", workloadWidth, workloadHeight,
		workloadRate, workloadBars, workloadBars)
	path := filepath.Join(directory, "film.yaml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// writeWorkload is the measured use of write, the one verb declared to
// hold a core: a film of a still moved under a window, written at a
// quarter of a core, whose frame is the unit it is paced by.
func writeWorkload(t *testing.T) pzm.CPUWorkload {
	t.Helper()
	return pzm.NewCPUWorkload("write", workloadScript(t), "--out",
		filepath.Join(t.TempDir(), "film.mp4")).WithReport(os.Stderr)
}

// every verb is declared soundly, and its example holds its output;
// write, the one verb that holds a core, keeps to a quarter of one.
func TestTheExamplesHere(t *testing.T) {
	err := tool(context.Background()).Examples(os.DirFS("."),
		writeWorkload(t))
	if err != nil {
		t.Error(err)
	}
}

// write's example: one bar of crypt over one dark still, said and not
// written.
func Example_write() {
	tool(context.Background()).Run([]string{"write",
		oneBar, "--dry-run"}, os.Stdout, os.Stdout)
	// Output: 4 frames, 1.85 s
}

// run says pan's verb with the arguments, and gives its code and what it
// wrote to out and to the error stream.
func run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := tool(context.Background()).Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestWriteRefusesWhatItCannotDo checks a call with no script, a missing script, no film named and a film that cannot be made, each with a failing code.
func TestWriteRefusesWhatItCannotDo(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "no", "such", "film.mp4")
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no script", []string{"write", "--dry-run"}, "write takes one script"},
		{"two scripts", []string{"write", oneBar, oneBar, "--dry-run"}, "write takes one script"},
		{"script not there", []string{"write", "testdata/missing.yaml", "--dry-run"}, "missing.yaml"},
		{"no film named", []string{"write", oneBar}, "say where the film goes: --out FILM.mp4"},
		{"film where it cannot go", []string{"write", oneBar, "--out", gone}, ""},
	}
	for _, each := range cases {
		code, out, errOut := run(each.args...)
		if code == 0 || out != "" || !strings.Contains(errOut, each.want) || errOut == "" {
			t.Errorf("%s: code %d, out %q, errors %q; want a failure holding %q", each.name, code, out, errOut, each.want)
		}
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("a film was written to a place that does not exist")
	}
}

// TestWriteDryRunSaysTheFilmAndWritesNothing checks that a dry run says the frames and length and writes no film.
func TestWriteDryRunSaysTheFilmAndWritesNothing(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := run("write", oneBar, "--dry-run", "--out", filepath.Join(dir, "film.mp4"))
	if code != 0 || out != "4 frames, 1.85 s\n" || errOut != "" {
		t.Errorf("code %d, out %q, errors %q", code, out, errOut)
	}
	if names, _ := os.ReadDir(dir); len(names) != 0 {
		t.Errorf("a dry run wrote %d files", len(names))
	}
}
