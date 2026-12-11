package set

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// Shot is one camera made ready to render: its name and title, where its
// eye stands and which way it faces, and the lens it sees through.
type Shot struct {
	name, title  string
	eye          maths.Subspace
	focus        maths.Vec
	lens         film.Pinhole
	optics       CameraOptics
	initialMedia [maxCameraInitialMedia]Clear
	mediaCount   int
}

// Name is the camera's key in the set file.
func (shot Shot) Name() string { return shot.name }

// Title is what the set file calls the camera for people.
func (shot Shot) Title() string { return shot.title }

// Eye is where the camera stands and which way it faces, in the world's space.
func (shot Shot) Eye() maths.Subspace { return shot.eye }

// Focus is the authored look_at or point_to anchor in native world space.
func (shot Shot) Focus() maths.Vec { return shot.focus }

// Lens is what the camera sees through: a film.Pinhole as wide as the
// camera says, or of no width where it says none and the film's lens is
// used.
func (shot Shot) Lens() film.Pinhole { return shot.lens }

// Optics is the authored gate and lens geometry, when the camera says it.
func (shot Shot) Optics() (CameraOptics, bool) {
	return shot.optics, shot.optics.Projection() != ""
}

// InitialMedia is the ordered, explicitly authored clear material stack
// containing this camera. The returned slice is independent of the set.
func (shot Shot) InitialMedia() []Clear {
	return slices.Clone(shot.initialMedia[:shot.mediaCount])
}

// packedMedia copies media into a fixed array, keeping its order.
func packedMedia(media []Clear) (packed [maxCameraInitialMedia]Clear) {
	copy(packed[:], media)
	return packed
}

// how wide a camera's own lens may be, in degrees, as a film's may
const (
	narrowestLens = 0.01 // defined: the film's narrowest
	widestLens    = 179  // defined: the film's widest, short of a half turn
)

// pinhole is the lens the camera says, as wide as it says in radians, or of
// no width.
func (shooting camera) pinhole() film.Pinhole {
	return film.Pinhole{Wide: shooting.wide * maths.Degree}
}

// Where says where an asset stands, in the world's space. The set file names
// its assets but does not place them yet, so whoever builds the scene
// answers this, and false means there is no such asset.
type Where func(asset string) (maths.Vec, bool)

// Ground says how high the ground the picture draws stands at a place, in
// the world's space: x east and z south, the height in the world's own up,
// and false where there is no ground there. A camera that says
// standoff_over: ground stands over this, wherever it stands.
type Ground func(x, z float64) (float64, bool)

// What a camera's standoff_z is a height over: the thing it stands off, or
// the ground where the camera stands.
const (
	standoffThing  = "thing"
	standoffGround = "ground"
)

// Shots is every camera the set asks for, made ready to render, in the
// order the set file gives them.
func (s Set) Shots(where Where) ([]Shot, error) {
	return s.shots(where, nil, false)
}

// ShotsOver is Shots, with a camera that says standoff_over: ground
// standing over the ground where it stands, as a person's eye is.
func (s Set) ShotsOver(where Where, ground Ground) ([]Shot, error) {
	return s.shots(where, ground, false)
}

// StaticShots resolves cameras that need no posed native subject.
func (s Set) StaticShots(where Where) ([]Shot, error) {
	return s.shots(where, nil, true)
}

// StaticShotsOver is StaticShots, with its cameras stood as ShotsOver does.
func (s Set) StaticShotsOver(where Where, ground Ground) ([]Shot, error) {
	return s.shots(where, ground, true)
}

// shots resolves authored cameras in order using the available ground and placements.
func (s Set) shots(where Where, ground Ground, skipFace bool) ([]Shot,
	error) {
	shots := make([]Shot, 0, len(s.cameras))
	for _, each := range s.cameras {
		if skipFace && each.face != nil {
			continue
		}
		shot, err := each.shot(where, ground)
		if err != nil {
			return nil, fmt.Errorf("camera %s: %w", each.name, err)
		}
		shots = append(shots, shot)
	}
	return shots, nil
}

// Cameras is every camera's name, in the order the set file gives them.
func (s Set) Cameras() []string {
	names := make([]string, 0, len(s.cameras))
	for _, each := range s.cameras {
		names = append(names, each.name)
	}
	return names
}

// Shot is the camera of a name, made ready to render. It refuses a name
// the set has no camera by.
func (s Set) Shot(name string, where Where) (Shot, error) {
	return s.ShotOver(name, where, nil)
}

// ShotOver is Shot, with its camera stood as ShotsOver stands its cameras.
func (s Set) ShotOver(name string, where Where, ground Ground) (Shot,
	error) {
	for _, each := range s.cameras {
		if each.name == name {
			shot, err := each.shot(where, ground)
			if err != nil {
				return Shot{}, fmt.Errorf("camera %s: %w", name, err)
			}
			return shot, nil
		}
	}
	return Shot{}, fmt.Errorf("the set has no camera %s", name)
}

// noMoves is the count of moves of a camera that does not move. It is
// defined as zero.
const noMoves = 0

// shot stands the camera off the asset it is placed from and faces it
// toward the asset it points to, tipped up from level; or stands it at
// its place, facing the place it looks at. Its standoff_z is its height over
// the asset it stands off, unless it says standoff_over: ground, and there is
// ground, when it is its height over the ground where it stands.
func (shooting camera) shot(where Where, ground Ground) (Shot, error) {
	if shooting.face != nil {
		return Shot{}, fmt.Errorf("face camera requires native subject staging")
	}
	if shooting.body != "" {
		return Shot{}, fmt.Errorf("body-local coordinates require world-frame staging")
	}
	if shooting.relative != nil || len(shooting.moves) > noMoves {
		return Shot{}, fmt.Errorf("moves, or stands at a place set by a " +
			"thing, which a shot does not make yet")
	}
	if shooting.at != nil {
		return shooting.standing()
	}
	base, found := where(shooting.from)
	if !found {
		return Shot{}, fmt.Errorf(
			"stands off %q, which is not on the set", shooting.from)
	}
	target, found := where(shooting.pointTo)
	if !found {
		return Shot{}, fmt.Errorf("points to %q, which is not on "+
			"the set", shooting.pointTo)
	}
	eye := shooting.overGround(base.Add(fromMap(shooting.standoff)), ground)
	ahead, heading, err := facing(eye, target, shooting.alpha)
	if err != nil {
		return Shot{}, err
	}
	return Shot{
		name:         shooting.name,
		title:        shooting.title,
		focus:        target,
		initialMedia: packedMedia(shooting.initialMedia),
		mediaCount:   len(shooting.initialMedia),
		eye: maths.Subspace{
			Origin: eye,
			Orientation: maths.LookAtUp(eye, eye.Add(ahead),
				upFor(ahead, heading)),
		},
		lens:   shooting.pinhole(),
		optics: shooting.optics,
	}, nil
}

// overGround is the eye of a camera that says standoff_over: ground, stood
// at its standoff_z over the ground where it is, and the eye as it was for
// any other camera, or where there is no ground under it.
func (shooting camera) overGround(eye maths.Vec, ground Ground) maths.Vec {
	if shooting.over != standoffGround || ground == nil {
		return eye
	}
	if height, found := ground(eye.X, eye.Z); found {
		eye.Y = height + shooting.standoff[2]
	}
	return eye
}

// standing stands the camera at its place, facing the place it looks at.
// Looking straight up or down, or at where it stands, gives no heading.
func (shooting camera) standing() (Shot, error) {
	return shooting.fixedEye(fromMap(*shooting.at), fromMap(*shooting.lookAt))
}

// fixedEye constructs the shot from resolved eye and aim points and the camera settings.
func (shooting camera) fixedEye(eye, look maths.Vec) (Shot, error) {
	ahead := look.Sub(eye)
	var turn maths.Orientation
	if shooting.up != nil {
		up := fromMap(*shooting.up)
		if ahead.Len() == 0 {
			return Shot{}, fmt.Errorf("looks at where it stands")
		}
		back := ahead.Neg().Unit()
		right := up.Cross(back)
		if right.Len() <= 1e-10 {
			return Shot{}, fmt.Errorf("looks parallel to its up direction, so its roll is undefined")
		}
		right = right.Unit()
		turn = maths.Orientation{X: right, Y: back.Cross(right), Z: back}
	} else {
		across := ahead
		across.Y = 0
		if across.Len() == 0 {
			return Shot{}, fmt.Errorf("looks straight up or down, or at " +
				"where it stands, so it has no heading")
		}
		turn = maths.LookAtUp(eye, look, upFor(ahead, across.Unit()))
	}
	return Shot{
		name:         shooting.name,
		title:        shooting.title,
		focus:        look,
		initialMedia: packedMedia(shooting.initialMedia),
		mediaCount:   len(shooting.initialMedia),
		eye: maths.Subspace{
			Origin:      eye,
			Orientation: turn,
		},
		lens:   shooting.pinhole(),
		optics: shooting.optics,
	}, nil
}

// fromMap turns a set file's metres, which run as a map's do (x east, y
// north, z up), into the world's space, which is y up and right handed, so
// north is its minus z.
//
// north is taken from nought rather than turned about, so a file's
// nought is the world's nought and never minus nought, which an angle
// worked from it could tell apart.
func fromMap(metres [3]float64) maths.Vec {
	return maths.V(metres[0], metres[2], 0-metres[1])
}

// facing is the way an eye at from looks, ahead: toward to across the
// ground, its heading, then tipped up from level by alpha degrees.
// Standing straight above or below what it points to gives no heading.
func facing(from, to maths.Vec, alpha float64) (ahead, heading maths.Vec,
	err error,
) {
	across := to.Sub(from)
	across.Y = 0
	if across.Len() == 0 {
		return maths.Vec{}, maths.Vec{}, fmt.Errorf(
			"stands straight above or below what it points to, " +
				"so it has no heading")
	}
	heading = across.Unit()
	tip := alpha * math.Pi / 180
	ahead = heading.Scale(math.Cos(tip)).Add(maths.V(0, math.Sin(tip), 0))
	return ahead, heading, nil
}

// upFor is which way is up for an eye facing ahead: the world's up, except
// for an eye looking straight up or down, whose up is its heading.
func upFor(ahead, heading maths.Vec) maths.Vec {
	up := maths.V(0, 1, 0)
	if math.Abs(ahead.Unit().Dot(up)) > 1-1e-9 {
		return heading
	}
	return up
}
