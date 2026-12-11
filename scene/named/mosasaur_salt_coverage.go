package named

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// These angles use the same course and master time as saltPerformanceCamera.
// Keep that original camera as the input to saltPerformanceGaze.
func saltSurfaceCoverageCamera(seconds float64) (maths.Subspace, float64, float64) {
	// The steeper north-side rail keeps the horizon out of the picture and
	// separates the strongest solar reflection from the pursuit.
	return saltCoverageCamera(seconds, 4.2, 9, -6, .20, -2.7, .85, .70, 91)
}

// saltUnderwaterCoverageCamera returns the underwater side-tracking camera for Salt coverage.
func saltUnderwaterCoverageCamera(seconds float64) (maths.Subspace, float64, float64) {
	return saltOppositeCoverageCamera(seconds, -2.4, 12, -4, .24, -.35, 94)
}

// saltGlowCoverageCamera returns the low reef-grazing camera for bioluminescent Salt coverage.
func saltGlowCoverageCamera(seconds float64) (maths.Subspace, float64, float64) {
	// Come alongside through the early kelp gap, then ease astern to
	// hold the wake while leaving room below the animal for the reef.
	along := -3.0 + 4*maths.Smooth(1.7, 3.85, seconds)*(1-maths.Smooth(4.35, 6.15, seconds))
	return saltOppositeCoverageCamera(seconds, -6.4, 8.5, along, .02, -2, 98)
}

// saltOppositeCoverageCamera computes a camera tracking opposite the edited Salt cut.
func saltOppositeCoverageCamera(seconds, height, lateral, along, schoolShare, aimLift, degrees float64) (maths.Subspace, float64, float64) {
	centre := rapFilmPredator(seconds)
	quarry := saltSchoolCentre(seconds).Sub(centre)
	lookAhead := seconds + .10
	quarryAhead := saltSchoolCentre(lookAhead).Sub(rapFilmPredator(lookAhead))
	// Start across the chase from the edited cut, then bank gradually
	// around the outside of the turn so the shoal stays ahead of the lens.
	yaw := .16*maths.Smooth(1.7, 3.5, seconds) -
		.16*maths.Smooth(3.5, 5.4, seconds) +
		math.Atan2(quarryAhead.Z, quarryAhead.X)*maths.Smooth(5.15, 7.9, seconds)
	forward := maths.V(math.Cos(yaw), 0, math.Sin(yaw))
	side := forward.Cross(maths.Up)
	lateral += .55 * maths.Smooth(6, 10, seconds)

	eye := centre.Add(quarry.Scale(.05)).Add(forward.Scale(along)).Sub(side.Scale(lateral))
	eye.Y = height
	target := centre.Add(quarry.Scale(schoolShare))
	target.Y += aimLift
	return rapWorldCamera(eye, target, degrees)
}

// saltCoverageCamera computes a continuous rail camera following predator and school at seconds.
func saltCoverageCamera(seconds, height, lateral, along, schoolShare, aimLift, lateTurn, lateWiden, degrees float64) (maths.Subspace, float64, float64) {
	// The chase briefly reverses its tangent during a swerve. Ease the rail
	// through the course's larger turns so the camera keeps its screen side.
	yaw := .18*maths.Smooth(1.7, 3.5, seconds) -
		.18*maths.Smooth(3.5, 5.4, seconds) -
		lateTurn*maths.Smooth(6.1, 12.4, seconds)
	forward := maths.V(math.Cos(yaw), 0, math.Sin(yaw))
	side := forward.Cross(maths.Up)
	lateral += lateWiden * maths.Smooth(6, 10, seconds)

	target := rapFilmPredator(seconds).Scale(1 - schoolShare).Add(saltSchoolCentre(seconds).Scale(schoolShare))
	eye := target.Add(forward.Scale(along)).Add(side.Scale(lateral))
	eye.Y = height
	target.Y += aimLift
	return rapWorldCamera(eye, target, degrees)
}
