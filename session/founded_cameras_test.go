package session

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

// The numbers the founded camera tests stand on.
const (
	// eyeHeight is a person's eye over the ground, metres, as the
	// distillery's arbor camera stands.
	eyeHeight = 1.65
	// millimetre is the closeness an eye's height is held to, metres.
	millimetre = 1e-3
	// windowNorth is the northing of the small window's top row, metres:
	// three steps of four from its bottom row at nought.
	windowNorth = 12.0
	// postColumn and postRow are the sample of smallWindow the founded
	// post stands on, east 8 and north 4; markColumn is the mark's, and
	// eyeColumn the nearest sample to east 5, where the camera stands.
	postColumn, postRow, markColumn, eyeColumn = 2, 2, 1, 1
	// eyeWidth and eyePixelsHigh are the film the leveller sees by.
	eyeWidth, eyePixelsHigh = 60, 40
)

// foundedSource is a set of two things written with east and north only,
// a post and a mark, and a camera that stands 1.65 m over the ground, three
// metres west of the post, and points to the mark.
const foundedSource = `scene:
  name: founded
  set:
    things:
      the post: {kind: human-scale-2m, seed: 1, east: 8, north: 4}
      the mark: {kind: human-scale-2m, seed: 1, east: 4, north: 4}
  cameras:
    view:
      wide: 60
      location:
        loc_relative: {object: the post, standoff_x: -3, standoff_y: 0, standoff_z: 1.65, standoff_over: ground}
      orientation: {point_to: the mark, alpha: 0}
`

// foundedStage is a staging on the small sloping window with the set read
// from source, before any thing of it is made: nothing is stood yet.
func foundedStage(t *testing.T, source string) (*staging, set.Set) {
	t.Helper()
	read, err := set.Read("../testdata/distillery-founded/founded.yaml",
		[]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	window := smallWindow(t)
	stage := &staging{ground: window, lowest: window.Lowest(),
		north: windowNorth, recipes: read, places: map[string]maths.Vec{},
		given: asked{width: eyeWidth, height: eyePixelsHigh}}
	return stage, read
}

// groundOf is the height of the sample of the small window at a column and
// a row, as the scene stands it: over the window's lowest.
func groundOf(stage *staging, column, row int) float64 {
	return stage.ground.At(column, row) - stage.lowest
}

// A camera that stands off a thing written with east and north only, which
// has no height of its own, stands 1.65 m over the ground where the camera
// stands, to the millimetre, where the ground slopes: not over the ground
// the thing stands on, which is higher.
func TestACameraStandsOverFoundedGround(t *testing.T) {
	stage, read := foundedStage(t, foundedSource)
	shot, err := read.ShotOver("view", stage.where, stage.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	ground := groundOf(stage, eyeColumn, postRow)
	if groundOf(stage, postColumn, postRow)-ground < 1 {
		t.Fatalf("the post's ground and the eye's are %.3f m and %.3f m, "+
			"not a slope to test on", groundOf(stage, postColumn, postRow),
			ground)
	}
	want := maths.V(8-3, ground+eyeHeight, windowNorth-4)
	if got := shot.Eye().Origin; !got.Near(want, millimetre) {
		t.Fatalf("the eye stands at %v, want %v: %.3f m over the founded "+
			"ground of %.3f m", got, want, eyeHeight, ground)
	}
}

// Anti: the same camera that does not say standoff_over: ground stands
// 1.65 m over the thing's feet, as every camera always did, and the
// slope under it does not move it.
func TestACameraStandsOverTheThingsFeetByDefault(t *testing.T) {
	source := strings.Replace(foundedSource, ", standoff_over: ground", "", 1)
	stage, read := foundedStage(t, source)
	shot, err := read.ShotOver("view", stage.where, stage.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	want := maths.V(8-3, groundOf(stage, postColumn, postRow)+eyeHeight,
		windowNorth-4)
	if got := shot.Eye().Origin; !got.Near(want, millimetre) {
		t.Fatalf("the eye stands at %v, want %v: %.3f m over the thing's "+
			"feet", got, want, eyeHeight)
	}
}

// A camera that points to a thing founded on the ground aims at the place
// the ground gives it, level where alpha is nought.
func TestACameraPointsToFoundedGround(t *testing.T) {
	stage, read := foundedStage(t, foundedSource)
	shot, err := read.ShotOver("view", stage.where, stage.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	want := maths.V(4, groundOf(stage, markColumn, postRow), windowNorth-4)
	if got := shot.Focus(); !got.Near(want, millimetre) {
		t.Fatalf("the camera aims at %v, want the mark's founded place %v",
			got, want)
	}
	ahead := shot.Eye().Orientation.Z.Neg()
	if level := maths.V(-1, 0, 0); !ahead.Near(level, millimetre) {
		t.Fatalf("the camera faces %v, want level toward the mark, %v",
			ahead, level)
	}
}

// A thing of a recipe is founded the same: a camera may stand off a
// thing made from a recipe as from one of a kind.
func TestACameraStandsOffAFoundedRecipe(t *testing.T) {
	source := strings.Replace(strings.Replace(foundedSource,
		"scene:\n  name: founded\n", "scene:\n  name: founded\n"+
			"  recipes:\n    arbor: {gadget-assembly: {file: arbor.yaml, "+
			"component: assembled}}\n", 1),
		"the post: {kind: human-scale-2m, seed: 1,",
		"the post: {recipe: arbor, seed: 1,", 1)
	stage, read := foundedStage(t, source)
	shot, err := read.ShotOver("view", stage.where, stage.groundHeight)
	if err != nil {
		t.Fatal(err)
	}
	want := groundOf(stage, eyeColumn, postRow) + eyeHeight
	if got := shot.Eye().Origin.Y; got < want-millimetre ||
		got > want+millimetre {
		t.Fatalf("the eye stands %.4f m up, want %.4f", got, want)
	}
}

// The leveller sees the camera where the ground puts it, before any thing
// is made: it asked the set's cameras where things stand and was refused,
// and made ground could not be laid.
func TestTheLevellerSeesAFoundedCamera(t *testing.T) {
	stage, _ := foundedStage(t, foundedSource)
	eye, err := stage.seen()
	if err != nil {
		t.Fatal(err)
	}
	want := groundOf(stage, eyeColumn, postRow) + eyeHeight
	if got := eye.Place.Origin.Y; got < want-millimetre ||
		got > want+millimetre {
		t.Fatalf("the leveller's eye stands %.4f m up, want %.4f", got, want)
	}
}

// Anti: a camera that stands off a name that is no thing of the set, or
// points to one, is refused when the set is read, with the set's words.
func TestASetRefusesACameraOffAThingItLacks(t *testing.T) {
	for _, each := range []struct{ was, now, want string }{
		{"object: the post", "object: the box",
			`camera view wants "the box", and the set has no asset by ` +
				`that name`},
		{"point_to: the mark", "point_to: the box",
			`camera view wants "the box", and the set has no asset by ` +
				`that name`},
	} {
		source := strings.Replace(foundedSource, each.was, each.now, 1)
		_, err := set.Read("../testdata/distillery-founded/founded.yaml",
			[]byte(source))
		if err == nil || !strings.Contains(err.Error(), each.want) {
			t.Errorf("a camera with %q gave %v, want %q", each.now, err,
				each.want)
		}
	}
}

// Anti: a thing the ground cannot found, off the window, is still not on
// the set for a camera, and the shot and the leveller keep their words.
func TestACameraRefusesAThingOffTheGround(t *testing.T) {
	source := strings.Replace(foundedSource, "east: 8, north: 4",
		"east: 5000, north: 4", 1)
	stage, read := foundedStage(t, source)
	want := `stands off "the post", which is not on the set`
	if _, err := read.Shot("view", stage.where); err == nil ||
		!strings.Contains(err.Error(), want) {
		t.Errorf("the shot gave %v, want %q", err, want)
	}
	_, err := stage.seen()
	if want = "the leveller: camera view: " + want; err == nil ||
		err.Error() != want {
		t.Errorf("the leveller said %v, want %q", err, want)
	}
}
