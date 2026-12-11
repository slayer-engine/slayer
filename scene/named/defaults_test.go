package named_test

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/scene/named"
)

// commanded records a scene's picture size and rays a side, lens width,
// time and tone. For scenes moved from commands these are the old command
// defaults; ocean-school was authored directly as a named scene.
type commanded struct {
	width, height, rays int
	wide                float64
	at                  time.Duration
	tone                colour.Tone
}

// commands holds the recorded defaults of each traced scene.
var commands = map[string]commanded{
	"ocean-school": {width: 65, height: 33, rays: 4,
		wide: 60 * maths.Degree, at: 17 * time.Second,
		tone: colour.Tone{Exposure: 1, Knee: 0.72, Top: 4}},
	"swarm": {width: 1600, height: 900, rays: 2,
		wide: 45 * maths.Degree, tone: colour.Tone{Knee: 0.7, Top: 8}},
	"orbital": {width: 1600, height: 900, rays: 2,
		wide: 90 * maths.Degree, at: 500 * time.Millisecond,
		tone: colour.Tone{Exposure: 1, Knee: 0.7, Top: 8}},
	"ring": {width: 960, height: 540, rays: 2, wide: 55 * maths.Degree,
		at:   1200 * time.Millisecond,
		tone: colour.Tone{Knee: 0.7, Top: 8}},
	"zappy": {width: 1080, height: 1920, rays: 2,
		wide: 40 * maths.Degree, at: 500 * time.Millisecond,
		tone: colour.Tone{Exposure: 1, Knee: 0.7, Top: 8}},
	"moonrise": {width: 1430, height: 1000, rays: 2,
		wide: 2 * maths.Degree},
	"mosasaur-reef": {width: 640, height: 360, rays: 2,
		wide: 60 * maths.Degree,
		tone: colour.Tone{Exposure: 1.65, Knee: 0.72, Top: 4}},
	"mosasaur-rig": {width: 720, height: 432, rays: 1,
		wide: 44 * maths.Degree,
		tone: colour.Tone{Exposure: 1.3, Knee: 0.72, Top: 4}},
	"mosasaur-rap-blocking": {width: 640, height: 360, rays: 1,
		wide: 70 * maths.Degree,
		tone: colour.Tone{Exposure: 1, Knee: 0.8, Top: 4}},
	"magnetar": {width: 1080, height: 1920, rays: 8,
		wide: 40 * maths.Degree,
		tone: colour.Tone{Exposure: 1, Knee: 0.7, Top: 8}},
}

// Each scene's defaults match its recorded defaults.
func TestDefaultsMatchTheirRecords(t *testing.T) {
	for _, scene := range tracedScenes(t) {
		want, found := commands[scene.Name()]
		if !found {
			t.Errorf("%s has no recorded defaults to hold it to",
				scene.Name())
			continue
		}
		if got := heldOf(scene.Defaults()); got != want {
			t.Errorf("%s's defaults are %+v, want %+v", scene.Name(),
				got, want)
		}
	}
}

// No two scenes share a picture's size, rays, lens and tone: each scene's
// defaults are its own. TestDefaultsMatchTheirRecords pins every scene's
// individual values.
func TestDefaultsAreEachScenesOwn(t *testing.T) {
	seen := map[commanded]string{}
	for _, scene := range tracedScenes(t) {
		held := heldOf(scene.Defaults())
		if other, found := seen[held]; found {
			t.Errorf("%s has unrelated %s's defaults", scene.Name(), other)
		}
		seen[held] = scene.Name()
	}
}

// heldOf is a scene's defaults as a command's.
func heldOf(made named.Defaults) commanded {
	return commanded{width: made.Width(), height: made.Height(),
		rays: made.Rays(), wide: made.Wide(),
		at: made.At(), tone: made.Tone()}
}
