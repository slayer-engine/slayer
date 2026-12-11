package session

// The ground the picture draws. Where the set asks made ground, the
// surface drawn is the made mesh, and it stands off the survey's own
// samples by more than a person is tall where beds and flutes are cut. A
// thing founded on the ground, written with east and north and no height of
// its own, stands on the made surface, so it is read from the mesh and not
// from the survey. So is a camera that says it stands over the ground.
//
// The made ground is laid as the camera sees it, and a camera may stand
// where the ground puts it. So the ground is laid in steps: the east and
// north of everything are taken first, and the camera is worked over the
// survey's heights, for as much as the ground needs of it; then the ground
// is laid, and every height after is the made ground's, the camera's again
// among them. A camera that moved far, or turned far, is laid for once more.

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/scrith/mesh"
)

// The numbers the drawn ground is read by.
const (
	// drawnClearance is how far over the made ground's highest point, and
	// under its lowest, a downward ray is begun and ended, metres. Defined
	// as a metre: more than the rounding of the mesh and less than any
	// ground.
	drawnClearance = 1.0
	// settledReport is the least a camera moves, metres, or turns, radians,
	// for the tally to say so: a centimetre, or a hundredth of a radian.
	// Picked: the finest the made ground is cut.
	settledReport = madeFinest
	// relayMoved and relayTurned are how far a camera may move, metres, and
	// turn, radians, once it stands over the made ground before the ground
	// is laid again for where it stands: a metre, and about half a degree.
	// Picked: more, and the view's edge may leave what was cut finely.
	relayMoved, relayTurned = 1.0, 0.01
	// edgeShare is how far outside the mesh a place is still on the ground,
	// as a share of the survey's spacing: the half that its nearest sample
	// is within. Defined.
	edgeShare = 0.5
)

// settling is how far a camera moved, metres, and how far it turned, radians,
// once it stood over the made ground the ground was laid for it over.
type settling struct{ moved, turned float64 }

// relay is whether the camera moved or turned far enough for the ground to
// be laid again for where it stands.
func (moved settling) relay() bool {
	return moved.moved >= relayMoved || moved.turned >= relayTurned
}

// drawnAt is the height over the floor of the made ground at a place of
// the scene's frame, x east and z south, and false where no made ground is
// laid or none stands under the place. A place within half a spacing
// outside the mesh, which the survey's nearest sample still holds, has the
// height of the nearest place on its edge, so the ground is one surface
// across the edge. A place a flight of terraces holds is on its tread.
func (stage *staging) drawnAt(x, z float64) (float64, bool) {
	if level, on := stage.terracedAt(x, z); on {
		return level, true
	}
	if stage.drawn == nil {
		return 0, false
	}
	_, _, step := stage.ground.Size()
	box := stage.drawn.Bounds()
	reach := edgeShare * step
	if x < box.Min.X-reach || x > box.Max.X+reach ||
		z < box.Min.Z-reach || z > box.Max.Z+reach {
		return 0, false
	}
	x = math.Max(box.Min.X, math.Min(box.Max.X, x))
	z = math.Max(box.Min.Z, math.Min(box.Max.Z, z))
	top := box.Max.Y + drawnClearance
	ray := maths.NewRay(maths.V(x, top, z), maths.V(0, -1, 0))
	along, met := stage.drawn.Hit(ray, 0, top-box.Min.Y+drawnClearance)
	if !met {
		return 0, false
	}
	return top - along, true
}

// drawnOn keeps the made ground just laid as the ground the picture draws,
// and works the set's camera again over it, which the ground was laid for
// where it stood over the survey. It says how far the camera moved and
// turned.
func (stage *staging) drawnOn(laid *mesh.Mesh, was strategies.Eye) (settling,
	error) {
	stage.drawn = laid
	stage.sight = nil
	now, err := stage.seen()
	if err != nil {
		return settling{}, err
	}
	before, after := was.Place, now.Place
	ahead := before.Orientation.Out(maths.V(0, 0, -1)).Dot(
		after.Orientation.Out(maths.V(0, 0, -1)))
	return settling{moved: after.Origin.Sub(before.Origin).Len(),
		turned: math.Acos(math.Max(-1, math.Min(1, ahead)))}, nil
}

// withSettled is what the tally says of the ground with how far the camera
// moved once the ground was laid, where it moved enough to say.
func withSettled(said string, moved settling) string {
	if moved.moved < settledReport && moved.turned < settledReport {
		return said
	}
	return said + fmt.Sprintf("; the camera the ground was laid for moved "+
		"%.2f m and turned %.2f degrees once it stood over the made ground",
		moved.moved, moved.turned/maths.Degree)
}

// withRelaid is what the tally says of a ground laid again for where the
// camera stood, and how far the camera moved after that.
func withRelaid(moved settling) string {
	return fmt.Sprintf("; the ground was laid again for where it stood, "+
		"and it moved %.2f m and turned %.2f degrees", moved.moved,
		moved.turned/maths.Degree)
}
