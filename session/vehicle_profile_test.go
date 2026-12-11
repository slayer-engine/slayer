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

func TestVehicleProfileReachesNormalSetStaging(t *testing.T) {
	set, err := filepath.Abs(movedSet(t, "vehicles/showcase.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"ka-50", "tern-utility-twin"} {
		t.Run(view, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "job.yaml")
			source := fmt.Sprintf(`"$schema": https://github.com/janearc/slayer/schemas/job-v1.json
scene: {set: %q}
camera: {name: %s}
film: {width: 80, height: 64, rays: 1}
renderer: cpu
outputs: {picture: proof.png}
`, set, view)
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			wanted, err := job.Read(path)
			if err != nil {
				t.Fatal(err)
			}
			session, err := Open(context.Background(), wanted, Stamp{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = session.Close() }()
			inspector, ok := session.source.(sceneInspector)
			if !ok {
				t.Fatal("vehicle set has no staged world")
			}
			const sample = 113 * time.Millisecond
			world, err := inspector.inspect(sample)
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range world.Things {
				author, known := world.AuthorOf(part)
				if known && author.Name == view {
					first := part.At(sample)
					if first != part.At(-173*time.Millisecond) && first == part.At(sample) {
						return
					}
				}
			}
			t.Fatal("scene staged no motion")
		})
	}
}
