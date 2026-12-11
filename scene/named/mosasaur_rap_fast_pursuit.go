package named

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// rapFastPredator returns the predator centre for the fast pursuit study at seconds.
func rapFastPredator(seconds float64) maths.Vec {
	return maths.V(188+3.05*seconds+5.0*maths.Smooth(.30, 3.35, seconds)+
		1.2*maths.Smooth(2.6, 3.95, seconds),
		-5.25-.65*maths.Smooth(.2, 2.15, seconds)+1.12*maths.Smooth(2.7, 4.45, seconds),
		258.1-.85*maths.Smooth(.2, 2.25, seconds)+4.0*maths.Smooth(2.45, 4.6, seconds))
}

// rapFastSchool returns the school centre for the fast pursuit study at seconds.
func rapFastSchool(seconds float64) maths.Vec {
	return maths.V(200.3+3.25*seconds+4.2*maths.Smooth(2.55, 3.50, seconds)+
		1.25*maths.Smooth(3.75, 5.2, seconds),
		-5.40+1.65*maths.Smooth(2.46, 3.38, seconds)-.55*maths.Smooth(3.72, 5.32, seconds),
		257.3+.25*seconds+4.6*maths.Smooth(2.40, 3.45, seconds)-2.7*maths.Smooth(3.5, 5.15, seconds))
}

// rapFastPredatorPose returns the predator centre, orientation and tail-drive pose at seconds.
func rapFastPredatorPose(seconds float64) (maths.Vec, maths.Orientation, manufacture.MosasaurSkinPose) {
	centre := rapFastPredator(seconds)
	travel := rapFastPredator(seconds + .025).Sub(rapFastPredator(seconds - .025))
	turn := .63*rapPulse(seconds, 2.30, 3.01, 4.20) - .52*rapPulse(seconds, 3.77, 4.51, 5.28)
	burst := maths.Smooth(3.2, 5.9, travel.Len()/.05)
	pose := manufacture.MosasaurSkinPose{
		Stroke: manufacture.MosasaurTailStroke, TailRearTrim: true, BodyWave: 1,
		Phase:     2*math.Pi*(.73*seconds+.66*maths.Smooth(.46, 3.62, seconds)) + .9,
		Amplitude: .52 + .11*burst, Steer: turn,
	}
	heading := reefFishFacing(travel, .28*turn+.080*math.Sin(pose.Phase-.5))
	return centre, heading, pose
}

// rapFastSchoolMember returns the position of school member index at seconds in fast pursuit.
func rapFastSchoolMember(seconds float64, index int) maths.Vec {
	// Nearby fish react first; fish deeper in the ball cross later.
	clock := seconds - .028*float64(index%7)
	return rapPursuitMemberAt(seconds, clock, index, rapFastSchool, rapPulse(clock, 2.33, 3.18, 4.56))
}

// rapPursuitMemberAt places school member index around course(clock) with scatter dispersion.
func rapPursuitMemberAt(seconds, clock float64, index int, course func(float64) maths.Vec, scatter float64) maths.Vec {
	n := float64(index)
	school := course(clock)
	travel := course(clock + .025).Sub(course(clock - .025))
	facing := reefFishFacing(travel, 0)
	angle := n*2.399963 + .13*math.Sin(5.2*seconds+n)
	radius := math.Sqrt((n + .5) / 23)
	lateral := radius*(1.23+1.5*scatter)*math.Cos(angle) +
		(.10+.14*scatter)*math.Sin(14*seconds+n*1.4)
	offset := maths.V((float64(index%7)-3)*(.40+.18*scatter),
		radius*(.61+.54*scatter)*math.Sin(angle), lateral)
	return school.Add(facing.Out(offset))
}

// rapFastPursuitCamera returns the elevated three-quarter camera placement and field of view.
func rapFastPursuitCamera(seconds float64) (maths.Subspace, float64) {
	// An elevated three-quarter view separates the lateral stroke from
	// the trajectory of the root. The reef moves beneath it.
	from := maths.V(197+2.8*seconds+2.5*maths.Smooth(2.6, 4.5, seconds),
		5.4, 271.6+.36*seconds)
	target := maths.V(194.9+3.6*seconds+2.0*maths.Smooth(.3, 4.2, seconds), -5.3, 258.5+.65*seconds)
	wide := (86 - 12*rapPulse(seconds, .5, 2.45, 4.75)) * maths.Degree
	return maths.NewSubspace(from, maths.LookAt(from, target), 1), wide
}
