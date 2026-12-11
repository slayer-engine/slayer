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

func TestGadgetMechanismMotionReachesNormalSetStaging(t *testing.T) {
	for _, name := range []string{"napier-deltic", "nissan-l28et", "double-mamba", "ge-lm2500", "arktika-ritm200", "nhra-top-fuel-500"} {
		t.Run(name, func(t *testing.T) {
			file, err := filepath.Abs("testdata/propulsion/" + name + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "job.yaml")
			raw := fmt.Sprintf(`"$schema": https://github.com/janearc/slayer/schemas/job-v1.json
scene: {set: %q}
camera: {name: cutaway}
film: {width: 80, height: 64, rays: 1}
renderer: cpu
outputs: {picture: proof.png}
`, file)
			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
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
			t.Cleanup(func() { _ = session.Close() })
			source, ok := session.source.(sceneInspector)
			if !ok {
				t.Fatal("gadget set has no staged world")
			}
			phase := time.Millisecond * 173
			world, err := source.inspect(phase)
			if err != nil {
				t.Fatal(err)
			}
			var moving, still int
			for _, part := range world.Things {
				base := part.At(phase)
				if base == part.At(-489*time.Millisecond) {
					still++
				} else {
					moving++
				}
				if base != part.At(phase) {
					t.Fatal("out-of-order scene sampling changed the pose")
				}
			}
			if moving < 50 || still < 50 {
				t.Fatalf("lost assembly surfaces in staging: %d moving, %d still", moving, still)
			}
		})
	}
}
