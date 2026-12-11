package session

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/slayer/job"
)

func TestRotatingThrowSurvivesAuthoredStockPlacement(t *testing.T) {
	checkGadgetPlacement(t, "testdata/wide-v12-throw.yaml", "bench", 5)
}

func TestFullWideV12KeepsAllCylinderMotionInAuthoredSet(t *testing.T) {
	checkGadgetPlacement(t, "testdata/wide-v12.yaml", "front", 28)
}

func checkGadgetPlacement(t *testing.T, file, camera string, wantMoving int) {
	t.Helper()
	set, err := filepath.Abs(file)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "job.yaml")
	raw := fmt.Sprintf(`"$schema": https://github.com/janearc/slayer/schemas/job-v1.json
scene: {set: %q}
camera: {name: %s}
film: {width: 80, height: 64, rays: 1}
renderer: cpu
outputs: {picture: proof.png}
`, set, camera)
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	wanted, err := job.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(context.Background(), wanted, Stamp{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	source, ok := s.source.(sceneInspector)
	if !ok {
		t.Fatal("set has no staged world")
	}
	world, err := source.inspect(0)
	if err != nil {
		t.Fatal(err)
	}
	var moved, fixed int
	times := [3]time.Duration{0, time.Second / 4, -3 * time.Second / 4}
	for _, part := range world.Things {
		a, b := part.At(times[0]), part.At(times[1])
		_ = part.At(times[2])
		if b != part.At(times[1]) || a != part.At(times[0]) {
			t.Fatal("the same scene time yielded a different pose after sampling backwards")
		}
		if a == b {
			fixed++
		} else {
			moved++
		}
		if a.Scale != 1 || a.Origin.Len() > 1 {
			t.Fatalf("motion left the authored bench: %+v", a)
		}
	}
	if moved < wantMoving || fixed == 0 {
		t.Fatalf("expected at least %d moving and some fixed surfaces, got %d and %d", wantMoving, moved, fixed)
	}
}
