package hand

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The oil brush lays a stroke as splabs that follow its thrust: ragged,
// joined, modulated smoothly, pivoting at sharp turns and lifting when its
// load runs out, after the brush of zenga (doc/painting-review/splabs.md).

// The numbers of the oil brush's mark.
const (
	// oilFeatherMost and oilFeatherLeast are the soft edge, in shares of
	// the half width, at hardness nought and one.
	oilFeatherMost  = 0.3
	oilFeatherLeast = 0.02
	// oilFineTear is the edge's finer tearing, as a share of wobble.
	oilFineTear = 0.45
	// oilTearAlong and oilTearAcross are how fast a splab's edge tears
	// along the path, in radii, and how far apart its two sides are.
	oilTearAlong, oilTearAcross         = 1.5, 3.0
	oilFineAlong, oilFineAcross         = 6.0, 7.0
	oilPressStart, oilPressHeld         = 0.3, 0.55 // where pressing ends; the width at touch-down
	oilLiftFrom, oilLiftNarrows         = 0.72, 0.7 // where the lift begins; how much it narrows
	oilNarrowing, oilInside             = 1.2, 0.5  // how a turn narrows a splab; the inside more
	oilPivotSwell, oilPivotReach        = 0.3, 0.6  // how much a pivot presses; over how many radii
	oilDryFrom, oilDryMost, oilDryEdges = 0.55, 0.6, 0.2
	oilBristles, oilStreak              = 9.0, 0.6 // streaks across the brush; how slowly they change along
	oilSpent                            = 0.45     // how much of a load is gone at the lift
	oilOffPlane                         = 0.5      // lifts the noise off its lattice plane
	oilDrySeed, oilEdgeSeed             = 7, 1
)

// oil is an oil brush's controls, in [0, 1] each.
type oil struct {
	feather, splay, density, tooth, wobble float64
}

// oilBrush is the oil hand's brush. Hardness is how sharp a splab's edge
// is, splay how much the brush swells as it presses in, density how much
// paint a load stands up with, tooth how much the ground's grain breaks
// the edge, and wobble how far each splab's edge tears.
func oilBrush(hardness, splay, density, tooth, wobble float64) brush {
	o := oil{feather: oilFeatherMost - (oilFeatherMost-oilFeatherLeast)*hardness,
		splay: splay, density: density, tooth: tooth, wobble: wobble}
	return o.mark
}

// mark is the oil brush at one footprint. A footprint with no thrust shape,
// or one that is no number, lays nothing.
func (o oil) mark(f footprint) mark {
	shape := f.shape
	if shape == nil || !(f.along >= 0) || math.IsInf(f.across, 0) {
		return mark{}
	}
	s := min(1, f.along) * shape.length
	d, side := math.Abs(f.across), math.Copysign(1, f.across)
	_, t := shape.loadAt(s)
	k := shape.splabAt(s)
	own := f.seed ^ uint64(k+1)*noise.Golden
	tear := 1 + o.wobble*noise.Gradient(own, s*oilTearAlong, side*oilTearAcross, oilOffPlane) +
		o.wobble*oilFineTear*noise.Gradient(own+oilEdgeSeed, s*oilFineAlong, side*oilFineAcross, oilOffPlane)
	width := o.pressure(t) * tear * shape.width(s, side) * shape.press(s)
	grain := grainMiddle
	if o.tooth > 0 {
		grain = max(0, min(1, f.tooth))
	}
	edge := 1 - d/width + o.tooth*toothRagged*(grain-grainMiddle)
	if !(edge > 0) {
		return mark{}
	}
	u := d / width
	dry := oilDryMost*maths.Smooth(oilDryFrom, 1, t) + oilDryEdges*u*u
	streak := grainMiddle + grainReach*noise.Gradient(f.seed+oilDrySeed, s*oilStreak,
		side*u*oilBristles, oilOffPlane)
	if streak < dry {
		return mark{}
	}
	return o.load(edge, width, side, t)
}

// pressure is the brush's width along a load, from the touch-down at
// nought to the lift at one: it swells by splay as it presses in, holds,
// and narrows as it lifts.
func (o oil) pressure(t float64) float64 {
	press := (1 - o.splay) + o.splay*math.Sin(math.Pi/2*min(1, t/oilPressStart))
	return press * (1 - oilLiftNarrows*maths.Smooth(oilLiftFrom, 1, t))
}

// load is the mark where the edge measure reaches: its cover, from the soft
// edge, and the height and slope of the paint, less of it as the load is
// spent. Its thickness is nought: oil lays its reflectance opaque.
func (o oil) load(edge, width, side, t float64) mark {
	cover := maths.Smooth(0, o.feather, edge)
	slopeOfCover := 0.0
	if edge < o.feather {
		share := edge / o.feather
		slopeOfCover = smoothSlope * share * (1 - share) / o.feather
	}
	paint := o.density * (1 - oilSpent*t)
	return mark{
		cover:  cover,
		height: heightPerLoad * cover * paint,
		slope:  heightPerLoad * paint * slopeOfCover * -side / width,
	}
}

// width is how a thrust's turns narrow the brush at a place along it, on
// one side: each splab's narrowing holds at its middle and eases into the
// next splab's between their middles, so the modulation has no steps.
func (shape *thrustShape) width(s, side float64) float64 {
	middle := func(k int) float64 {
		start := 0.0
		if k > 0 {
			start = shape.splabs[k-1].end
		}
		return (start + shape.splabs[k].end) / 2
	}
	last := len(shape.splabs) - 1
	switch {
	case s <= middle(0):
		return shape.splabs[0].narrow(side)
	case s >= middle(last):
		return shape.splabs[last].narrow(side)
	}
	k := 0
	for middle(k+1) < s {
		k++
	}
	share := maths.Smooth(middle(k), middle(k+1), s)
	return shape.splabs[k].narrow(side)*(1-share) + shape.splabs[k+1].narrow(side)*share
}

// narrow is how a splab's turn narrows the brush on one side: the tighter
// the turn the narrower, and the inside of the turn more.
func (splab thrustSplab) narrow(side float64) float64 {
	narrow := 1 / (1 + oilNarrowing*splab.rate)
	if splab.turn != 0 && math.Signbit(splab.turn) == math.Signbit(side) {
		narrow *= 1 - oilInside*min(1, splab.rate)
	}
	return narrow
}

// press is how much wider the brush is at a place for pressing as it
// pivots: one away from a pivot, swelling to one and oilPivotSwell at one.
func (shape *thrustShape) press(s float64) float64 {
	press := 1.0
	for _, p := range shape.pivots {
		near := math.Abs(s-p) / oilPivotReach
		if near < 1 {
			press = max(press, 1+oilPivotSwell*(1-near*near))
		}
	}
	return press
}
