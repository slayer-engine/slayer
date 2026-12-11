package live

import (
	"context"
	"fmt"
	"math"
)

type orbit struct{ yaw, pitch float64 }

// orbitStage is the extra camera action offered by still scene stages.
type orbitStage interface {
	FrameOrbit(context.Context, int, Size, float64, float64) (Drawn, error)
}

// frame draws with the authored camera or the requested preview orbit.
func (angle orbit) frame(ctx context.Context, stage Stage, index int, size Size) (Drawn, error) {
	if angle == (orbit{}) {
		return stage.Frame(ctx, index, size)
	}
	if moving, ok := stage.(orbitStage); ok {
		return moving.FrameOrbit(ctx, index, size, angle.yaw, angle.pitch)
	}
	return nil, fmt.Errorf("this scene has no camera orbit")
}

var consoleHelp = []string{
	"W A S D  orbit the aim point of a still camera    r  reset",
	"c  next camera    e E  exposure    f  full frame",
	"left right  step film    space  play    q  return to prompt",
}

// orbitKey updates the preview angle and reports whether it handled the key.
func (watching *Watcher) orbitKey(key rune) (Change, bool) {
	const step = 15 // degrees per keypress
	before := watching.view.orbit
	after := before
	switch key {
	case 'a', 'A':
		after.yaw -= step
	case 'd', 'D':
		after.yaw += step
	case 'w', 'W':
		after.pitch += step
	case 's', 'S':
		after.pitch -= step
	case 'r', 'R':
		after = orbit{}
	default:
		return Unchanged, false
	}
	after.yaw = math.Mod(after.yaw, 360)
	after.pitch = max(-180, min(180, after.pitch))
	if before == after {
		return Unchanged, true
	}
	if !watching.still() {
		watching.foot.note("Orbit is available for stills. Use the arrow keys to step through a film.")
		return Unchanged, true
	}
	watching.view.orbit = after
	watching.foot.cleared()
	return Redraw, true
}
