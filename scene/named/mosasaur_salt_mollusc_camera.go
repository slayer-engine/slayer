package named

import "github.com/slayer-engine/scrith/maths"

// saltMolluscWitnessCamera follows cone A throughout the four-second
// excerpt, including after the mosasaur resumes singing offscreen.
// The job starts at 3.350 on the original Salt scene clock.
func saltMolluscWitnessCamera(seconds float64) (maths.Subspace, float64, float64) {
	return saltConeCamera(rapPursuitShellRoutes[0], seconds, maths.V(7.1, 4.6, -7.3), .65, 69)
}

// saltSecondMolluscWitnessCamera keeps cone B in frame from 6.950 to
// 10.950. A fixed singing bearing eases into an orbit after the reply,
// so the camera does not snap around when the animal changes course.
func saltSecondMolluscWitnessCamera(seconds float64) (maths.Subspace, float64, float64) {
	route := rapPursuitShellRoutes[1]
	_, travel := route.at(7.55)
	forward := maths.V(travel.X, 0, travel.Z).Unit()
	offset := forward.Scale(7.95).Add(forward.Cross(maths.Up).Scale(5.55))
	orbit := -48 * maths.Degree * maths.Smooth(7.95, 10.95, seconds)

	shell, travel := route.at(seconds)
	heading := maths.V(travel.X, 0, travel.Z).Unit()
	from := shell.Add(maths.About(maths.Up, orbit).Out(offset)).Add(maths.V(0, 4.15, 0))
	aim := shell.Add(heading.Scale(.98))
	return rapWorldCamera(from, aim, 67)
}

// saltConeCamera frames a singing cone along route at seconds with local offset and aim lead.
func saltConeCamera(route rapMolluscRoute, seconds float64, offset maths.Vec,
	lookAhead, wide float64,
) (maths.Subspace, float64, float64) {
	shell, forward := route.at(seconds)
	forward.Y = 0
	forward = forward.Unit()
	right := forward.Cross(maths.Up)
	from := shell.Add(forward.Scale(offset.X)).Add(right.Scale(offset.Z)).Add(maths.V(0, offset.Y, 0))
	aim := shell.Add(forward.Scale(lookAhead))
	return rapWorldCamera(from, aim, wide)
}
