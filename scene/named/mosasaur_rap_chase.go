package named

import (
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// rapPulse returns a smooth [0, 1] pulse rising over [rise, hold] and falling over [hold, release].
func rapPulse(at, rise, hold, release float64) float64 {
	return maths.Smooth(rise, hold, at) * (1 - maths.Smooth(hold, release, at))
}

// rapChaseAmount returns the peak pursuit intensity at seconds across the musical bursts.
func rapChaseAmount(seconds float64) float64 {
	return max(rapPulse(seconds, 0, 1.5, 4.0), rapPulse(seconds, 6.8, 8.7, 11.3),
		rapPulse(seconds, 16.65, 17.68, 19.9), rapPulse(seconds, 22.6, 25, 29.5),
		rapPulse(seconds, 35.0, 37.35, 40.1))
}

// rapStrokePhase advances the base reef stroke phase with extra pursuit bursts at seconds.
func rapStrokePhase(seconds float64, stroke manufacture.MosasaurStroke) float64 {
	base := reefMosasaurPose(time.Duration(seconds*float64(time.Second)), stroke, 0).Phase
	extra := .57*maths.Smooth(.1, 3.3, seconds) + .60*maths.Smooth(7, 10.8, seconds) +
		.45*maths.Smooth(16.7, 19.5, seconds) + .76*maths.Smooth(22.6, 28.6, seconds) +
		.42*maths.Smooth(35.2, 39.7, seconds)
	return base + 2*math.Pi*extra
}

// rapSwimCourse returns the mosasaur world centre along the rap swim course at seconds.
func rapSwimCourse(seconds float64) maths.Vec {
	seconds = max(0, seconds)
	surge := .92*maths.Smooth(.02, 3.65, seconds) +
		1.58*maths.Smooth(6.6, 11.0, seconds) + .95*maths.Smooth(16.65, 20.1, seconds) +
		2.37*maths.Smooth(22.5, 28.4, seconds) + 1.22*maths.Smooth(34.9, 39.8, seconds)
	dive := .48*rapPulse(seconds, 5.6, 8.1, 12.1) + .67*rapPulse(seconds, 22.4, 25.6, 31)
	turn := .78*rapPulse(seconds, 6.4, 9.2, 14.2) - .98*rapPulse(seconds, 21.2, 25.5, 29.8) +
		.68*rapPulse(seconds, 34.7, 37.7, 41.1)
	return maths.V(191.0+.33*seconds+surge, -5.02-dive+.20*math.Sin(.28*seconds),
		257.35+1.06*math.Sin(.21*seconds-.22)+turn)
}

// rapCourseYaw returns the horizontal heading yaw angle in radians along the rap swim course.
func rapCourseYaw(seconds float64) float64 {
	travel := rapSwimCourse(seconds + .045).Sub(rapSwimCourse(seconds - .045))
	return -math.Atan2(travel.Z, travel.X)
}

// rapQuarryCentre returns the quarry shoal world centre relative to the predator at seconds.
func rapQuarryCentre(seconds float64) maths.Vec {
	approach := rapChaseAmount(seconds)
	dart := rapPulse(seconds, 17.45, 17.82, 19.10) + rapPulse(seconds, 26.4, 27.16, 28.9)
	lead := maths.V(8.35-1.25*approach+1.15*dart, .61+.60*dart, .70+1.50*dart)
	// The shoal anticipates the broad sweep and slides to the camera side
	// when it darts. Its nearest members still clear the snout.
	heading := maths.Rotation(maths.Up, rapCourseYaw(seconds+.45))
	return rapSwimCourse(seconds).Add(heading.Out(lead))
}

// rapQuarryPlacement returns the quarry shoal subspace and facing orientation at seconds.
func rapQuarryPlacement(seconds float64, scale float64) maths.Subspace {
	centre := rapQuarryCentre(seconds)
	travel := rapQuarryCentre(seconds + .045).Sub(rapQuarryCentre(seconds - .045))
	return maths.NewSubspace(centre, reefFishFacing(travel, .13*math.Sin(2.3*seconds)), scale)
}

// poseRapGazeToward blends the mosasaur head and eye gaze between the camera and quarry.
func poseRapGazeToward(pose manufacture.MosasaurSkinPose, centre maths.Vec, heading maths.Orientation,
	eye maths.Subspace, wide, seconds float64, quarry maths.Vec,
) manufacture.MosasaurSkinPose {
	from := centre.Add(heading.Out(maths.V(4.09, .096, .23)))
	direction := eye.Origin.Sub(from).Unit()
	chase := .80 * rapChaseAmount(seconds) * maths.Smooth(48*maths.Degree, 66*maths.Degree, wide)
	direction = direction.Scale(1 - chase).Add(quarry.Sub(from).Unit().Scale(chase))
	toward := heading.In(direction)
	side := math.Copysign(1, toward.Z)
	forward := math.Atan2(toward.X, math.Abs(toward.Z)) - .2475
	pose.HeadYaw = max(-.26, min(.26, side*.43*forward))
	pose.GazeForward = max(-.36, min(.36, forward-side*pose.HeadYaw))
	lift := math.Atan2(toward.Y, math.Hypot(toward.X, toward.Z)) - .192
	pose.GazeLift = max(-.18, min(.18, lift))
	return pose
}
