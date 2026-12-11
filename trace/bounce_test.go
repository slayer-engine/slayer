package trace

import (
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// roomPart is one sheet of the test room: its middle and its sizes, in
// metres.
type roomPart struct{ middle, size maths.Vec }

// roomShell is the test room but for its window wall: a white box six
// metres square and three high, its sheets a tenth of a metre thick,
// the floor at nought. Picked: a room the size of a small hall.
var roomShell = []roomPart{
	{maths.V(0, -0.05, 0), maths.V(6.2, 0.1, 6.2)},
	{maths.V(0, 3.05, 0), maths.V(6.2, 0.1, 6.2)},
	{maths.V(3.05, 1.5, 0), maths.V(0.1, 3.2, 6.2)},
	{maths.V(-3.05, 1.5, 0), maths.V(0.1, 3.2, 6.2)},
	{maths.V(0, 1.5, 3.05), maths.V(6.2, 3.2, 0.1)},
}

// windowWall is the room's wall at z of minus three, round a window a
// metre square whose sill is a metre and a half up.
var windowWall = []roomPart{
	{maths.V(-1.8, 1.5, -3.05), maths.V(2.6, 3.2, 0.1)},
	{maths.V(1.8, 1.5, -3.05), maths.V(2.6, 3.2, 0.1)},
	{maths.V(0, 0.7, -3.05), maths.V(1, 1.6, 0.1)},
	{maths.V(0, 2.8, -3.05), maths.V(1, 0.6, 0.1)},
}

// windowPlug is the sheet that shuts the window.
var windowPlug = roomPart{maths.V(0, 2, -3.05), maths.V(1, 1, 0.1)}

// throughTheWindow is the way toward a sun outside the window wall and
// half as high again as it is far: its light comes in through the
// window and lands on the floor from z of nought to two.
var throughTheWindow = maths.V(0, 0.5, -1).Unit()

// whiteRoom is the test room of white sheets, its window open or shut,
// lit by a sun of one through it or by nothing, with bounces as given.
func whiteRoom(t *testing.T, open, sunlit bool, bounces int) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	parts := append(append([]roomPart{}, roomShell...), windowWall...)
	if !open {
		parts = append(parts, windowPlug)
	}
	for _, part := range parts {
		world.Add(thing.Thing{Shape: aSheet(t, part.size), Material: matte,
			Motion: resting(part.middle)})
	}
	if sunlit {
		world.Lamp(thing.Sun(throughTheWindow, maths.Grey(1)))
	}
	world.Bounces = bounces
	return world
}

// roomSeeds is how many pixels' seeds a point of the room is read over:
// picked, so the ceiling's few legs that find the sunlit floor are many.
const roomSeeds = 64

// meanAt is the mean green, over roomSeeds seeds, of the light a look
// from the middle of the room straight at a point brings back, and
// whether every one of them was black.
func meanAt(scene *staged, from, to maths.Vec) (float64, bool) {
	sum, black := 0.0, true
	for seed := range roomSeeds {
		seen := look{ray: maths.Ray{At: from, Dir: to.Sub(from).Unit()},
			shifted: true, seed: uint32(seed), parts: wholeLook}
		light := shade(scene, seen).Light()
		sum += light.G
		black = black && light == (maths.Light{})
	}
	return sum / roomSeeds, black
}

// roomMiddle is where the room's looks start from, and ceilingPoint and
// sunlitFloor the points they read: one the sun cannot reach, one it
// lands on.
var (
	roomMiddle   = maths.V(1, 1.5, 1)
	ceilingPoint = maths.V(1.5, 3, 1)
	sunlitFloor  = maths.V(0, 0, 1)
)

// A white room lit through one window is brighter on its ceiling, where
// the sun does not reach, with a bounce than with none: with none the
// ceiling is black, and with one it takes the light off the sunlit floor.
// The ceiling stays darker than the floor it is lit by: light is not
// made by bouncing.
func TestABounceLightsAWhiteRoomWhereTheSunDoesNotReach(t *testing.T) {
	none, black := meanAt(stage(whiteRoom(t, true, true, 0), 0),
		roomMiddle, ceilingPoint)
	if !black || none != 0 {
		t.Fatalf("with no bounce the ceiling has %v", none)
	}
	scene := stage(whiteRoom(t, true, true, 1), 0)
	once, _ := meanAt(scene, roomMiddle, ceilingPoint)
	floor, _ := meanAt(scene, roomMiddle, sunlitFloor)
	if !(once > 0) || !(once < floor) {
		t.Errorf("with a bounce the ceiling has %v and the sunlit floor %v",
			once, floor)
	}
}

// Energy is not made: a closed white box lit by nothing stays black with
// bounces, every pixel of a picture from inside it.
func TestAClosedWhiteBoxLitByNothingStaysBlack(t *testing.T) {
	world := whiteRoom(t, false, false, mostTestBounces)
	eye := lookingAt(roomMiddle, ceilingPoint.Add(maths.V(-2, -2, -2)))
	drawn := sampled(world, eye, film.Pinhole{Wide: 90 * maths.Degree}, 0,
		16, 16, 2)
	for at, pixel := range drawn.Pix {
		if pixel.Light() != (maths.Light{}) {
			t.Fatalf("pixel %d of a box lit by nothing is %v", at,
				pixel.Light())
		}
	}
}

// mostTestBounces is the bounces the black box is drawn with: two, so
// a leg's own legs are asked as well.
const mostTestBounces = 2

// Anti: the same box with its window open to a sun is not black inside,
// so the test above can see light where there is some.
func TestAnOpenBoxUnderASunIsNotBlack(t *testing.T) {
	scene := stage(whiteRoom(t, true, true, 1), 0)
	if lit, black := meanAt(scene, roomMiddle, ceilingPoint); black ||
		!(lit > 0) {
		t.Errorf("the open room's ceiling is %v", lit)
	}
}

// With no bounces a look gathers the sky alone, by the exact path the
// tracer took before bounces; with a bounce it gathers off surfaces too,
// but not inside water or glass, and a leg past its last bounce gathers
// the sky alone along legLooks looks.
func TestOnlyALookWithABounceLeftGathersOffSurfaces(t *testing.T) {
	seen := look{shifted: true, parts: wholeLook}
	if how := stage(whiteRoom(t, true, true, 0), 0).gatheringOf(seen); how.from != nil {
		t.Error("a look gathers off surfaces with no bounces")
	}
	scene := stage(whiteRoom(t, true, true, 1), 0)
	if scene.gatheringOf(seen).from == nil {
		t.Error("a look with a bounce gathers the sky alone")
	}
	inside := seen
	inside.holding = 1
	if scene.gatheringOf(inside).from != nil {
		t.Error("a look inside a medium gathers off surfaces")
	}
	leg := seen.leg(maths.Ray{Dir: maths.Up}, 0)
	if how := scene.gatheringOf(leg); how.from != nil ||
		how.looks != legLooks {
		t.Errorf("a leg past its last bounce gathers %+v", how)
	}
}

// A gathering's leg finds the first thing that would block a shadow
// ray, past a pane, where first finds the pane.
func TestALegPassesAPaneToTheSurfaceBehind(t *testing.T) {
	scene := stage(glazed(t, floatPane(t)), 0)
	down := maths.Ray{At: maths.V(0, 5, 0), Dir: maths.Up.Neg()}
	pane, found := scene.crowd.first(down, 0)
	if !found || !(pane.dist < 4) {
		t.Fatalf("first met %v at %v", found, pane.dist)
	}
	floor, found := scene.crowd.blocker(down)
	if !found || !within(floor.dist, 5, 1e-9) {
		t.Errorf("the blocker is at %v (found %v), want the floor at 5",
			floor.dist, found)
	}
}
