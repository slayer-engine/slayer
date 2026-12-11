//go:build draw

package door

import (
	"context"
	stdgif "image/gif"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDrawGIFResumesFromKeptFrames(t *testing.T) {
	dir := t.TempDir()
	path := written(t, dir, "film.yaml", filmJob(t, "outputs: {frames: frames, gif: loop.gif}\n"))
	env := envIn(t, context.Background(), dir)
	drew(t, env, path)
	loop := filepath.Join(dir, "loop.gif")
	want := assertLoop(t, loop, filmFrames(t))
	if err := os.Remove(loop); err != nil {
		t.Fatal(err)
	}
	if said := drew(t, env, path); !strings.Contains(said, "drew 0 frames") {
		t.Fatalf("rebuilding GIF redrew the PNGs: %q", said)
	}
	if got := assertLoop(t, loop, filmFrames(t)); got != want {
		t.Fatal("GIF rebuilt from PNGs changed bytes")
	}
	if said := drew(t, env, path); !strings.Contains(said, "nothing to draw") {
		t.Fatalf("finished GIF was not reused: %q", said)
	}
}

func TestDrawGIFOutStreamsWithoutACache(t *testing.T) {
	dir := t.TempDir()
	path := written(t, dir, "film.yaml", filmJob(t, ""))
	out := filepath.Join(dir, "preview.gif")
	env := envIn(t, context.Background(), dir, "SLAYER_CACHE", "")
	drew(t, env, path, "--out", out)
	assertLoop(t, out, filmFrames(t))
	if got := files(t, dir); len(got) != 2 {
		t.Fatalf("GIF-only output left files %v", got)
	}
	got := running(Tool(env), "draw", path, "--out", out, "--keep-frames", "--dry-run")
	if got.code == 0 || !strings.Contains(got.wrongSaid, "outputs.frames or SLAYER_CACHE") {
		t.Fatalf("retaining frames without a directory returned %+v", got)
	}
}

func assertLoop(t *testing.T, path string, want int) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	clip, err := stdgif.DecodeAll(f)
	if err != nil || clip.LoopCount != 0 || len(clip.Image) != want {
		t.Fatalf("unexpected GIF %q: %v, %v", path, clip, err)
	}
	return fileSum(path)
}
