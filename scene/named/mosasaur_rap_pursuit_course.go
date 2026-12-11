package named

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// The first shot follows the blocking clip. Centres and velocities
// below are in reef metres and metres/second on the same 45-second clock.
const rapPursuitCut = 5.6

type rapCourseKey struct {
	at               float64
	centre, velocity maths.Vec
}

var rapPredatorKeys = []rapCourseKey{
	{rapPursuitCut, rapFastPredator(rapPursuitCut), maths.V(3.05, 0, 0)},
	{10, maths.V(221, -4.9, 255), maths.V(.5, -.1, -2.8)},
	{16, maths.V(205, -5.5, 250), maths.V(-3.9, 0, .18)},
	{21, maths.V(187, -5.0, 251), maths.V(-2.5, .1, 1.3)},
	{25, maths.V(182, -4.6, 259), maths.V(.8, .05, 2.5)},
	{31, maths.V(200, -5.0, 258), maths.V(3.7, -.12, -.25)},
	{37, maths.V(221, -5.2, 262), maths.V(2.6, .15, 1.4)},
	{41, maths.V(224, -4.5, 269), maths.V(-1.2, .05, 1.8)},
	{45, maths.V(214, -4.8, 272), maths.V(-3, -.1, -.15)},
}

var rapSchoolKeys = []rapCourseKey{
	{rapPursuitCut, rapFastSchool(rapPursuitCut), maths.V(3.25, 0, .25)},
	{9, maths.V(228, -4.2, 253), maths.V(-1.2, -.1, -3)},
	{16, maths.V(198, -4.6, 249), maths.V(-4, .1, .2)},
	{19, maths.V(180.5, -3.9, 247), maths.V(-3, -.1, 1.1)},
	{23, maths.V(177, -4.0, 254), maths.V(-.6, .1, 3)},
	{26, maths.V(183, -3.6, 264), maths.V(3.7, 0, 1)},
	{31, maths.V(207, -4.0, 259), maths.V(3.2, -.1, -.1)},
	{36, maths.V(224, -4.1, 260), maths.V(3.3, .2, 1.4)},
	{39, maths.V(232, -3.6, 269), maths.V(.3, 0, 3.4)},
	{42, maths.V(223, -3.8, 276), maths.V(-3.8, -.1, .6)},
	{45, maths.V(206, -4.0, 275), maths.V(-4, 0, -1)},
}

// Hermite interpolation preserves the authored tangent through each turn.
// Extend the final tangent for facing queries straddling the last sample.
func rapCourseCentre(keys []rapCourseKey, seconds float64) maths.Vec {
	for i := 1; i < len(keys); i++ {
		a, b := keys[i-1], keys[i]
		if seconds <= b.at {
			dt := b.at - a.at
			u := (seconds - a.at) / dt
			v := 1 - u
			return a.centre.Scale(v * v * (1 + 2*u)).Add(b.centre.Scale(u * u * (3 - 2*u))).
				Add(a.velocity.Scale(dt * u * v * v)).Add(b.velocity.Scale(-dt * u * u * v))
		}
	}
	end := keys[len(keys)-1]
	return end.centre.Add(end.velocity.Scale(seconds - end.at))
}

// rapFilmPredator returns the predator world centre along the continuous film course at seconds.
func rapFilmPredator(seconds float64) maths.Vec {
	if seconds <= rapPursuitCut {
		return rapFastPredator(seconds)
	}
	return rapCourseCentre(rapPredatorKeys, seconds)
}

// rapFilmSchool returns the quarry school centre along the continuous film course at seconds.
func rapFilmSchool(seconds float64) maths.Vec {
	if seconds <= rapPursuitCut {
		return rapFastSchool(seconds)
	}
	centre := rapCourseCentre(rapSchoolKeys, seconds)
	// The shoal rises over the muzzle on the two tight crossing passes.
	centre.Y += .70 * (rapPulse(seconds, 10, 13.7, 17) + rapPulse(seconds, 29, 32.8, 36))
	return centre
}

// rapFilmPredatorPose returns the predator centre, orientation and swim pose at seconds.
func rapFilmPredatorPose(seconds float64) (maths.Vec, maths.Orientation, manufacture.MosasaurSkinPose) {
	if seconds <= rapPursuitCut {
		return rapFastPredatorPose(seconds)
	}
	centre := rapFilmPredator(seconds)
	travel := rapFilmPredator(seconds + .025).Sub(rapFilmPredator(seconds - .025))
	incoming := centre.Sub(rapFilmPredator(seconds - .25))
	outgoing := rapFilmPredator(seconds + .25).Sub(centre)
	bend := math.Atan2(incoming.X*outgoing.Z-incoming.Z*outgoing.X,
		incoming.X*outgoing.X+incoming.Z*outgoing.Z)
	turn := maths.Smooth(5.6, 6.1, seconds) * max(-.78, min(.78, 4*bend))
	burst := maths.Smooth(3.2, 5.9, travel.Len()/.05)
	extra := .55*maths.Smooth(12, 18, seconds) + .72*maths.Smooth(25, 32, seconds) + .52*maths.Smooth(32, 37, seconds)
	pose := manufacture.MosasaurSkinPose{
		Stroke: manufacture.MosasaurTailStroke, TailRearTrim: true, BodyWave: 1,
		PectoralBlend: .16 * math.Abs(turn), Steer: turn, Amplitude: .52 + .11*burst,
		Phase: .9 + 2*math.Pi*(.73*seconds+.66+extra),
	}
	return centre, reefFishFacing(travel, .28*turn+.080*math.Sin(pose.Phase-.5)), pose
}

// rapFilmSchoolMember returns the position of school member index at seconds in the film course.
func rapFilmSchoolMember(seconds float64, index int) maths.Vec {
	if seconds <= rapPursuitCut {
		return rapFastSchoolMember(seconds, index)
	}
	clock := seconds - .028*float64(index%7)
	scatter := max(rapPulse(clock, 16, 17.6, 20), rapPulse(clock, 24, 26.5, 29),
		rapPulse(clock, 36, 38.6, 41.5))
	return rapPursuitMemberAt(seconds, clock, index, rapFilmSchool, scatter)
}
