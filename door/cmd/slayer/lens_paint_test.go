package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/raw"
)

func TestLensHandOnlyChangesItsHalfOfTheRawPicture(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("SLAYER_CACHE", filepath.Join(directory, "cache"))
	draw := func(name, settings string) *frame.Frame {
		t.Helper()
		jobPath := filepath.Join(directory, name+".yaml")
		rawPath := filepath.Join(directory, name+".pfm")
		job := fmt.Sprintf("$schema: https://github.com/janearc/slayer/schemas/job-v1.json\nscene: {smoke: 1}\nrenderer: cpu\nfilm:\n  width: 40\n  height: 30\n  rays: 2\n%sat: {value: 0, unit: s}\noutputs: {raw: %q}\n", settings, rawPath)
		if err := os.WriteFile(jobPath, []byte(job), 0600); err != nil {
			t.Fatal(err)
		}
		if message, err := runCoverageCommand(t, "draw", jobPath); err != nil {
			t.Fatalf("%s: %v: %s", name, err, message)
		}
		light, err := raw.Read(rawPath)
		if err != nil {
			t.Fatal(err)
		}
		return light
	}
	plain := draw("plain", "")
	const hands = "  hands: [{name: tiles, kind: grid}]\n"
	painted := draw("painted", hands)
	split := draw("split", hands+"  stack: []\n  lens: [{min: [0.5, 0], max: [1, 1], hand: tiles}]\n")
	changed := 0
	for row := range plain.H {
		for col := range plain.W {
			want := plain.At(col, row)
			if col >= plain.W/2 {
				want = painted.At(col, row)
				if want != plain.At(col, row) {
					changed++
				}
			}
			if got := split.At(col, row); got != want {
				t.Fatalf("raw pixel (%d,%d): split %v, want %v", col, row, got, want)
			}
		}
	}
	if changed == 0 {
		t.Fatal("no raw-light pixels changed in the painted half")
	}
}
