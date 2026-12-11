package set

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The numbers the founded shot tests stand on.
const (
	// groundRise is how high the test ground climbs for each metre east.
	groundRise = 0.5
	// closeEnough is how near the test eyes are held to where they are
	// worked to be, metres.
	closeEnough = 1e-9
	// boxEast is where the test box stands, metres east.
	boxEast = 10.0
	// eyeUp is the camera's standoff_z, metres.
	eyeUp = 1.65
)

// foundedShotsSource is a set with a box written with east and north only, a
// fixed thing written with a place of its own, a mark, and cameras that stand
// off each, four metres west and 1.65 m up, looking at the mark: one over
// the ground where it stands, the others as cameras always stood.
const foundedShotsSource = `scene:
  name: founded shots
  set:
    things:
      the box: {kind: human-scale-2m, seed: 1, east: 10, north: 0}
      the fixed: {kind: human-scale-2m, seed: 1, position: {east: {value: 10, unit: m}, north: {value: 0, unit: m}, up: {value: 5, unit: m}}}
      the mark: {kind: human-scale-2m, seed: 1, east: 0, north: 0}
  cameras:
    onground:
      location:
        loc_relative: {object: the box, standoff_x: -4, standoff_y: 0, standoff_z: 1.65, standoff_over: ground}
      orientation: {point_to: the mark, alpha: 0}
    overthing:
      location:
        loc_relative: {object: the box, standoff_x: -4, standoff_y: 0, standoff_z: 1.65, standoff_over: thing}
      orientation: {point_to: the mark, alpha: 0}
    unsaid:
      location:
        loc_relative: {object: the box, standoff_x: -4, standoff_y: 0, standoff_z: 1.65}
      orientation: {point_to: the mark, alpha: 0}
    fixed:
      location:
        loc_relative: {object: the fixed, standoff_x: -4, standoff_y: 0, standoff_z: 1.65}
      orientation: {point_to: the mark, alpha: 0}
`

// slopedGround is ground that climbs east, everywhere.
func slopedGround(x, _ float64) (float64, bool) { return groundRise * x, true }

// placesOn stands each thing of foundedShotsSource where the ground puts
// it: the box and the mark on the sloped ground, the fixed thing at its
// own height.
func placesOn(asset string) (maths.Vec, bool) {
	switch asset {
	case "the box":
		ground, _ := slopedGround(boxEast, 0)
		return maths.V(boxEast, ground, 0), true
	case "the fixed":
		return maths.V(boxEast, 5, 0), true
	case "the mark":
		return maths.Vec{}, true
	}
	return maths.Vec{}, false
}

// eyeOf is where the camera of a name stands, over the ground that is given
// to it, which may be none.
func eyeOf(t *testing.T, name string, ground Ground) maths.Vec {
	t.Helper()
	read, err := Read("founded.yaml", []byte(foundedShotsSource))
	if err != nil {
		t.Fatal(err)
	}
	shot, err := read.ShotOver(name, placesOn, ground)
	if err != nil {
		t.Fatal(err)
	}
	return shot.Eye().Origin
}

// A camera that says standoff_over: ground is as high over the ground where
// it stands as it says, not as high over the ground where the thing it
// stands off stands.
func TestACameraStandsOverTheGroundUnderIt(t *testing.T) {
	ground, _ := slopedGround(boxEast-4, 0)
	want := maths.V(boxEast-4, ground+eyeUp, 0)
	if got := eyeOf(t, "onground", slopedGround); !got.Near(want,
		closeEnough) {
		t.Fatalf("the eye stands at %v, want %v", got, want)
	}
}

// Anti: a camera that says standoff_over: thing, or says nothing, is as high
// over the thing as it says, as every camera was, and the ground does not
// move it.
func TestACameraStandsOverTheThingByDefault(t *testing.T) {
	ground, _ := slopedGround(boxEast, 0)
	want := maths.V(boxEast-4, ground+eyeUp, 0)
	for _, name := range []string{"overthing", "unsaid"} {
		if got := eyeOf(t, name, slopedGround); !got.Near(want,
			closeEnough) {
			t.Errorf("%s: the eye stands at %v, want %v", name, got, want)
		}
	}
}

// Anti: a camera that stands off a fixed thing, saying nothing, is where the
// thing is and its standoff says.
func TestAFixedThingsCameraStandsOverTheThing(t *testing.T) {
	want := maths.V(boxEast-4, 5+eyeUp, 0)
	if got := eyeOf(t, "fixed", slopedGround); !got.Near(want, closeEnough) {
		t.Fatalf("the eye stands at %v, want %v", got, want)
	}
}

// Anti: where there is no ground to stand over, or none under the camera, a
// camera that says standoff_over: ground stands where the thing and the
// standoff put it.
func TestACameraWithNoGroundStandsOverTheThing(t *testing.T) {
	ground, _ := slopedGround(boxEast, 0)
	want := maths.V(boxEast-4, ground+eyeUp, 0)
	nowhere := func(float64, float64) (float64, bool) { return 0, false }
	for name, over := range map[string]Ground{"none": nil, "nowhere": nowhere} {
		if got := eyeOf(t, "onground", over); !got.Near(want, closeEnough) {
			t.Errorf("%s: the eye stands at %v, want %v", name, got, want)
		}
	}
}

// Anti: a camera that says standoff_over a word it does not know is refused,
// with the words it knows.
func TestACameraRefusesAStandoffOverItDoesNotKnow(t *testing.T) {
	source := strings.Replace(foundedShotsSource, "standoff_over: thing",
		"standoff_over: sky", 1)
	_, err := Read("founded.yaml", []byte(source))
	want := `standoff_over takes [thing ground], not "sky"`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("a camera over the sky gave %v, want %q", err, want)
	}
}

// Anti: standoff_over is a schema version 2 key. A file that names version 1
// and says it is refused, and the same file that does not say it is read.
func TestAVersionOneFileMayNotSayStandoffOver(t *testing.T) {
	const named = "$schema: https://github.com/janearc/slayer/schemas/" +
		"ecosystem-v1.json\n"
	filmed := strings.Replace(foundedShotsSource, "  set:\n",
		"  film: {width: 8, height: 8, rays: 1}\n  set:\n", 1)
	plain := strings.NewReplacer(", standoff_over: ground", "",
		", standoff_over: thing", "").Replace(filmed)
	if _, err := Read("founded.yaml", []byte(named+plain)); err != nil {
		t.Fatalf("a version 1 file with no standoff_over gave %v", err)
	}
	if _, err := Read("founded.yaml", []byte(named+filmed)); err == nil {
		t.Fatal("a version 1 file that says standoff_over was read")
	}
}
