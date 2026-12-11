package trace

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/globe"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	// curvatureSamples is the samples a side of the test fields.
	curvatureSamples = 5
	// curvatureExtent is the width of the test fields.
	curvatureExtent = 4.0
	// curvatureTwist is the saddle's cross term: height is it times x
	// times z.
	curvatureTwist = 0.5
	// ballTolerance is how far a sphere's value may be from one over its
	// world radius.
	ballTolerance = 1e-9
	// saddleFloor is the least size of a saddle value that counts as a
	// sign and not as zero.
	saddleFloor = 1e-3
	// domeBend is the a of the paraboloids y = -a r^2 and y = a r^2.
	domeBend = 0.25
	// formulaTolerance is how far a height field's value may be from the
	// form worked from the true derivatives: rounding only, since central
	// differences are exact for a quadratic.
	formulaTolerance = 1e-9
	// derivativeTolerance is how far the reported derivative may be from
	// the one worked from the analytic form: the library's central
	// difference over a step of a thousandth of a cell has a truncation
	// error of order the step squared, about a millionth, and this allows
	// ten times that.
	derivativeTolerance = 1e-5
	// derivativeStep is the step of the reference central difference.
	derivativeStep = 1e-5
	// insideOffset is how far the eye sits from the centre, inside a ball
	// of radius one, in the inside tests.
	insideOffset = 0.3
)

// ballViews is a pair of eyes for a ball at a centre and a world radius, one
// outside and one inside, for a hit at a point.
func ballViews(centre maths.Vec, world float64) (outside, inside maths.Vec) {
	return centre.Add(maths.V(5, 7, 5).Scale(world)),
		centre.Add(maths.V(insideOffset, -insideOffset, 0).Scale(world))
}

// checkBallSigns checks a ball shape's curvature is one over the world
// radius from outside and minus that from inside, at several points and two
// scales.
func checkBallSigns(t *testing.T, solid shape.Shape, radius float64) {
	t.Helper()
	centre := maths.V(1, 2, 3)
	directions := []maths.Vec{maths.V(1, 0, 0), maths.V(0, 1, 0),
		maths.V(0, 0, 1), maths.V(1, 1, 1), maths.V(-1, 2, 1),
		maths.V(0.3, -0.2, 0.9)}
	for _, scale := range []float64{1, 2} {
		world := radius * scale
		at := maths.NewSubspace(centre, maths.Identity, scale)
		outside, inside := ballViews(centre, world)
		for _, direction := range directions {
			point := centre.Add(direction.Unit().Scale(world))
			for eye, want := range map[string]float64{"outside": 1 / world,
				"inside": -1 / world} {
				from := outside
				if eye == "inside" {
					from = inside
				}
				got := curvatureSample(solid, at, point, from,
					PaintRadialCurvature)
				if got.Available&PaintRadialCurvature == 0 ||
					math.Abs(got.Radial.Value-want) > ballTolerance {
					t.Errorf("scale %v toward %v from %s: got %+v, want %v",
						scale, direction, eye, got.Radial, want)
				}
			}
		}
	}
}

// TestSphereRadialCurvatureChangesSignFromInside checks a sphere is convex,
// plus one over its radius, from outside, and concave, minus that, from
// inside, as a sky dome is, to a billionth.
func TestSphereRadialCurvatureChangesSignFromInside(t *testing.T) {
	checkBallSigns(t, shape.Sphere{Radius: 1}, 1)
}

// TestGlobeRadialCurvatureChangesSignFromInside is the same pair for a
// globe.
func TestGlobeRadialCurvatureChangesSignFromInside(t *testing.T) {
	ball, err := globe.New(1)
	if err != nil {
		t.Fatal(err)
	}
	checkBallSigns(t, ball, 1)
}

// TestHeightFieldCurvatureFlipsFromBelow checks that a paraboloid seen from
// beneath has the opposite sign to the same hit seen from above, and that
// its reported derivative along the view tangent matches the central
// difference of the analytic form, worked over the same bilinear surface, to
// derivativeTolerance.
func TestHeightFieldCurvatureFlipsFromBelow(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	const hitX, hitZ = 0.3, 0.2
	for _, bend := range []float64{-domeBend, domeBend} {
		field := fieldOf(t, func(x, z float64) float64 {
			return bend * (x*x + z*z)
		})
		point := fieldPointAt(t, field, hitX, hitZ)
		above := point.Add(maths.V(3, 2, 1))
		below := point.Add(maths.V(3, -2, 1))
		up := curvatureSample(field, at, point, above, PaintRadialCurvature)
		down := curvatureSample(field, at, point, below, PaintRadialCurvature)
		want := paraboloidCurvature(bend, hitX, hitZ, point, above)
		wantBelow := -paraboloidCurvature(bend, hitX, hitZ, point, below)
		if math.Abs(up.Radial.Value-want) > formulaTolerance ||
			math.Abs(down.Radial.Value-wantBelow) > formulaTolerance ||
			up.Radial.Value*down.Radial.Value >= 0 {
			t.Errorf("bend %v: above %v want %v, below %v want %v", bend,
				up.Radial.Value, want, down.Radial.Value, wantBelow)
		}
		for name, eye := range map[string]maths.Vec{"above": above,
			"below": below} {
			sample := curvatureSample(field, at, point, eye,
				PaintRadialCurvature)
			wantSlope := analyticDerivative(t, field, bend, eye, point,
				name == "below")
			if math.Abs(sample.Radial.Derivative-wantSlope) >
				derivativeTolerance {
				t.Errorf("bend %v %s: derivative %v, want %v", bend, name,
					sample.Radial.Derivative, wantSlope)
			}
		}
	}
}

// analyticDerivative is the derivative of the analytic curvature of the
// paraboloid y = bend (x^2 + z^2) along the horizontal part of the view
// tangent at a point, by a central difference of derivativeStep over the
// analytic form on the bilinear surface, with the sign flipped from below.
func analyticDerivative(t *testing.T, field *shape.HeightField, bend float64,
	eye, point maths.Vec, below bool) float64 {
	t.Helper()
	normal := maths.V(-2*bend*point.X, 1, -2*bend*point.Z).Unit()
	view := eye.Sub(point).Unit()
	tangent := view.Sub(normal.Scale(view.Dot(normal)))
	tangent = tangent.Scale(1 / tangent.Len())
	value := func(distance float64) float64 {
		x, z := point.X+distance*tangent.X, point.Z+distance*tangent.Z
		here := fieldPointAt(t, field, x, z)
		curve := paraboloidCurvature(bend, x, z, here, eye)
		if below {
			return -curve
		}
		return curve
	}
	return (value(derivativeStep) - value(-derivativeStep)) /
		(2 * derivativeStep)
}

// curvatureSample is the surface sample paintSurface makes of a shape in a
// space, hit at a world point by a ray from a world eye, for channels.
func curvatureSample(solid shape.Shape, at maths.Subspace, point, eye maths.Vec,
	channels PaintChannels) SurfaceSample {
	item := &thing.Thing{Shape: solid}
	placed := placedThing{thing: item, placement: placement{at: at,
		scale: at.Scale}}
	ray := maths.Ray{At: eye, Dir: point.Sub(eye).Unit()}
	met := hit{thing: placed, dist: point.Sub(eye).Len()}
	return paintSurface(ray, met, true, paintIDs{item: 1}, channels)
}

// saddleField is a field of height twist times x times z, which a bilinear
// patch holds exactly.
func saddleField(t *testing.T) *shape.HeightField {
	t.Helper()
	return fieldOf(t, func(x, z float64) float64 {
		return curvatureTwist * x * z
	})
}

// fieldOf is a test field with the height the function gives at each sample.
func fieldOf(t *testing.T, height func(x, z float64) float64) *shape.HeightField {
	t.Helper()
	step := curvatureExtent / float64(curvatureSamples-1)
	heights := make([]float64, curvatureSamples*curvatureSamples)
	for row := range curvatureSamples {
		for column := range curvatureSamples {
			heights[row*curvatureSamples+column] = height(
				-curvatureExtent/2+float64(column)*step,
				-curvatureExtent/2+float64(row)*step)
		}
	}
	field, err := shape.NewHeightField(heights, curvatureSamples,
		curvatureExtent)
	if err != nil {
		t.Fatal(err)
	}
	return field
}

// TestSphereRadialCurvatureIsOneOverTheWorldRadius checks a ball seen from
// outside, at several points and at two scales, is convex: one over the world
// radius, positive, to a billionth, with no change along the view.
func TestSphereRadialCurvatureIsOneOverTheWorldRadius(t *testing.T) {
	centre := maths.V(1, 2, 3)
	eye := centre.Add(maths.V(5, 7, 5))
	directions := []maths.Vec{maths.V(1, 0, 0), maths.V(0, 1, 0),
		maths.V(0, 0, 1), maths.V(1, 1, 1), maths.V(-1, 2, 1),
		maths.V(0.3, -0.2, 0.9)}
	for _, scale := range []float64{1, 2} {
		const radius = 1.0
		world := radius * scale
		at := maths.NewSubspace(centre, maths.Identity, scale)
		for _, direction := range directions {
			point := centre.Add(direction.Unit().Scale(world))
			got := curvatureSample(shape.Sphere{Radius: radius}, at, point,
				eye, PaintRadialCurvature)
			if got.Available&PaintRadialCurvature == 0 {
				t.Fatalf("scale %v toward %v: no curvature", scale, direction)
			}
			if math.Abs(got.Radial.Value-1/world) > ballTolerance ||
				got.Radial.Derivative != 0 {
				t.Errorf("scale %v toward %v: got %+v, want value %v",
					scale, direction, got.Radial, 1/world)
			}
		}
	}
}

// TestPlaneRadialCurvatureIsAvailableAndZero checks a flat surface claims
// the bit with nothing in it.
func TestPlaneRadialCurvatureIsAvailableAndZero(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	got := curvatureSample(shape.Plane{}, at, maths.V(1, 0, 2),
		maths.V(3, 2, 4), PaintRadialCurvature)
	if got.Available&PaintRadialCurvature == 0 ||
		got.Radial != (RadialCurvature{}) {
		t.Fatalf("plane gave %+v with available %b", got.Radial, got.Available)
	}
}

// TestSaddleRadialCurvatureChangesSignWithTheView checks a saddle of height
// half x z at one point, seen from above, never along the tangent plane,
// where the side is not defined. Seen along the diagonal where x and z agree it
// curls up, concave, so negative; seen along the one where they disagree it
// curls down, convex, so positive.
func TestSaddleRadialCurvatureChangesSignWithTheView(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	point := maths.V(0.5, curvatureTwist*0.25, 0.5)
	views := []struct {
		toward   maths.Vec
		positive bool
	}{
		{maths.V(1, 1, 1), false},
		{maths.V(-1, 0.5, -1), false},
		{maths.V(1, 0.5, -1), true},
		{maths.V(-1, 0.5, 1), true},
	}
	for _, view := range views {
		eye := point.Add(view.toward.Scale(4))
		got := curvatureSample(saddleField(t), at, point, eye,
			PaintRadialCurvature)
		if got.Available&PaintRadialCurvature == 0 {
			t.Fatalf("view %v: no curvature", view.toward)
		}
		if math.Abs(got.Radial.Value) < saddleFloor ||
			(got.Radial.Value > 0) != view.positive {
			t.Errorf("view %v: value %v, want positive %v", view.toward,
				got.Radial.Value, view.positive)
		}
	}
}

// TestSampledDomeAndBowlCurveWithTheSurface checks a paraboloid y = -a r^2
// sampled on a grid. A dome is convex, so positive, a bowl negative. Seen
// along the radius the size is 2a / (1 + |grad h|^2)^(3/2); seen obliquely
// it is the form II / I worked from the true gradient and second
// derivatives. Central differences of second order are exact for a
// quadratic, so the two agree to rounding and the tolerance is a billionth.
func TestSampledDomeAndBowlCurveWithTheSurface(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	const hitX, hitZ = 0.3, 0.2
	for name, bend := range map[string]float64{"dome": -domeBend,
		"bowl": domeBend} {
		field := fieldOf(t, func(x, z float64) float64 {
			return bend * (x*x + z*z)
		})
		point := fieldPointAt(t, field, hitX, hitZ)
		radius := math.Hypot(hitX, hitZ)
		gradient := 2 * math.Abs(bend) * radius
		want := -2 * bend / math.Pow(1+gradient*gradient, 1.5)
		along := maths.V(hitX/radius, 0, hitZ/radius)
		eye := point.Add(along.Scale(3)).Add(maths.V(0, 2, 0))
		got := curvatureSample(field, at, point, eye, PaintRadialCurvature)
		if got.Available&PaintRadialCurvature == 0 ||
			math.Abs(got.Radial.Value-want) > formulaTolerance {
			t.Errorf("%s along the radius: got %+v, want %v", name,
				got.Radial, want)
		}
		oblique := point.Add(maths.V(3, 2, 1))
		got = curvatureSample(field, at, point, oblique, PaintRadialCurvature)
		want = paraboloidCurvature(bend, hitX, hitZ, point, oblique)
		if got.Available&PaintRadialCurvature == 0 ||
			math.Abs(got.Radial.Value-want) > formulaTolerance ||
			(got.Radial.Value > 0) != (bend < 0) {
			t.Errorf("%s oblique: got %+v, want %v", name, got.Radial, want)
		}
	}
}

// paraboloidCurvature is the convex-positive curvature of y = bend (x^2 +
// z^2) at x and z, seen from an eye, from the true derivatives: minus
// II(p, p) / I(p, p) for the view tangent's horizontal part p.
func paraboloidCurvature(bend, x, z float64, point, eye maths.Vec) float64 {
	slopeX, slopeZ := 2*bend*x, 2*bend*z
	normal := maths.V(-slopeX, 1, -slopeZ).Unit()
	view := eye.Sub(point).Unit()
	tangent := view.Sub(normal.Scale(view.Dot(normal)))
	across, down := tangent.X, tangent.Z
	slant := slopeX*across + slopeZ*down
	first := across*across + down*down + slant*slant
	second := 2 * bend * (across*across + down*down) /
		math.Sqrt(1+slopeX*slopeX+slopeZ*slopeZ)
	return -second / first
}

// fieldPointAt is the point of a field's bilinear surface over a local x
// and z, which is where a ray hits it.
func fieldPointAt(t *testing.T, field *shape.HeightField, x, z float64) maths.Vec {
	t.Helper()
	heights, samples, extent, _, _, _ := field.Pack()
	step := extent / float64(samples-1)
	gridX, gridZ := (x+extent/2)/step, (z+extent/2)/step
	column, row := int(gridX), int(gridZ)
	cell := bilinearCell(heights, samples, extent, column, row)
	return maths.V(x, cell.height(gridX-float64(column),
		gridZ-float64(row)), z)
}

// TestFlatHeightFieldIsAvailableAndZero checks a plane sampled as a height
// field gives zero with the bit set, because it is truly flat.
func TestFlatHeightFieldIsAvailableAndZero(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	field := fieldOf(t, func(x, z float64) float64 { return 0 })
	point := fieldPointAt(t, field, 0.3, 0.2)
	got := curvatureSample(field, at, point, point.Add(maths.V(3, 2, 1)),
		PaintRadialCurvature)
	if got.Available&PaintRadialCurvature == 0 ||
		got.Radial != (RadialCurvature{}) {
		t.Fatalf("flat field gave %+v with available %b", got.Radial,
			got.Available)
	}
}

// TestHeightFieldCurvatureNeedsEveryNeighbour checks that a hit in a cell
// touching the outermost ring of the grid gets no bit and no value, since a
// corner of it lacks a neighbour, while a hit in the middle of the same
// tilted plane gets the bit.
func TestHeightFieldCurvatureNeedsEveryNeighbour(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	field := fieldOf(t, func(x, z float64) float64 { return 0.1 * x })
	places := [][2]float64{{-1.9, 0.5}, {1.9, 0.5}, {0.5, -1.9}, {0.5, 1.9}}
	for _, place := range places {
		point := fieldPointAt(t, field, place[0], place[1])
		got := curvatureSample(field, at, point,
			point.Add(maths.V(3, 2, 1)), PaintRadialCurvature)
		if got.Available&PaintRadialCurvature != 0 ||
			got.Radial != (RadialCurvature{}) {
			t.Errorf("at %v: got %+v with available %b", place, got.Radial,
				got.Available)
		}
	}
	point := fieldPointAt(t, field, 0.5, 0.5)
	got := curvatureSample(field, at, point, point.Add(maths.V(3, 2, 1)),
		PaintRadialCurvature)
	if got.Available&PaintRadialCurvature == 0 {
		t.Errorf("the middle of the field got no bit")
	}
}

// TestRadialCurvatureIsNotFilledUnlessAsked checks a layer that does not ask
// for the channel gets no value and no bit, from a shape that could give one.
func TestRadialCurvatureIsNotFilledUnlessAsked(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	point, eye := maths.V(0, 2, 0), maths.V(5, 7, 5)
	for _, channels := range []PaintChannels{0, PaintOutwardNormal,
		PaintRadiance | PaintAnchor} {
		got := curvatureSample(shape.Sphere{Radius: 2}, at, point, eye,
			channels)
		if got.Available&PaintRadialCurvature != 0 ||
			got.Radial != (RadialCurvature{}) {
			t.Errorf("channels %b: got %+v with available %b", channels,
				got.Radial, got.Available)
		}
	}
}

// TestUnsupportedShapeGetsNoRadialCurvature checks a shape the estimate does
// not cover has a zero value and no bit when it is asked for.
func TestUnsupportedShapeGetsNoRadialCurvature(t *testing.T) {
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.Identity, 1)
	solid := shape.Tube{Radius: 1, Thick: 0.2, Height: 2}
	got := curvatureSample(solid, at, maths.V(1, 0, 0), maths.V(5, 3, 2),
		PaintRadialCurvature)
	if got.Available&PaintRadialCurvature != 0 ||
		got.Radial != (RadialCurvature{}) {
		t.Fatalf("tube gave %+v with available %b", got.Radial, got.Available)
	}
}
