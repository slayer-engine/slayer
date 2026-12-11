package hand

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

// TestOilRefusesWhatIsOutOfRange holds each oil key to its range, naming
// the key, and lets the defaults through.
func TestOilRefusesWhatIsOutOfRange(t *testing.T) {
	if _, err := newOil("", nil); err != nil {
		t.Fatalf("the defaults were refused: %v", err)
	}
	for key, value := range map[string]float64{
		"families":   0,
		"ground-hue": 400,
		"impasto":    3,
		"ground":     1.5,
	} {
		if _, err := newOil("", map[string]float64{key: value}); err == nil ||
			!strings.Contains(err.Error(), key) {
			t.Errorf("%s %v: got %v", key, value, err)
		}
	}
	if _, err := newOil("", map[string]float64{"families": 2.5}); err == nil {
		t.Error("two and a half families were let through")
	}
	if _, err := newOil("", map[string]float64{"rim": .3}); err == nil {
		t.Error("watercolor's rim was let through on oil")
	}
}

// TestOpaqueShowsNothingBeneath holds that a stroke of full cover is its
// own paint over a glazed film, with no thickness left to show through.
func TestOpaqueShowsNothingBeneath(t *testing.T) {
	beneath := trace.Deposit{Reflectance: maths.RGB(.1, .2, .3), Cover: 1,
		Absorption: maths.Grey(2), Scatter: maths.Grey(1), Thickness: 3}
	paint := layer{reflectance: maths.RGB(.7, .6, .5)}
	got := opaque(beneath, paint, mark{cover: 1, thickness: 2})
	if got.Reflectance != paint.reflectance || got.Thickness != 0 || got.Cover != 1 {
		t.Fatalf("got %+v", got)
	}
}

// TestOpaqueOfNoCoverLeavesBeneath is the anti-test: a mark of no cover
// leaves what is beneath as it was.
func TestOpaqueOfNoCoverLeavesBeneath(t *testing.T) {
	beneath := trace.Deposit{Reflectance: maths.RGB(.1, .2, .3), Cover: .5}
	if got := opaque(beneath, layer{reflectance: maths.Grey(.9)}, mark{}); got != beneath {
		t.Fatalf("got %+v", got)
	}
}

// TestOnGroundCoversEveryPoint holds that a point no stroke covers is the
// ground, covered, and a half covered one is half each.
func TestOnGroundCoversEveryPoint(t *testing.T) {
	ground := maths.Grey(.4)
	bare := onGround(ground, func(trace.HandQuery) trace.Deposit { return trace.Deposit{} })
	if got := bare(trace.HandQuery{}); got.Reflectance != ground || got.Cover != 1 {
		t.Fatalf("bare: got %+v", got)
	}
	half := onGround(ground, func(trace.HandQuery) trace.Deposit {
		return trace.Deposit{Reflectance: maths.Grey(.8), Cover: .5, Height: 2}
	})
	got := half(trace.HandQuery{})
	if !near(got.Reflectance.R, .6) || got.Cover != 1 || !near(got.Height, 1) {
		t.Fatalf("half: got %+v", got)
	}
}

// TestOnGroundUnderFullCoverIsTheFilm is the anti-test: a film of full
// cover shows no ground.
func TestOnGroundUnderFullCoverIsTheFilm(t *testing.T) {
	film := trace.Deposit{Reflectance: maths.RGB(.9, .1, .1), Cover: 1, Height: 3}
	got := onGround(maths.Grey(.4), func(trace.HandQuery) trace.Deposit { return film })(trace.HandQuery{})
	if got != film {
		t.Fatalf("got %+v, want %+v", got, film)
	}
}

// TestStandingIsThickLightsAndThinDarks holds that a lighter paint stands
// higher for an impasto, and nought impasto is flat.
func TestStandingIsThickLightsAndThinDarks(t *testing.T) {
	light, dark := standing(maths.Grey(.8), .7), standing(maths.Grey(.05), .7)
	if !(light > dark) {
		t.Fatalf("light %v, dark %v", light, dark)
	}
	if flat := standing(maths.Grey(.8), 0); flat != flattest {
		t.Fatalf("nought impasto stands %v", flat)
	}
}

// TestReliefScalesARaise holds that a stroke's relief scales what it
// raises, and a relief of nought raises as one does, as watercolor's.
func TestReliefScalesARaise(t *testing.T) {
	laid := mark{cover: 1, height: .5, slope: .2}
	across := maths.V(1, 0, 0)
	var unset, one, two relief
	unset.raise(laid, &stroke{radius: 1}, across)
	one.raise(laid, &stroke{radius: 1, relief: 1}, across)
	two.raise(laid, &stroke{radius: 1, relief: 2}, across)
	if unset != one {
		t.Fatalf("unset %+v, one %+v", unset, one)
	}
	if !near(two.height, 2*one.height) || !near(two.tilt.X, 2*one.tilt.X) {
		t.Fatalf("two %+v, one %+v", two, one)
	}
}

// near is whether two numbers agree to a millionth.
func near(a, b float64) bool { return a-b < 1e-6 && b-a < 1e-6 }
