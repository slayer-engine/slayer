//go:build !darwin

package gpu

import (
	"context"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/trace"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// CaptureHits is refused off a mac: the kernel is Metal.
func CaptureHits(world *thing.World, at time.Duration, width, height int,
	rays []maths.Ray) ([]CapturedHit, error) {
	return nil, ErrNoMetal
}

// capturePaintHits is refused off a mac: the kernel is Metal.
func capturePaintHits(world *thing.World, at time.Duration, width, height int, rays []maths.Ray, profile *Profile) ([]CapturedHit, error) {
	return nil, ErrNoMetal
}

// PaintFrame is refused off a mac: the kernel is Metal.
func PaintFrame(context.Context, Mode, bool, trace.PaintRequest, trace.Paint) (*frame.Frame, Profile, error) {
	return nil, Profile{}, ErrNoMetal
}
