package smoke

import (
	"fmt"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// mustSampled is trace.Sampled with the same panic as mustRender.
func mustSampled(w *thing.World, eye maths.Subspace, lens film.Sensor,
	t time.Duration, width, height, rays int) *frame.Frame {
	f, err := trace.Sampled(w, eye, lens, t, width, height, rays)
	if err != nil {
		panic(fmt.Sprintf("smoke: Sampled: %v", err))
	}
	return f
}
