//go:build !darwin

package gpu

import (
	"image"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
)

// sampledRegion refuses the Metal backend on unsupported systems.
func sampledRegion(world *thing.World, eye maths.Subspace, lens film.Sensor,
	at time.Duration, width, height, side int, region image.Rectangle,
) (*frame.Frame, Profile, error) {
	return nil, Profile{}, ErrNoMetal
}
