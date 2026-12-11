package hand

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// layer is a pigment as a layer of paint, worked out once when a stroke
// is planned, never at a hit.
type layer struct {
	absorption, scatter maths.Light // Kubelka-Munk, per unit thickness
	// reflectance is the pigment's own colour, for a flat stroke.
	reflectance maths.Light
}

// mark is what a brush lays at one point of a footprint. The brush that
// makes marks is built in the next slice; glaze only reads them.
type mark struct {
	cover float64 // [0, 1]
	// thickness is optical and dimensionless; zero lays the reflectance.
	thickness float64
	height    float64 // relief, in radii
	slope     float64 // d height / d across, for the relief normal
}

// composer folds one stroke's mark over what the strokes beneath laid.
type composer func(beneath trace.Deposit, paint layer, m mark) trace.Deposit

// layerOf resolves a mix: its optics and its reflectance, once. It
// refuses a mix of an unknown palette or bad concentrations, which are
// the errors Mix.Optics and Mix.Reflectance can give. Their results are
// always finite, so nothing else is checked.
func layerOf(mix pigment.Mix) (layer, error) {
	absorption, scatter, err := mix.Optics()
	if err != nil {
		return layer{}, err
	}
	reflectance, err := mix.Reflectance()
	if err != nil {
		return layer{}, err
	}
	return layer{absorption, scatter, reflectance}, nil
}

// intensified strengthens how much each channel absorbs against their
// mean: watercolor's intensity, applied once per stroke. Each channel's
// absorption moves from the mean by the factor, and is held at zero or
// above. An intensity of one returns the layer itself, bit for bit. The
// scatter and the flat reflectance are left as they are: a flat stroke
// has no thickness for intensity to act on.
func (l layer) intensified(by float64) layer {
	if by == 1 {
		return l
	}
	mean := (l.absorption.R + l.absorption.G + l.absorption.B) / channels
	spread := func(amount float64) float64 {
		return max(0, mean+by*(amount-mean))
	}
	l.absorption = maths.RGB(spread(l.absorption.R), spread(l.absorption.G),
		spread(l.absorption.B))
	return l
}

// channels is the number of colour channels a mean is taken over.
const channels = 3

// glaze is watercolor's composer: strokes lay thin films that show what
// is beneath, so overlaps add their thickness and mix their absorption
// and scatter weighted by thickness, and darken as they do on paper.
//
// Cover joins as two layers of chance: one minus the share neither
// covers. A mark of no cover returns beneath unchanged, bit for bit.
// Paint is conserved: the thickness is the beneath's and the mark's
// thicknesses, each times its cover, shared over the joined cover. Two
// equal strokes of full cover give twice the thickness of one.
//
// A mark of no thickness lays the layer's flat reflectance by cover. Over
// a flat beneath it is composed over it by cover; over a thick beneath it
// replaces it, since one deposit holds one kind of film. A thick mark
// over a flat beneath has the beneath's zero thickness as its weight, so
// the optics are the mark's own and the flat colour is not carried. Height
// and slope are for relief, which the index adds, and pass through here.
func glaze(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
	if m.cover == 0 {
		return beneath
	}
	out := beneath
	out.Cover = joinedCover(beneath.Cover, m.cover)
	if m.thickness == 0 {
		glazeFlat(&out, beneath, paint, m)
		return out
	}
	glazeThick(&out, beneath, paint, m)
	return out
}

// joinedCover is the cover of two layers of the given covers. With
// nothing beneath it is the mark's cover exactly.
func joinedCover(beneath, cover float64) float64 {
	if beneath == 0 {
		return cover
	}
	return 1 - (1-beneath)*(1-cover)
}

// glazeFlat lays a mark of no thickness into out, which holds beneath
// with the joined cover.
func glazeFlat(out *trace.Deposit, beneath trace.Deposit, paint layer, m mark) {
	if beneath.Thickness > 0 {
		out.Reflectance = paint.reflectance
		out.Absorption, out.Scatter, out.Thickness = maths.Light{}, maths.Light{}, 0
		return
	}
	keep := beneath.Cover * (1 - m.cover) / out.Cover
	out.Reflectance = beneath.Reflectance.Scale(keep).
		Add(paint.reflectance.Scale(m.cover / out.Cover))
}

// glazeThick lays a mark of thickness into out, which holds beneath with
// the joined cover.
func glazeThick(out *trace.Deposit, beneath trace.Deposit, paint layer,
	m mark) {
	beneathWeight := beneath.Cover * beneath.Thickness
	markWeight := m.cover * m.thickness
	total := beneathWeight + markWeight
	out.Thickness = m.thickness
	if beneath.Cover != 0 {
		out.Thickness = total / out.Cover
	}
	out.Absorption, out.Scatter = paint.absorption, paint.scatter
	if beneathWeight == 0 {
		return
	}
	share := markWeight / total
	out.Absorption = beneath.Absorption.Scale(1 - share).
		Add(paint.absorption.Scale(share))
	out.Scatter = beneath.Scatter.Scale(1 - share).
		Add(paint.scatter.Scale(share))
}
