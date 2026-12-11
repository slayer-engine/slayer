package bodies_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/bodies"
)

// a body turns once a Day, prograde: from +x toward -z, about its north. four
// hours of a four hour day is a full turn, one hour a quarter of one, which
// takes +x to -z, and a negative day turns the other way, +x to +z.
//
// a day of zero is no turn, and a nanosecond is a day all the same.
func TestABodyTurnsProgradeOnceADayAndBackwardOnANegativeOne(t *testing.T) {
	place := func(day time.Duration, tilt float64) *thing.Thing {
		b := made(t, "s", bodies.Star, 8, 1).
			Turning(day, measure.Radians(tilt))
		w := thing.NewWorld()
		if err := b.Place(w, maths.Vec{}, 0.5, 2); err != nil {
			t.Fatal(err)
		}
		return w.Things[0]
	}
	turned := func(th *thing.Thing, at time.Duration, v maths.Vec) maths.Vec {
		return th.At(at).Orientation.Out(v)
	}
	four := 4 * time.Hour
	fwd, back := place(four, 0), place(-four, 0)
	nearVec(t, "+x a quarter of a day on", turned(fwd, time.Hour, maths.XAxis), maths.V(0, 0, -1), 1e-12)
	nearVec(t, "+x half a day on", turned(fwd, 2*time.Hour, maths.XAxis), maths.V(-1, 0, 0), 1e-12)
	nearVec(t, "+x a day on", turned(fwd, four, maths.XAxis), maths.V(1, 0, 0), 1e-12)
	nearVec(t, "+x a quarter of a negative day on", turned(back, time.Hour, maths.XAxis), maths.V(0, 0, 1), 1e-12)
	if sp := back.Motion.(thing.Spin); sp.Period != -four {
		t.Errorf("a negative day turns with a period of %v", sp.Period)
	}

	still := place(0, 0)
	if _, spins := still.Motion.(thing.Spin); spins {
		t.Error("a body with no day spins")
	}
	nearVec(t, "+x with no day", turned(still, time.Hour, maths.XAxis), maths.XAxis, 1e-12)
	short := place(1, 0)
	if sp, spins := short.Motion.(thing.Spin); !spins || sp.Period != 1 {
		t.Errorf("a body with a day of a nanosecond is on %#v", short.Motion)
	}

	// tilted a quarter turn about x its north is +z: the body's +y stays
	// there as it turns, and its +x, on the tilt's axis, goes round to +y
	tilted := place(four, math.Pi/2)
	nearVec(t, "the tilted north", turned(tilted, time.Hour, maths.Up), maths.V(0, 0, 1), 1e-12)
	nearVec(t, "the tilted +x", turned(tilted, time.Hour, maths.XAxis), maths.V(0, 1, 0), 1e-12)
}

// PlaceOn puts the body on the motion it is given, not on one of its own:
// the day is not added and the moons are not placed, and every part of
// it, the thing and the volumes, is carried by that motion.
func TestPlaceOnCarriesTheBodyOnTheMotionItIsGiven(t *testing.T) {
	air, err := bodies.NewAir(bodies.Kilometres(6),
		bodies.PerKilometre(0.25), maths.Light{})
	if err != nil {
		t.Fatal(err)
	}
	moon, err := bodies.NewMoon(made(t, "m", bodies.Star, 1, 1),
		bodies.Kilometres(1e6), measure.Radians(0))
	if err != nil {
		t.Fatal(err)
	}
	b := made(t, "s", bodies.Star, 8, bodies.Sun, air, moon).
		Turning(4*time.Hour, measure.Radians(0.5))
	track := thing.Orbit{Centre: maths.V(1, 2, 3), Radius: 10, Period: 8 * time.Hour}
	w := thing.NewWorld()
	if err := b.PlaceOn(w, track, 0.5, 2); err != nil {
		t.Fatal(err)
	}
	if len(w.Things) != 1 || len(w.Volumes) != 1 {
		t.Fatalf("it placed %d things and %d volumes, want the star and its air",
			len(w.Things), len(w.Volumes))
	}
	if got := w.Things[0].Motion; got != thing.Motion(track) {
		t.Errorf("the star is carried by %#v, not the track", got)
	}
	if got := w.Volumes[0].Motion; got != thing.Motion(track) {
		t.Errorf("the air is carried by %#v, not the track", got)
	}
	// and no turn of its own: an hour on, a quarter of its day, its +x is
	// where the track leaves it, which is +x
	if o := w.Things[0].At(time.Hour).Orientation.Out(maths.XAxis); o != maths.XAxis {
		t.Errorf("the star turns, its +x at %v", o)
	}
}

// PlaceOn refuses as Place does, by name: a scale that is no size.
func TestPlaceOnRefusesWithTheReason(t *testing.T) {
	track := thing.Orbit{Radius: 10, Period: time.Hour}
	b := made(t, "s", bodies.Star, 8, 1)
	if err := b.PlaceOn(thing.NewWorld(), track, 0, 2); err == nil || !strings.Contains(err.Error(), "scale") {
		t.Errorf("a scale of zero: %v", err)
	}
	if err := b.PlaceOn(thing.NewWorld(), track, math.Inf(1), 2); err == nil || !strings.Contains(err.Error(), "scale") {
		t.Errorf("an endless scale: %v", err)
	}
}

// Tilting changes the lean and leaves the day alone, and a tilt that is no
// number is held for Place to refuse.
func TestTiltingLeansTheAxisAndKeepsTheDay(t *testing.T) {
	b := made(t, "s", bodies.Star, 8, 1).
		Turning(4*time.Hour, measure.Radians(0.1)).
		Tilting(measure.Radians(0.5))
	if b.Day() != 4*time.Hour {
		t.Errorf("Tilting leaves the day at 4h, and it is %v", b.Day())
	}
	if !(math.Abs(b.Tilt()-0.5) <= 1e-12) {
		t.Errorf("Tilting(0.5 rad) leaves the tilt at %v radians", b.Tilt())
	}
	notANumber := measure.Radians(math.NaN())
	bad := b.Tilting(notANumber)
	if err := bad.Place(thing.NewWorld(), maths.Vec{}, 0.5, 2); err == nil {
		t.Errorf("Place accepted a body Tilting held a NaN tilt for")
	}
}
