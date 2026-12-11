package session

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/plants/grasses"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/slayer/set"
)

// the numbers the sight tests are drawn with, all picked
const (
	// sightHeight is the test eye's height over the ground, metres.
	sightHeight = 1.2
	// sightWide, sightAcross and sightDown are the proof's lens and film.
	sightWide   = 55
	sightAcross = 540
	sightDown   = 480
	// sightShadow is a long shadow's reach, metres: a reach's worth.
	sightShadow = 20
	// sunwardBearing is the test camera's bearing, degrees east of north,
	// with the proof's sun low at about 271: 49 degrees to the camera's
	// left, past its view's half-width of 27.5. outsideBearing is a place
	// just outside the view's left edge, and outsideDistance how far.
	sunwardBearing  = 320
	outsideBearing  = 285
	outsideDistance = 10
	// denseSamples is how many places along a shadow the brute check
	// asks, and gridStep and gridReach the places it starts from.
	denseSamples = 2000
	gridStep     = 1.5
	gridReach    = 15
	// shadowWays is how many ways a shadow is turned in the brute check.
	shadowWays = 16
	// pitchedSome and pitchedSteep are downward pitches, degrees: one the
	// view still has a bearing at, one its lower corners pass straight
	// down at.
	pitchedSome  = 45
	pitchedSteep = 80
	// sightTolerance is how near two lengths must be to be one.
	sightTolerance = 1e-9
)

// sightEye is an eye over the origin looking at a place.
func sightEye(target maths.Vec) strategies.Eye {
	from := maths.V(0, sightHeight, 0)
	return strategies.Eye{Place: maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, target)},
		Wide: sightWide * maths.Degree, Across: sightAcross, Down: sightDown}
}

// bearingAhead is a place a distance from the eye's foot at a bearing,
// degrees east of north, at the eye's height: north is minus z.
func bearingAhead(bearing, distance float64) maths.Vec {
	turn := bearing * maths.Degree
	return maths.V(distance*math.Sin(turn), sightHeight,
		-distance*math.Cos(turn))
}

// levelEye is a level eye looking along a bearing.
func levelEye(bearing float64) strategies.Eye {
	return sightEye(bearingAhead(bearing, outsideDistance))
}

// pitchedEye is an eye looking north, pitched down by degrees.
func pitchedEye(down float64) strategies.Eye {
	turn := down * maths.Degree
	return sightEye(maths.V(0, sightHeight-math.Sin(turn), -math.Cos(turn)))
}

// The proof's sun, low in the west, throws the tallest blade's shadow
// east, as long as the height over the tangent of the altitude allows and
// no longer than the reach.
func TestSwardShadowFallsAwayFromTheSun(t *testing.T) {
	read := studySet(t, swardAfter)
	sun, _ := read.Sunlit()
	_, altitude := sun.Where()
	short := grasses.Sward{Height: 0.01, Near: sightShadow}
	shadow := swardShadow(read, short)
	want := min(short.Tallest()/math.Tan(altitude*maths.Degree), short.Near)
	if math.Abs(shadow.Len()-want) > sightTolerance || shadow.Y != 0 {
		t.Errorf("the shadow is %v long, %v up; want %v and level",
			shadow.Len(), shadow.Y, want)
	}
	if shadow.X < shadow.Len()*math.Cos(maths.Degree*sightWide/2) {
		t.Errorf("the shadow %v does not fall east, away from the sun",
			shadow)
	}
	tall := grasses.Sward{Height: 1, Near: sightShadow}
	if got := swardShadow(read, tall).Len(); math.Abs(got-sightShadow) >
		sightTolerance {
		t.Errorf("a tall blade's shadow is %v long, past the reach %v", got,
			float64(sightShadow))
	}
}

// Anti: a sun under the horizon casts no shadow.
func TestNoShadowWithTheSunDown(t *testing.T) {
	raw, err := os.ReadFile(swardAfter)
	if err != nil {
		t.Fatal(err)
	}
	night := strings.Replace(string(raw), "timeofday: 1919",
		"timeofday: 2330", 1)
	read, err := set.Read(swardAfter, []byte(night))
	if err != nil {
		t.Fatal(err)
	}
	if shadow := swardShadow(read, grasses.Sward{Height: 1,
		Near: sightShadow}); shadow != (maths.Vec{}) {
		t.Errorf("a sun under the horizon casts %v", shadow)
	}
}

// A camera turned toward the low sun keeps a tuft just outside its view
// on the sun's side, whose shadow, thrown back across the ground, falls
// into the view; thrown the other way, or not at all, it is not kept.
func TestSightKeepsATuftWhoseShadowFallsIn(t *testing.T) {
	read := studySet(t, swardAfter)
	shadow := swardShadow(read, grasses.Sward{Height: 1,
		Near: sightShadow})
	eye := levelEye(sunwardBearing)
	place := bearingAhead(outsideBearing, outsideDistance)
	if swardSightOf(eye, maths.Vec{}).sees(place.X, place.Z) {
		t.Fatal("the place is in the view itself")
	}
	if !swardSightOf(eye, shadow).sees(place.X, place.Z) {
		t.Error("a tuft whose shadow falls into the view is not kept")
	}
	if swardSightOf(eye, shadow.Neg()).sees(place.X, place.Z) {
		t.Error("a tuft whose shadow falls away from the view is kept")
	}
}

// With the sun behind the camera a tuft behind it whose shadow falls
// ahead into the view is kept, and one far to the side is not.
func TestSightWithTheSunBehind(t *testing.T) {
	eye := levelEye(0)
	ahead := maths.V(0, 0, -sightShadow)
	behind := bearingAhead(180, 3)
	if swardSightOf(eye, maths.Vec{}).sees(behind.X, behind.Z) {
		t.Fatal("a place 3 m behind is in the view itself")
	}
	if !swardSightOf(eye, ahead).sees(behind.X, behind.Z) {
		t.Error("a tuft behind whose shadow falls ahead is not kept")
	}
	aside := maths.V(2*gridReach, 0, 3)
	if swardSightOf(eye, ahead).sees(aside.X, aside.Z) {
		t.Error("a tuft far to the side behind is kept")
	}
}

// A camera pitched down part way still has a bearing, its view wider
// across the ground than a level one; one pitched down so far that its
// lower corners pass straight down, or looking straight down, sees all
// round.
func TestSightPitchedDown(t *testing.T) {
	level := swardSightOf(pitchedEye(0), maths.Vec{})
	some := swardSightOf(pitchedEye(pitchedSome), maths.Vec{})
	if level.everywhere || some.everywhere || some.spread <= level.spread {
		t.Errorf("level spread %v, pitched %v; everywhere %v, %v",
			level.spread, some.spread, level.everywhere, some.everywhere)
	}
	steep := swardSightOf(pitchedEye(pitchedSteep), maths.Vec{})
	down := swardSightOf(pitchedEye(90), maths.Vec{})
	behind := bearingAhead(180, gridReach)
	if !steep.everywhere || !down.everywhere ||
		!steep.sees(behind.X, behind.Z) || !down.sees(behind.X, behind.Z) {
		t.Errorf("steep everywhere %v, straight down everywhere %v",
			steep.everywhere, down.everywhere)
	}
}

// Anti: a level camera with no shadow does not keep a place well behind
// it or well to the side, and keeps one ahead.
func TestSightCullsWhatItCannotSee(t *testing.T) {
	sight := swardSightOf(levelEye(0), maths.Vec{})
	ahead, behind := bearingAhead(0, gridReach), bearingAhead(180, gridReach)
	side := bearingAhead(90, gridReach)
	if !sight.sees(ahead.X, ahead.Z) || sight.sees(behind.X, behind.Z) ||
		sight.sees(side.X, side.Z) {
		t.Error("the level view keeps the wrong places")
	}
}

// No shadow that crosses the view itself is missed, however near the eye
// it crosses: from places all about the eye, shadows every way, a long
// and a short one, against a dense walk along each, for a level camera
// and one pitched down.
func TestNoShadowCrossingTheViewIsMissed(t *testing.T) {
	for _, eye := range []strategies.Eye{levelEye(0),
		pitchedEye(pitchedSome)} {
		for _, length := range []float64{gridStep, sightShadow} {
			for way := range shadowWays {
				turn := 2 * math.Pi * float64(way) / shadowWays
				shadow := maths.V(length*math.Cos(turn), 0,
					length*math.Sin(turn))
				sight := swardSightOf(eye, shadow)
				everyPlaceKept(t, sight)
			}
		}
	}
}

// everyPlaceKept checks every place of the grid whose shadow crosses the
// view itself, by a dense walk, is kept.
func everyPlaceKept(t *testing.T, sight swardSight) {
	t.Helper()
	for x := -float64(gridReach); x <= gridReach; x += gridStep {
		for z := -float64(gridReach); z <= gridReach; z += gridStep {
			if crossesView(sight, x, z) && !sight.sees(x, z) {
				t.Fatalf("a tuft at %v, %v whose shadow %v crosses the view "+
					"is not kept", x, z, sight.shadow)
			}
		}
	}
}

// crossesView is whether a shadow from a place crosses the view itself,
// not widened, by a dense walk along it.
func crossesView(sight swardSight, x, z float64) bool {
	for step := 0; step <= denseSamples; step++ {
		along := sight.shadow.Scale(float64(step) / denseSamples)
		way := maths.V(x+along.X-sight.eye.X, 0, z+along.Z-sight.eye.Z)
		ahead := way.Dot(sight.ahead)
		if ahead >= 0 && math.Abs(way.Dot(sight.side)) <= ahead*sight.spread {
			return true
		}
	}
	return false
}
