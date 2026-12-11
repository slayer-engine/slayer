package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/globe"
)

// Convex is positive, after DeCarlo: a ball seen from outside has a radial
// curvature of one over its radius in world units, and a bowl has a negative
// one. The value is for the shapes below only; any other shape, and any
// estimate that fails a check, leaves the sample without the bit.
const (
	// curvatureSurfaceTolerance is how far, as a share of the scale, a hit
	// may lie from the surface it claims before it is not trusted.
	curvatureSurfaceTolerance = 1e-5
	// curvatureTangentFloor is the shortest view tangent that still gives
	// a direction.
	curvatureTangentFloor = 1e-6
	// curvatureUnitTolerance is how far a normal's length may stray from
	// one.
	curvatureUnitTolerance = 1e-5
	// curvaturePlaneTolerance is how far off the plane a hit may lie, as a
	// share of its distance from the origin or one.
	curvaturePlaneTolerance = 1e-6
	// curvatureCellMargin is the nearest a hit may lie to a cell edge, in
	// cell widths.
	curvatureCellMargin = 1e-4
	// curvatureStepFraction is the finite difference step, in cell widths.
	curvatureStepFraction = 1e-3
	// curvatureMarginShare divides the margin to the part a step may use.
	curvatureMarginShare = 4
	// curvatureCrossFactor is the two that the mixed term h_xz has in a
	// quadratic form: h_xx p_x^2 + 2 h_xz p_x p_z + h_zz p_z^2.
	curvatureCrossFactor = 2
	// curvatureHalf is the half of an extent, and the two of a central
	// difference.
	curvatureHalf = 2
	// curvatureMixedDivisor is the four of the central difference of a mixed
	// second derivative: two steps each way, in both directions.
	curvatureMixedDivisor = 4
	// curvatureReach is how many samples a stencil reaches to each side.
	curvatureReach = 1
)

// paintCurvature fills the radial curvature of a surface sample, and sets
// its bit, when the channels ask for it and the shape gives a validated
// estimate: a sphere, a globe, a plane, or a height field. Otherwise it
// leaves the sample as it was, with a zero value and no bit.
func (met hit) paintCurvature(surface *SurfaceSample, ray maths.Ray,
	channels PaintChannels) {
	if channels&PaintRadialCurvature == 0 || surface.Kind != HitSurface ||
		!surface.Point.Finite() || !ray.At.Finite() {
		return
	}
	scale := met.thing.at.Scale
	if scale == 0 {
		scale = 1
	}
	if !finite(scale) || scale <= 0 {
		return
	}
	radial, ok := met.shapeCurvature(surface.Point, ray.At, scale)
	if ok && finite(radial.Value, radial.Derivative) {
		surface.Radial = radial
		surface.Available |= PaintRadialCurvature
	}
}

// shapeCurvature is the curvature of the thing's shape at a world point
// seen from a world eye, and whether the shape gave a validated one.
func (met hit) shapeCurvature(point, eye maths.Vec,
	scale float64) (RadialCurvature, bool) {
	at := met.thing.at
	local, localEye := at.In(point), at.In(eye)
	if !local.Finite() {
		return RadialCurvature{}, false
	}
	switch solid := met.thing.thing.Shape.(type) {
	case shape.Sphere:
		return paintBallCurvature(solid.Radius, scale, local, localEye)
	case globe.Globe:
		return paintBallCurvature(solid.Radius(), scale, local, localEye)
	case shape.Plane:
		normal := at.Orientation.Out(maths.Up)
		_, ok := paintViewTangent(point, eye, normal)
		near := math.Abs(local.Y) <=
			curvaturePlaneTolerance*math.Max(1, local.Len())
		return RadialCurvature{}, ok && near
	case *shape.HeightField:
		return paintFieldCurvature(solid, local, localEye, scale)
	}
	return RadialCurvature{}, false
}

// paintViewTangent is the unit direction of the view, projected onto the
// plane of the surface at point, and whether there is one: the normal must
// be a unit and the view must not run along it.
func paintViewTangent(point, eye, normal maths.Vec) (maths.Vec, bool) {
	if !point.Finite() || !eye.Finite() || !normal.Finite() {
		return maths.Vec{}, false
	}
	view := eye.Sub(point).Unit()
	tangent := view.Sub(normal.Scale(view.Dot(normal)))
	length := tangent.Len()
	if !finite(length) || length <= curvatureTangentFloor ||
		math.Abs(normal.Len()-1) > curvatureUnitTolerance {
		return maths.Vec{}, false
	}
	return tangent.Scale(1 / length), true
}

// paintBallCurvature is the curvature of a ball of a radius, in a space of
// a scale, at a local point seen from a local eye: one over the world
// radius in every direction, and no change along the view. It is negative
// when the eye is inside the ball, where the surface is concave.
func paintBallCurvature(radius, scale float64, local,
	eye maths.Vec) (RadialCurvature, bool) {
	if !finite(radius) || radius <= 0 || !eye.Finite() {
		return RadialCurvature{}, false
	}
	length := local.Len()
	if !finite(length) ||
		math.Abs(length-radius) > curvatureSurfaceTolerance*radius {
		return RadialCurvature{}, false
	}
	outward := local.Scale(1 / length)
	_, ok := paintViewTangent(local, eye, outward)
	return RadialCurvature{Value: paintSeenSign(local, eye, outward) /
		(radius * scale)}, ok
}

// paintSeenSign is one when the eye sees the surface at a point from the
// side its outward normal points to, and minus one from the other side,
// where the surface is concave to the viewer.
func paintSeenSign(point, eye, outward maths.Vec) float64 {
	if eye.Sub(point).Dot(outward) < 0 {
		return -1
	}
	return 1
}

// fieldJet is the slope and second derivatives of a height field at one
// sample: h_x, h_z, h_xx, h_zz and h_xz, by central differences of second
// order over the eight neighbours.
type fieldJet struct {
	slopeX, slopeZ float64
	xx, zz, xz     float64
}

// mix is the jet a weight of the way from jet to other.
func (jet fieldJet) mix(other fieldJet, weight float64) fieldJet {
	lerp := func(from, to float64) float64 {
		return from + (to-from)*weight
	}
	return fieldJet{slopeX: lerp(jet.slopeX, other.slopeX),
		slopeZ: lerp(jet.slopeZ, other.slopeZ), xx: lerp(jet.xx, other.xx),
		zz: lerp(jet.zz, other.zz), xz: lerp(jet.xz, other.xz)}
}

// normal is the unit upward normal of the surface y = h(x, z) with this
// slope: (-h_x, 1, -h_z) over its length.
func (jet fieldJet) normal() maths.Vec {
	return maths.V(-jet.slopeX, 1, -jet.slopeZ).Unit()
}

// finite is whether every number of the jet is finite.
func (jet fieldJet) finite() bool {
	return finite(jet.slopeX, jet.slopeZ, jet.xx, jet.zz, jet.xz)
}

// sampleJet is the jet at a sample that has all eight neighbours, which the
// caller has checked.
func sampleJet(heights []float64, samples int, step float64,
	column, row int) fieldJet {
	around := func(across, down int) float64 {
		return heights[(row+down)*samples+column+across]
	}
	centre := around(0, 0)
	square := step * step
	return fieldJet{
		slopeX: (around(1, 0) - around(-1, 0)) / (curvatureHalf * step),
		slopeZ: (around(0, 1) - around(0, -1)) / (curvatureHalf * step),
		xx:     (around(1, 0) - curvatureHalf*centre + around(-1, 0)) / square,
		zz:     (around(0, 1) - curvatureHalf*centre + around(0, -1)) / square,
		xz: (around(1, 1) - around(1, -1) - around(-1, 1) +
			around(-1, -1)) / (curvatureMixedDivisor * square),
	}
}

// fieldCell is the bilinear cell of a height field that a hit lies in, and
// the jets at its four corners: a, b, c and d, in the order of the heights.
type fieldCell struct {
	a, b, c, d      float64
	left, back      float64
	step, cross     float64
	margin, surface float64
	jets            [4]fieldJet
}

// newFieldCell finds the cell of a field under a local point, and whether
// the point is inside it, clear of its edges, on its surface, and has every
// neighbour of its four corners, so not in the outermost ring of the grid.
func newFieldCell(field *shape.HeightField, local maths.Vec) (fieldCell, bool) {
	if field == nil {
		return fieldCell{}, false
	}
	heights, samples, extent, _, _, _ := field.Pack()
	if samples < 2 || len(heights) != samples*samples || !finite(extent) ||
		extent <= 0 {
		return fieldCell{}, false
	}
	step := extent / float64(samples-1)
	gridX := (local.X + extent/curvatureHalf) / step
	gridZ := (local.Z + extent/curvatureHalf) / step
	if !finite(step, gridX, gridZ) || step <= 0 || gridX <= 0 || gridZ <= 0 ||
		gridX >= float64(samples-1) || gridZ >= float64(samples-1) {
		return fieldCell{}, false
	}
	column, row := int(gridX), int(gridZ)
	cell := bilinearCell(heights, samples, extent, column, row)
	fractionX, fractionZ := gridX-float64(column), gridZ-float64(row)
	cell.margin = math.Min(math.Min(fractionX, 1-fractionX),
		math.Min(fractionZ, 1-fractionZ))
	cell.surface = cell.height(fractionX, fractionZ)
	onSurface := math.Abs(local.Y-cell.surface) <=
		curvatureSurfaceTolerance*math.Max(step, math.Abs(cell.surface))
	inside := column >= curvatureReach && row >= curvatureReach &&
		column+curvatureReach+1 <= samples-1 &&
		row+curvatureReach+1 <= samples-1
	if inside {
		for index := range cell.jets {
			cell.jets[index] = sampleJet(heights, samples, step,
				column+index%curvatureHalf, row+index/curvatureHalf)
		}
	}
	return cell, inside && cell.margin > curvatureCellMargin &&
		finite(cell.a, cell.b, cell.c, cell.d, cell.cross, cell.surface) &&
		cell.jets[0].finite() && cell.jets[1].finite() &&
		cell.jets[2].finite() && cell.jets[3].finite() && onSurface
}

// bilinearCell is the cell of the heights whose near corner is a column and
// row, with its heights and place but not yet its margin, surface or jets.
func bilinearCell(heights []float64, samples int, extent float64,
	column, row int) fieldCell {
	step := extent / float64(samples-1)
	index := row*samples + column
	cell := fieldCell{a: heights[index], b: heights[index+1],
		c: heights[index+samples], d: heights[index+samples+1],
		left: -extent/curvatureHalf + float64(column)*step,
		back: -extent/curvatureHalf + float64(row)*step,
		step: step}
	cell.cross = (cell.d - cell.c - cell.b + cell.a) / (step * step)
	return cell
}

// height is the bilinear height at a share of the cell across and down.
func (cell fieldCell) height(across, down float64) float64 {
	return cell.a + (cell.b-cell.a)*across + (cell.c-cell.a)*down +
		(cell.d-cell.c-cell.b+cell.a)*across*down
}

// at is the surface point of the cell over a local x and z, the jet there
// interpolated from the corners, and whether that place is strictly inside
// the cell.
func (cell fieldCell) at(x, z float64) (maths.Vec, fieldJet, bool) {
	u, v := (x-cell.left)/cell.step, (z-cell.back)/cell.step
	if u <= 0 || u >= 1 || v <= 0 || v >= 1 {
		return maths.Vec{}, fieldJet{}, false
	}
	near := cell.jets[0].mix(cell.jets[1], u)
	far := cell.jets[2].mix(cell.jets[3], u)
	return maths.V(x, cell.height(u, v), z), near.mix(far, v), true
}

// radial is the radial curvature of the cell over a local x and z seen from
// a local eye, with the view tangent it used.
//
// The view tangent T has the horizontal part p = (T.x, T.z). The surface
// y = h(x, z) has the first form I(p, p) = |p|^2 + (h_x p_x + h_z p_z)^2
// and, against the upward normal, the second form II(p, p) =
// (h_xx p_x^2 + 2 h_xz p_x p_z + h_zz p_z^2) / sqrt(1 + h_x^2 + h_z^2).
//
// The curvature along T is II / I, the normal curvature of do Carmo,
// Differential Geometry of Curves and Surfaces, section 3-2, with the
// forms of a graph from section 3-3. Convex is positive, so the value is
// minus that, and again minus that when the eye is below the surface.
func (cell fieldCell) radial(x, z float64,
	eye maths.Vec) (float64, maths.Vec, bool) {
	point, jet, ok := cell.at(x, z)
	if !ok {
		return 0, maths.Vec{}, false
	}
	tangent, ok := paintViewTangent(point, eye, jet.normal())
	if !ok {
		return 0, maths.Vec{}, false
	}
	acrossX, acrossZ := tangent.X, tangent.Z
	slant := jet.slopeX*acrossX + jet.slopeZ*acrossZ
	first := acrossX*acrossX + acrossZ*acrossZ + slant*slant
	second := (jet.xx*acrossX*acrossX +
		curvatureCrossFactor*jet.xz*acrossX*acrossZ +
		jet.zz*acrossZ*acrossZ) /
		math.Sqrt(1+jet.slopeX*jet.slopeX+jet.slopeZ*jet.slopeZ)
	if !finite(first, second) || first <= curvatureTangentFloor {
		return 0, maths.Vec{}, false
	}
	sign := paintSeenSign(point, eye, jet.normal())
	return -sign * second / first, tangent, true
}

// paintFieldCurvature is the curvature of a height field at a local point
// seen from a local eye, with its derivative along the view tangent by a
// central difference inside the cell. The derivative is of the interpolated
// estimate over a step of the same arc length either way, so it is as sound
// as the value; it is not the derivative of the true surface.
func paintFieldCurvature(field *shape.HeightField, local, eye maths.Vec,
	scale float64) (RadialCurvature, bool) {
	cell, ok := newFieldCell(field, local)
	if !ok || !eye.Finite() {
		return RadialCurvature{}, false
	}
	center, tangent, ok := cell.radial(local.X, local.Z, eye)
	if !ok || math.Hypot(tangent.X, tangent.Z) < curvatureTangentFloor {
		return RadialCurvature{}, false
	}
	reach := math.Min(curvatureStepFraction*cell.step,
		cell.margin*cell.step/curvatureMarginShare)
	if !finite(reach) || reach <= 0 {
		return RadialCurvature{}, false
	}
	plus, _, plusOK := cell.radial(local.X+reach*tangent.X,
		local.Z+reach*tangent.Z, eye)
	minus, _, minusOK := cell.radial(local.X-reach*tangent.X,
		local.Z-reach*tangent.Z, eye)
	derivative := (plus - minus) / (curvatureHalf * reach * scale * scale)
	return RadialCurvature{Value: center / scale, Derivative: derivative},
		plusOK && minusOK && finite(derivative)
}
