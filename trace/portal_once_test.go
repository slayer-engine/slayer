package trace

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

// TestPreparePortalWorldsOnce checks that two moment offsets and a voxel
// crossing stage each moment once and cast each world once.
func TestPreparePortalWorldsOnce(t *testing.T) {
	green := maths.RGB(0, 1, 0)
	at := 3 * time.Second
	earlier, later := -time.Second, time.Second
	kind := extant.Voxel
	staged := map[time.Duration]int{}
	config := Paint{
		VoxelCell: .5,
		Portals: []Portal{{
			Surface: 1,
			Front:   Crossing{Moment: &earlier, Extant: &kind},
			Back:    Crossing{Moment: &later},
		}},
		MomentWorld: func(_ context.Context, instant time.Duration) (*thing.World, error) {
			staged[instant]++
			return &thing.World{Things: []*thing.Thing{portalPane(), portalBall(maths.V(0, 0, -3), green)}}, nil
		},
	}
	world := &thing.World{Things: []*thing.Thing{portalPane(), portalBall(maths.V(0, 0, -3), green)}}
	req := PaintRequest{World: world, At: at, Size: image.Pt(1, 1), RaysPerSide: 1}
	if _, err := RenderPaint(t.Context(), req, config); err != nil {
		t.Fatal(err)
	}
	for _, instant := range []time.Duration{at + earlier, at + later} {
		if staged[instant] != 1 {
			t.Fatalf("moment %s staged %d times, want once", instant, staged[instant])
		}
	}
	scene, err := stagePortalScene(t.Context(), view{world: world, at: at, width: 1, height: 1, rays: 1}, config)
	if err != nil {
		t.Fatal(err)
	}
	worlds := scene.portalWorlds
	const moments = 3
	if worlds == nil || len(worlds.source) != moments || len(worlds.casts) != moments {
		t.Fatalf("worlds %+v, want %d sources and %d casts", worlds, moments, moments)
	}
}

// TestNoPortalWorldsWithoutNeed checks that a scene with no portals, no
// voxel and no regions prepares no portal worlds.
func TestNoPortalWorldsWithoutNeed(t *testing.T) {
	world := &thing.World{Things: []*thing.Thing{portalBall(maths.V(0, 0, -3), maths.RGB(1, 1, 1))}}
	scene, err := stagePortalScene(t.Context(), view{world: world, width: 1, height: 1, rays: 1}, Paint{})
	if err != nil {
		t.Fatal(err)
	}
	if scene.portalWorlds != nil {
		t.Fatalf("prepared portal worlds %+v for a plain scene", scene.portalWorlds)
	}
}
