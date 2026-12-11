package session

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// The numbers the made ground tests stand on.
const (
	// centimetre is the closeness a founded thing and a camera are held to
	// the made surface, metres.
	centimetre = 0.01
	// rampSamples and rampStep are the samples a side of the ramp has and the
	// metres between them: a window of 200 m a side.
	rampSamples, rampStep = 41, 5
	// rampSide is the ramp's side, metres; its north edge is that far north
	// of its south one.
	rampSide = (rampSamples - 1) * rampStep
	// rampRise is how steeply the ramp climbs eastward, rise over run:
	// steeper than the beds' and the flutes' 0.5, so both are cut.
	rampRise = 0.8
	// rampRipple and rampWave are the height of the ramp's swell, metres,
	// and how long it is, metres: a gentle slope, never a level one.
	rampRipple, rampWave = 6.0, 40.0
	// offSurvey is how far the survey must stand from the made ground at a
	// place for the anti-test to say the survey is the wrong ground there:
	// five centimetres, five times what founded things are held to.
	offSurvey = 5 * centimetre
)

// rampWindow is a window that climbs eastward steeply with a swell across
// it, written as the bytes a window keeps, as smallWindow does.
func rampWindow(t *testing.T) terrain.Window {
	t.Helper()
	var raw []byte
	for _, number := range []float64{0, 0, rampStep} {
		raw = binary.LittleEndian.AppendUint64(raw, math.Float64bits(number))
	}
	for _, count := range []uint64{rampSamples, rampSamples} {
		raw = binary.LittleEndian.AppendUint64(raw, count)
	}
	for row := range rampSamples {
		for column := range rampSamples {
			east, south := float64(column*rampStep), float64(row*rampStep)
			height := rampRise*east + rampRipple*math.Sin(east/rampWave)*
				math.Cos(south/rampWave)
			raw = binary.LittleEndian.AppendUint64(raw,
				math.Float64bits(height))
		}
	}
	window, err := terrain.WindowFromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	return window
}

// madeSource is a set with made ground, beds and flutes, over the ramp,
// two things written with east and north only, and a camera that stands
// 1.65 m over the ground up the slope of the first, at east 107.5, half way
// between two samples, and looks at the second.
const madeSource = `"$schema": https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: made founded
  terrain:
    from: fixture
    file: fixture.tif
    west: 0
    north: 200
    across: 200
    down: 200
    step: 5
    made:
      seed: 62
      steep: 0.5
      beds: {spacing: 4, standout: 0.7}
      flutes: {depth: 1.5, width: 14}
  film: {width: 54, height: 48, rays: 1}
  set:
    things:
      the post: {kind: human-scale-2m, seed: 1, east: 102.3, north: 97.7}
      the mark: {kind: human-scale-2m, seed: 1, east: 90.5, north: 110.2}
  cameras:
    view:
      wide: 60
      location:
        loc_relative: {object: the post, standoff_x: 5.2, standoff_y: 2.1, standoff_z: 1.65, standoff_over: ground}
      orientation: {point_to: the mark, alpha: 0}
`

// madeStage is a staging on the ramp whose made ground is laid, and the
// surface it laid: the ground a picture is drawn on.
func madeStage(t *testing.T) (*staging, set.Set, *mesh.Mesh) {
	t.Helper()
	read, err := set.Read("../testdata/distillery-founded/made.yaml",
		[]byte(madeSource))
	if err != nil {
		t.Fatal(err)
	}
	window := rampWindow(t)
	stage := &staging{ground: window, lowest: window.Lowest(),
		north: rampSide, recipes: read, places: map[string]maths.Vec{},
		world: thing.NewWorld(), given: asked{width: 54, height: 48}}
	laid, err := stage.groundSurface(nil)
	if err != nil {
		t.Fatal(err)
	}
	return stage, read, laid
}

// surfaceAt is the height of a mesh at a place, read by finding the
// triangle that holds the place seen from above and weighing its corners:
// a way that does not ask the mesh to cast a ray.
func surfaceAt(t *testing.T, laid *mesh.Mesh, x, z float64) float64 {
	t.Helper()
	points := laid.Points()
	for _, face := range laid.Faces() {
		a, b, c := points[face[0]], points[face[1]], points[face[2]]
		span := (b.X-a.X)*(c.Z-a.Z) - (c.X-a.X)*(b.Z-a.Z)
		first := ((b.X-x)*(c.Z-z) - (c.X-x)*(b.Z-z)) / span
		second := ((c.X-x)*(a.Z-z) - (a.X-x)*(c.Z-z)) / span
		third := 1 - first - second
		if first >= 0 && second >= 0 && third >= 0 {
			return first*a.Y + second*b.Y + third*c.Y
		}
	}
	t.Fatalf("no triangle of the made ground holds %.2f, %.2f", x, z)
	return 0
}

// A thing written with east and north only stands on the made ground the
// picture draws, within a centimetre, where beds and flutes are cut.
func TestAFoundedThingStandsOnTheMadeGround(t *testing.T) {
	stage, read, laid := madeStage(t)
	post := read.Things()[0]
	origin, err := stage.thingPlace(post)
	if err != nil {
		t.Fatal(err)
	}
	want := surfaceAt(t, laid, origin.X, origin.Z)
	if math.Abs(origin.Y-want) > centimetre {
		t.Fatalf("the post stands %.4f m up, the made ground is %.4f m",
			origin.Y, want)
	}
}

// A camera that stands off a founded thing stands 1.65 m over the made
// ground where it stands, within a centimetre, and aims at the made
// ground under what it points to.
func TestAFoundedCameraStandsOverTheMadeGround(t *testing.T) {
	stage, read, laid := madeStage(t)
	shot, err := read.ShotOver("view", stage.where, stage.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	eye := shot.Eye().Origin
	want := surfaceAt(t, laid, eye.X, eye.Z) + eyeHeight
	if math.Abs(eye.Y-want) > centimetre {
		t.Fatalf("the eye stands %.4f m up, want %.4f m: 1.65 m over the "+
			"made ground", eye.Y, want)
	}
	focus := shot.Focus()
	if ground := surfaceAt(t, laid, focus.X, focus.Z); math.Abs(
		focus.Y-ground) > centimetre {
		t.Fatalf("the camera aims %.4f m up, the made ground is %.4f m",
			focus.Y, ground)
	}
}

// Anti: on the same ground the survey's height is wrong for a founded
// thing by more than a founded thing is held to, so standing on the survey
// would bury or lift it.
func TestTheSurveyIsOffTheMadeGround(t *testing.T) {
	stage, read, laid := madeStage(t)
	stage.drawn = nil
	survey, err := stage.thingPlace(read.Things()[0])
	if err != nil {
		t.Fatal(err)
	}
	drawn := surfaceAt(t, laid, survey.X, survey.Z)
	if off := math.Abs(survey.Y - drawn); off < offSurvey {
		t.Fatalf("the survey's %.4f m is %.4f m from the made ground's "+
			"%.4f m: nothing to tell them apart", survey.Y, off, drawn)
	}
	t.Logf("the survey stands %.3f m, the made ground %.3f m, off by %.3f m",
		survey.Y, drawn, survey.Y-drawn)
}

// The same set laid twice founds its thing and its camera at the same
// heights, to the last bit.
func TestFoundingOnMadeGroundIsDeterministic(t *testing.T) {
	first, firstSet, _ := madeStage(t)
	second, secondSet, _ := madeStage(t)
	one, err := first.thingPlace(firstSet.Things()[0])
	if err != nil {
		t.Fatal(err)
	}
	other, err := second.thingPlace(secondSet.Things()[0])
	if err != nil {
		t.Fatal(err)
	}
	if one != other {
		t.Fatalf("the post stood at %v, then at %v", one, other)
	}
	seenOne, err := firstSet.ShotOver("view", first.where, first.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	seenOther, err := secondSet.ShotOver("view", second.where,
		second.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	if seenOne.Eye().Origin != seenOther.Eye().Origin {
		t.Fatalf("the eye stood at %v, then at %v", seenOne.Eye().Origin,
			seenOther.Eye().Origin)
	}
}

// A place far off the made ground has no height of the made ground's: the
// survey answers, as it does where nothing is laid.
func TestNoMadeGroundHeightOffTheMesh(t *testing.T) {
	stage, _, _ := madeStage(t)
	if height, made := stage.drawnAt(-50, 100); made {
		t.Fatalf("the made ground answered %.3f m west of its edge", height)
	}
	if height, made := (&staging{}).drawnAt(1, 1); made {
		t.Fatalf("a staging with no made ground answered %.3f m", height)
	}
}

// The ground is one surface across the mesh's edge: a thing a hair outside
// it, within the half spacing the survey's nearest sample still holds, and
// one a hair inside it stand at heights a hair apart and not a sample's
// apart; and past that half spacing there is no ground at all. It stands
// half way between two rows of samples, so the survey's nearest sample is a
// row off and the ground there differs from the mesh's by more than a
// centimetre: the test fails if the mesh's edge is not extended.
func TestTheGroundIsOneSurfaceAcrossTheEdge(t *testing.T) {
	stage, _, _ := madeStage(t)
	const hair, past, north = 0.001, 3.0, 97.5
	z := stage.north - north
	outside, onOutside := stage.groundHeight(rampSide+hair, z)
	inside, onInside := stage.groundHeight(rampSide-hair, z)
	if !onOutside || !onInside {
		t.Fatalf("a place a hair either side of the edge is off the ground")
	}
	if off := math.Abs(outside - inside); off > centimetre {
		t.Fatalf("the ground is %.4f m higher a hair outside the edge than "+
			"a hair inside it", off)
	}
	if height, on := stage.groundHeight(rampSide+past, z); on {
		t.Fatalf("the ground answered %.3f m past the half spacing", height)
	}
}

// A place inside the box of the made ground that no face of it covers has
// no height of the made ground's, and is not given the height of the
// highest or lowest place a ray reached.
func TestAHoleInTheMadeGroundHasNoHeight(t *testing.T) {
	const side = 10.0
	corner := []maths.Vec{maths.V(0, 0, 0), maths.V(side, 0, 0),
		maths.V(0, 0, side)}
	half, err := mesh.New(corner, [][3]int{{0, 2, 1}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	stage := &staging{ground: smallWindow(t), drawn: half}
	if height, made := stage.drawnAt(side/4, side/4); !made || height != 0 {
		t.Errorf("a place on the face answered %.3f m, %v", height, made)
	}
	if height, made := stage.drawnAt(side*3/4, side*3/4); made {
		t.Errorf("a place off the face but in its box answered %.3f m",
			height)
	}
}

// The ground is laid again at most once for a camera that moved far: the
// tally says so once, and carries the receipt of one lay.
func TestTheGroundIsLaidAgainAtMostOnce(t *testing.T) {
	stage, _, _ := madeStage(t)
	if got := strings.Count(stage.made.ground, "laid again for where it "+
		"stood"); got != 1 {
		t.Errorf("the tally says the ground was laid again %d times: %q",
			got, stage.made.ground)
	}
	if got := strings.Count(stage.made.ground, "corners surveyed"); got != 1 {
		t.Errorf("the tally holds the receipts of %d lays: %q", got,
			stage.made.ground)
	}
}

// The made ground is laid for the camera as it stood over the survey, and
// then the camera is worked over the ground laid: what the leveller sees of
// the camera afterward is the camera over the made ground, not the cached
// one it was laid for. It fails if the cached eye is kept.
func TestTheLevellerSeesTheCameraOverTheMadeGround(t *testing.T) {
	stage, _, laid := madeStage(t)
	eye, err := stage.seen()
	if err != nil {
		t.Fatal(err)
	}
	place := eye.Place.Origin
	want := surfaceAt(t, laid, place.X, place.Z) + eyeHeight
	if math.Abs(place.Y-want) > centimetre {
		t.Fatalf("the leveller's eye stands %.4f m up, 1.65 m over the "+
			"made ground is %.4f m", place.Y, want)
	}
}

// The camera the picture is drawn from, the one the job names or the first
// the set gives, stands over the made ground too. It fails if the render
// camera is not worked over the ground.
func TestTheRenderCameraStandsOverTheMadeGround(t *testing.T) {
	for _, name := range []string{"view", ""} {
		stage, read, laid := madeStage(t)
		stage.given.camera = name
		eye, err := stage.eye(read)
		if err != nil {
			t.Fatal(err)
		}
		want := surfaceAt(t, laid, eye.Origin.X, eye.Origin.Z) + eyeHeight
		if math.Abs(eye.Origin.Y-want) > centimetre {
			t.Errorf("camera %q stands %.4f m up, want %.4f m over the "+
				"made ground", name, eye.Origin.Y, want)
		}
	}
}

// The tally says how far the camera moved once it stood over the made
// ground, where it moved enough to say, and says nothing where it did not.
func TestTheTallySaysHowFarTheCameraMoved(t *testing.T) {
	stage, _, _ := madeStage(t)
	if !strings.Contains(stage.made.ground, "the camera the ground was "+
		"laid for moved") {
		t.Errorf("the tally says %q", stage.made.ground)
	}
	if got := withSettled("said", settling{moved: settledReport / 2}); got !=
		"said" {
		t.Errorf("a camera that did not move gave %q", got)
	}
	if got := withSettled("said", settling{moved: 2.5}); !strings.Contains(got,
		"moved 2.50 m and turned 0.00 degrees") {
		t.Errorf("a camera that moved 2.5 m gave %q", got)
	}
}

// A camera that moved or turned far once it stood over the made ground has
// the ground laid again for where it stands, and one that did not has not.
func TestAFarMovedCameraHasTheGroundLaidAgain(t *testing.T) {
	if !(settling{moved: 2}).relay() || !(settling{turned: 0.1}).relay() {
		t.Error("a camera that moved 2 m or turned 0.1 rad is not laid again")
	}
	if (settling{moved: 0.5, turned: 0.001}).relay() {
		t.Error("a camera that hardly moved is laid again")
	}
	stage, _, _ := madeStage(t)
	if !strings.Contains(stage.made.ground, "laid again for where it stood") {
		t.Errorf("a camera half way between two samples of a steep ramp "+
			"was not laid for again: %q", stage.made.ground)
	}
}
