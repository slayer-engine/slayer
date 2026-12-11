package trace

import (
	"context"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

// plainPass is a paint pass that is never run; it only fills a field.
type plainPass struct{}

// Capture asks for nothing.
func (plainPass) Capture(PaintView) (CaptureSpec, error) { return CaptureSpec{}, nil }

// Prepare returns a sampler that paints nothing.
func (plainPass) Prepare(context.Context, PaintInput) (PaintSampler, error) {
	return func(PaintQuery) PaintResult { return PaintResult{} }, nil
}

// TestPaintAsksNothingOnlyWhenEmpty checks the zero value asks for nothing
// and that every field set on its own, or a lamp carrying state, asks.
func TestPaintAsksNothingOnlyWhenEmpty(t *testing.T) {
	world := thing.NewWorld()
	if !(Paint{}).asksNothing(world) {
		t.Fatal("the zero Paint asks for something")
	}
	cases := map[string]Paint{
		"moment world": {MomentWorld: func(context.Context, time.Duration) (*thing.World, error) {
			return nil, nil
		}},
		"voxel cell": {VoxelCell: 1},
		"hands":      {Hands: []HandSpec{{Name: "one"}}},
		"stack":      {Stack: []HandID{1}},
		"regions":    {Regions: []LensRegion{{}}},
		"pass":       {Pass: plainPass{}},
		"portals":    {Portals: []Portal{{}}},
		"extant":     {Extant: extant.Voxel},
		"screen":     {Screen: &ScreenSpec{}},
	}
	for name, conf := range cases {
		if conf.asksNothing(world) {
			t.Errorf("a Paint with only %s set asks for nothing", name)
		}
	}
}

// TestPaintAsksSomethingOfACarryingLamp checks an empty Paint still asks
// when a lamp of the world carries state.
func TestPaintAsksSomethingOfACarryingLamp(t *testing.T) {
	world := thing.NewWorld()
	kind := extant.Voxel
	world.Lamp(film.Carry(film.Flood{Strength: maths.Grey(1)},
		film.Carries{Extant: &kind}))
	if (Paint{}).asksNothing(world) {
		t.Fatal("an empty Paint asks for nothing under a carrying lamp")
	}
}
