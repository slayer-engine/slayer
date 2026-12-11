package session

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/job"
)

// openAlfaGolden opens one view of the shipped set without a source shelf.
func openAlfaGolden(t *testing.T, camera string) *Session {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "sets", "alfa.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	still, err := job.StillOf(path)
	if err != nil {
		t.Fatal(err)
	}
	wanted, err := still.With(job.CameraName(camera))
	if err != nil {
		t.Fatal(err)
	}
	staged, err := Open(context.Background(), wanted, Stamp{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { staged.Close() })
	return staged
}

// TestAlfaGoldenStagesAboveAndBelowWater checks the manufactured hull
// and the medium stack of each camera through normal staging.
func TestAlfaGoldenStagesAboveAndBelowWater(t *testing.T) {
	t.Setenv("SLAYER_SHELF", "")
	for _, camera := range []struct {
		name string
		wet  bool
	}{{"surface", false}, {"underwater", true}} {
		t.Run(camera.name, func(t *testing.T) {
			staged := openAlfaGolden(t, camera.name)
			view, ok := staged.source.(stillFramer)
			if !ok || view.world.OceanSurface == nil {
				t.Fatal("Alfa golden did not stage an ocean still")
			}
			hull := false
			for _, part := range view.world.Things {
				hull = hull || part.Material.Name == "hull"
			}
			if !hull {
				t.Error("Alfa golden did not stage the manufactured hull")
			}
			media := staged.given.initialMedia
			if camera.wet {
				if len(media) != 1 || media[0].ClearMedium == nil ||
					media[0].ClearMedium.Name() != "seawater" {
					t.Fatalf("underwater camera staged media %+v, want seawater", media)
				}
			} else if len(media) != 0 {
				t.Fatalf("surface camera staged media %+v, want air", media)
			}
		})
	}
}
