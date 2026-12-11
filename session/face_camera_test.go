package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/job"
)

func TestFaceCameraUsesAuthoredHumanInStillJob(t *testing.T) {
	path := filepath.Join("testdata", "adult-human-reaching.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	open := func(scene string) (*Session, error) {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "scene.yaml"), []byte(scene), 0600); err != nil {
			t.Fatal(err)
		}
		request := `"$schema": https://github.com/janearc/slayer/schemas/job-v1.json
scene: {set: scene.yaml}
camera: {name: face-features}
film: {rays: 1}
at: {value: 2, unit: s}
renderer: cpu
outputs: {picture: result.png}
`
		path := filepath.Join(dir, "job.yaml")
		if err := os.WriteFile(path, []byte(request), 0600); err != nil {
			t.Fatal(err)
		}
		wanted, err := job.Read(path)
		if err != nil {
			t.Fatal(err)
		}
		return Open(context.Background(), wanted, Stamp{})
	}
	session, err := open(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	if !session.given.faceFitted || session.given.eye.Origin.Y < 1.4 || session.given.eye.Origin.Z < 0 {
		t.Fatalf("the named camera does not frame the actual head: %v", session.given.eye)
	}

	// Add an opaque screen between the accepted camera and skin. Resolving
	// the same camera must reject the scene before rendering.
	blocked := strings.Replace(string(raw), "    boxes:\n", `    boxes:
      screen:
        material: floor
        middle: [0, -0.18, 1.5]
        size: [8, 0.04, 4]
        source: eye
`, 1)
	if opened, err := open(blocked); err == nil {
		_ = opened.Close()
		t.Fatal("face camera accepted an obstructed view")
	} else if !strings.Contains(err.Error(), "visible") {
		t.Fatalf("obstructed face returned unrelated error: %v", err)
	}
}
