package hand

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// footprint is where a point lies within one stroke.
type footprint struct {
	along float64 // progress on the path, [0, 1]
	// across is the distance from the path, in radii; positive on the left
	// of travel, seen from outside.
	across float64
	length float64   // the path's length in radii, for tapers
	local  maths.Vec // the point in the surface's space
	// tooth is the surface's grain at local, in [0, 1], from toothAt. It is
	// the same for every stroke over a point, so the index works it out once
	// per hit and every brush reads it.
	tooth float64
	seed  uint64
	// shape is the stroke's thrust shape, for a brush that lays splabs
	// along it; nil where the medium does not shape its strokes.
	shape *thrustShape
}

// brush is a medium's footprint: what it lays at one point of a stroke.
// It is pure, since workers share it, and it allocates nothing, since it
// runs at every hit for every stroke that covers it. Whatever the
// footprint, even one that is no number, the mark is finite: a footprint
// the brush cannot read lays nothing.
//
// A glazing brush never mixes kinds. For any footprint, a mark with cover
// above zero has thickness above zero, unless the brush's density is zero,
// in which case every mark is flat, with thickness zero. glaze relies on
// this: it cannot hold a flat mark and a thick one in one film.
type brush func(footprint) mark

// The curves below are the seawall study's (RECIPE.go.txt), with its image
// pixels turned into radii. Where the study leans on a stroke's pixel
// length or on its paper hash, the brush uses the footprint's length and
// the surface's own noise.
const (
	// featherBase and featherSlope give the width of the soft edge, in
	// shares of the stroke's half width: base less slope times hardness.
	featherBase  = 0.84 // the study's feather for a hardness of zero
	featherSlope = 0.68 // how much a full hardness takes from it

	// splayMid and splaySkew shape the sideways spread along the stroke: it
	// is widest toward the start, where the brush is pressed down.
	splayMid  = 0.83 // spread at mid-stroke, per unit of splay
	splaySkew = 0.24 // how much the spread falls from start to end

	// roundEnd is the narrowest the stroke's arch gets, so its ends are
	// blunt and a stroke is never a hair. The study pinches to nothing.
	roundEnd = 0.25

	// rimCentre and rimWidth place the ring of extra pigment that settles
	// at a wet edge, in the share of half width the edge measure runs over.
	rimCentre = 0.13
	rimWidth  = 0.095

	// toothRagged is how far the paper's grain moves a stroke's edge, in
	// shares of half width, for a tooth of one.
	toothRagged = 0.10
	// toothSettleSpan and toothSettleLow are how much more pigment settles in
	// the paper's valleys than on its hills: 0.90 to 1.11 for a tooth of one.
	toothSettleSpan = 0.21
	toothSettleLow  = 0.10
	// grainMiddle is the grain's own mean.
	grainMiddle = 0.5
	// grainReach turns the noise, which is within one either way after its
	// clamp, into a grain between zero and one.
	grainReach = 0.5
	// toothFrequency is how many grains the paper has in one unit of the
	// surface's space.
	toothFrequency = 8.0
	// toothSeed picks the one field of paper every stroke shares.
	toothSeed uint64 = 0x7a8c1e5d3b9f2046

	// wobbleFrequency is how many bends the edge has along a whole stroke.
	wobbleFrequency = 3.0
	// wobbleOffset lifts the wobble's noise off the lattice plane the noise
	// is zero on.
	wobbleOffset = 0.5

	// heightPerLoad is how high, in radii, a unit of pigment load stands.
	heightPerLoad = 0.1

	// archMiddle is the arch of a stamp, which is round and full width.
	archMiddle = 1.0
)

// watercolor holds a watercolor brush's six controls and what is worked
// out from them once.
type watercolor struct {
	feather                            float64
	splay, density, rim, tooth, wobble float64
}

// watercolorBrush is watercolor's footprint. Intensity is not here: it is
// a property of the layer, applied at planning. Each control is in [0, 1].
// Hardness is how sharply cover falls at the edge, splay how far the stroke
// spreads at mid-stroke, density how much pigment each unit of cover
// carries, rim how much more settles near the edge, tooth how much the
// surface's grain breaks the edge and the pigment.
//
// Wobble is how far the edge bends, seeded by the stroke.
//
// The mark's cover is the soft edge alone, and its thickness is the
// pigment each unit of cover carries, so cover times thickness is the
// study's deposit. Height is that load, and slope is its derivative across.
func watercolorBrush(hardness, splay, density, rim, tooth, wobble float64) brush {
	w := watercolor{
		feather: featherBase - featherSlope*hardness,
		splay:   splay, density: density, rim: rim, tooth: tooth,
		wobble: wobble,
	}
	return w.mark
}

// arch is the stroke's width at a place along it, in [roundEnd, 1]: the
// study's ellipse, kept from pinching shut. A stamp has no length to
// taper over and is round.
func (w watercolor) arch(across, length float64) float64 {
	if length <= 0 {
		return archMiddle
	}
	return max(roundEnd, math.Sqrt(1-across*across))
}

// toothAt is the surface's paper at a point of its own space, in [0, 1]:
// one field every stroke shares, so the same point has the same grain
// whichever stroke covers it. The index calls it once per hit.
func toothAt(local maths.Vec) float64 {
	x, y, z := local.X*toothFrequency, local.Y*toothFrequency,
		local.Z*toothFrequency
	bounded := max(-1, min(1, noise.Gradient(toothSeed, x, y, z)))
	return grainMiddle + grainReach*bounded
}

// grain is the surface's paper at a footprint, in [0, 1]. It is the grain's
// mean where the brush has no tooth, so that a brush with no tooth ignores
// the surface. A tooth out of range is held to it, so that the mark stays
// finite whatever the footprint says; one that is no number lays nothing.
func (w watercolor) grain(f footprint) float64 {
	if w.tooth == 0 {
		return grainMiddle
	}
	return max(0, min(1, f.tooth))
}

// mark is the brush's answer at one footprint. Where the edge measure is
// not above zero, or is no number, the brush lays nothing.
func (w watercolor) mark(f footprint) mark {
	along := max(0, min(1, f.along))
	middle := 2*along - 1
	arch := w.arch(middle, f.length)
	width := arch * (1 + w.splay*(splayMid-splaySkew*middle))
	bend := w.wobble * arch * noise.Gradient(f.seed, along*wobbleFrequency,
		wobbleOffset, wobbleOffset)
	bent := f.across - bend
	grain := w.grain(f)
	edge := 1 - math.Abs(bent)/width +
		w.tooth*toothRagged*(grain-grainMiddle)
	if !(edge > 0) {
		return mark{}
	}
	return w.load(edge, bent, width, grain)
}

// load is the mark at a place the edge measure reaches: its cover, its
// thickness, and the height and slope of the pigment's load. The slope is
// the derivative of height with respect to the distance across, by the
// chain rule through the edge measure.
func (w watercolor) load(edge, bent, width, grain float64) mark {
	cover := maths.Smooth(0, w.feather, edge)
	slopeOfCover := 0.0
	if edge < w.feather {
		share := edge / w.feather
		slopeOfCover = smoothSlope * share * (1 - share) / w.feather
	}
	rimShare := (edge - rimCentre) / rimWidth
	bump := math.Exp(-rimShare * rimShare)
	slopeOfBump := -2 * rimShare / rimWidth * bump
	settle := 1 + w.tooth*(toothSettleSpan*grain-toothSettleLow)
	perCover := w.density * settle * (1 + w.rim*bump)
	slopeOfPerCover := w.density * settle * w.rim * slopeOfBump
	if w.density > 0 {
		perCover = max(perCover, math.SmallestNonzeroFloat64)
	}
	slopeOfEdge := math.Copysign(1, -bent) / width
	return mark{
		cover:     cover,
		thickness: perCover,
		height:    heightPerLoad * cover * perCover,
		slope: heightPerLoad * (slopeOfCover*perCover + cover*slopeOfPerCover) *
			slopeOfEdge,
	}
}

// smoothSlope is the steepest factor of maths.Smooth's cubic: its slope is
// six times share times one less share, over the width of the ramp.
const smoothSlope = 6.0
