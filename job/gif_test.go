package job

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGIFOutputResolutionAndOverride(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "scene.yaml")
	const scene = "$schema: https://github.com/janearc/slayer/schemas/job-v1.json\nscene: {smoke: 1}\n"
	const film = scene + "fps: 12\nduration: {value: 1, unit: s}\n"
	wanted, err := ReadSource(name, []byte(film+"outputs: {gif: sample.gif, frames: frames}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := wanted.Outputs().GIF(); got != filepath.Join(dir, "sample.gif") || !wanted.Outputs().GIFBare() {
		t.Fatalf("GIF resolves to %q, bare %t", got, wanted.Outputs().GIFBare())
	}
	out := filepath.Join(dir, "clip.GIF")
	overridden, err := wanted.With(Output(out))
	if err != nil {
		t.Fatal(err)
	}
	if gif, _ := overridden.Outputs().GIF(); gif != out || overridden.Outputs().GIFBare() {
		t.Fatalf("overridden GIF %q, bare %t", gif, overridden.Outputs().GIFBare())
	}
	if frames, _ := overridden.Outputs().Frames(); frames != filepath.Join(dir, "frames") || overridden.PictureKey() != wanted.PictureKey() {
		t.Fatalf("GIF override changed frame output or identity: %s", frames)
	}
	if _, err := ReadSource(name, []byte(film+"outputs: {gif: misleading.mp4}\n")); err == nil ||
		!strings.Contains(err.Error(), "must end in .gif") {
		t.Fatalf("non-GIF extension returned %v", err)
	}
	still, err := ReadSource(name, []byte(scene))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := still.With(Output(out)); err == nil || !strings.Contains(err.Error(), "say fps and duration") {
		t.Fatalf("still with GIF output returned %v", err)
	}
}
