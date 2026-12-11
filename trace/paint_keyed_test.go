package trace

import (
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// keyedHand is a hand that keeps its state by SurfaceID, as a painting
// hand does, or says it does not.
type keyedHand struct {
	lampProofFilm
	keyed bool
}

func (h keyedHand) KeyedBySurface() bool { return h.keyed }

// momentOffset is the offset of the moment the portals of these tests ask
// for.
const momentOffset = time.Second

// keyedPaint is a paint of one hand with one portal, a region, or neither,
// whose crossing names a moment or does not.
func keyedPaint(hand Hand, where string, moment bool) Paint {
	var crossing Crossing
	if moment {
		offset := momentOffset
		crossing.Moment = &offset
	}
	conf := Paint{Hands: []HandSpec{{Name: "wash", Hand: hand}},
		Stack: []HandID{1}}
	switch where {
	case "front":
		conf.Portals = []Portal{{Surface: 1, Front: crossing}}
	case "back":
		conf.Portals = []Portal{{Surface: 1, Back: crossing}}
	case "region":
		conf.Regions = []LensRegion{{Max: UV{U: .5, V: .5}, Start: crossing}}
	}
	return conf
}

// TestAMomentPortalBesideASurfaceKeyedHandIsRefused proves a moment on
// either side of a portal, or at a lens region's start, is refused beside
// a hand that keeps its strokes by surface, and the error names the hand.
// The same paint with a hand that does not, or with no moment, is not.
func TestAMomentPortalBesideASurfaceKeyedHandIsRefused(t *testing.T) {
	painting := keyedHand{lampProofFilm{maths.RGB(1, 0, 0), 1}, true}
	plain := keyedHand{lampProofFilm{maths.RGB(1, 0, 0), 1}, false}
	for _, where := range []string{"front", "back", "region"} {
		_, err := keyedPaint(painting, where, true).initial()
		if err == nil || !strings.Contains(err.Error(), "moment portal") ||
			!strings.Contains(err.Error(), `"wash"`) {
			t.Errorf("%s: a moment beside a painting hand gave %v", where, err)
		}
		if _, err := keyedPaint(plain, where, true).initial(); err != nil {
			t.Errorf("%s: a moment beside a hand not keyed by surface: %v",
				where, err)
		}
		if _, err := keyedPaint(painting, where, false).initial(); err != nil {
			t.Errorf("%s: a portal with no moment beside a painting hand: %v",
				where, err)
		}
	}
}

// TestRenderPaintRefusesAMomentPortalBesideAPaintingHand proves the
// refusal reaches a render, before anything is drawn.
func TestRenderPaintRefusesAMomentPortalBesideAPaintingHand(t *testing.T) {
	painting := keyedHand{lampProofFilm{maths.RGB(1, 0, 0), 1}, true}
	_, err := RenderPaint(t.Context(), standingRequest(),
		keyedPaint(painting, "front", true))
	if err == nil || !strings.Contains(err.Error(), "moment portal") {
		t.Fatalf("a render with a moment portal beside a painting hand: %v", err)
	}
}
