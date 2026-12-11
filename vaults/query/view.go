package query

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Sphere encloses a payload in camera-relative or world coordinates. Use
// the same coordinate frame for the sphere and the queried camera.
type Sphere struct {
	Center maths.Vec
	Radius float64
}

// valid requires a finite centre and a finite nonnegative radius.
func (sphere Sphere) valid() bool {
	return sphere.Radius >= 0 && finite(sphere.Radius) && validPoint(sphere.Center)
}

// validPoint checks all three coordinates before a point is projected.
func validPoint(point maths.Vec) bool {
	return finite(point.X) && finite(point.Y) && finite(point.Z)
}

// finite excludes infinities and NaN from projection arithmetic.
func finite(value float64) bool { return !math.IsInf(value, 0) && !math.IsNaN(value) }

// Footprint reports overlap with primary camera rays and the sphere's angular
// diameter in radians. A false Known leaves the payload eligible.
type Footprint struct {
	Known           bool
	Intersects      bool
	AngularDiameter float64
}

// Cone conservatively covers primary rays from a single origin. HalfAngle
// must enclose the sensor's corners and pixel filter support. Use another
// footprint evaluator for unsupported cameras or ray paths.
type Cone struct {
	Origin    maths.Vec
	Forward   maths.Vec
	HalfAngle float64
}

// Footprint computes a sphere's angular diameter and overlap with the cone.
// Invalid coordinates or cone parameters produce an unknown footprint.
func (cone Cone) Footprint(sphere Sphere) Footprint {
	forwardLength := length(cone.Forward)
	if !sphere.valid() || !validPoint(cone.Origin) ||
		forwardLength == 0 || !finite(forwardLength) ||
		cone.HalfAngle < 0 || cone.HalfAngle > math.Pi || !finite(cone.HalfAngle) {
		return Footprint{}
	}
	offset := sphere.Center.Sub(cone.Origin)
	distance := length(offset)
	if !finite(distance) {
		return Footprint{}
	}
	if distance <= sphere.Radius {
		return Footprint{Known: true, Intersects: true, AngularDiameter: 2 * math.Pi}
	}
	forward := unit(cone.Forward, forwardLength)
	toward := unit(offset, distance)
	separation := math.Atan2(length(forward.Cross(toward)), forward.Dot(toward))
	angularRadius := math.Asin(sphere.Radius / distance)
	// Rounding a tangency outward avoids excluding a border candidate when
	// the angles were formed through independent dot and norm calculations.
	const angularSlack = 1e-14
	return Footprint{
		Known:           true,
		Intersects:      separation <= cone.HalfAngle+angularRadius+angularSlack,
		AngularDiameter: 2 * angularRadius,
	}
}

// length uses scaled hypotenuse operations to measure a vector’s length.
func length(vector maths.Vec) float64 {
	return math.Hypot(math.Hypot(vector.X, vector.Y), vector.Z)
}

// unit divides each component by the supplied positive length.
func unit(vector maths.Vec, length float64) maths.Vec {
	return maths.V(vector.X/length, vector.Y/length, vector.Z/length)
}
