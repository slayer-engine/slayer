package school

import (
	"context"
	"iter"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

// fishHigh is how much of the school's height and of its depth a fish
// spans, and fishSlot how much of its slot along the school it spans:
// the sizes fishAt makes, which grain is worked out from.
const (
	fishHigh = .25
	fishSlot = .5
)

// needful is the worth of a school the asker cannot show to be within its
// tolerance: it must be opened, and nothing finer is worth more.
const needful = 1

// Asker is who the school is refined for, as scrooge asks. The school is
// worth opening where the certified transmittance of the rays in At, over
// the path lengths in Lengths, is not within the tolerance: its interval's
// width is over MaxAbsErr, or over MaxRelErr of its positive lower end, or
// its lower end is under MinTransmitted. Where the transmittance cannot be
// certified, the school is opened as well.
type Asker struct {
	// At is the cone of the rays, and so the footprint every node is
	// judged by.
	At scrooge.Footprint
	// Lengths is a certified path-length interval for each water layer,
	// in metres, covering every ray of At. See Transmission.
	Lengths []Range
	// Layers is the most water layers that may be examined.
	Layers uint64
	// MaxAbsErr is the widest the transmittance interval may be.
	MaxAbsErr float64
	// MaxRelErr is the widest it may be as a share of its lower end.
	MaxRelErr float64
	// MinTransmitted is the least its lower end may be.
	MinTransmitted float64

	// needed is the school's worth, found once by Refine.
	needed float64
}

// Footprint is the cone every node is judged by.
func (ask Asker) Footprint(scrooge.Node) scrooge.Footprint { return ask.At }

// Worth is how much opening a node could change the picture: the school
// by what its transmittance leaves unproven, and a fish by nothing, for
// no fish is opened further.
func (ask Asker) Worth(node scrooge.Node) float64 {
	if _, ok := node.(crowd); ok {
		return ask.needed
	}
	return 0
}

// Refine refines the school for an asker under a budget, as a cut of the
// one node that is the school: it is opened, its fish held as nodes, where
// the asker needs them and the picture is fine enough to show them. What
// is spent says it: nothing opened is a school taken whole, as its
// certified transmittance. Opening makes no fish locket.
func (s *School) Refine(ctx context.Context, frame *Frame, ask Asker, budget scrooge.Budget) (scrooge.Spent, error) {
	if err := ctx.Err(); err != nil {
		return scrooge.Spent{}, err
	}
	ask.needed = s.needed(ctx, frame, ask)
	cut, err := scrooge.NewCut([]scrooge.Node{crowd{s}}, ask, budget)
	if err != nil {
		return scrooge.Spent{}, err
	}
	spent := cut.Refine()
	return spent, ctx.Err()
}

// needed is the worth of the school to an asker: nought where its
// certified transmittance is within the tolerance, and needful where it is
// not, or where it cannot be certified at all.
func (s *School) needed(ctx context.Context, frame *Frame, ask Asker) float64 {
	proof, err := s.Transmission(ctx, frame, ask.Lengths, ask.Layers)
	if err != nil {
		return needful
	}
	var width float64
	if proof.Max != proof.Min {
		width = up(proof.Max - proof.Min)
	}
	if width <= ask.MaxAbsErr &&
		(width == 0 || (proof.Min > 0 && width <= down(ask.MaxRelErr*proof.Min))) &&
		proof.Min >= ask.MinTransmitted {
		return 0
	}
	return needful
}

// crowd is the school as a scrooge node: a promise of its fish, made from
// their seeds only when it is opened.
type crowd struct{ *School }

// Aggregate is the school's box. It emits and gives back no light.
func (c crowd) Aggregate() scrooge.Aggregate {
	return scrooge.Aggregate{Box: c.bounds, Grain: c.grain()}
}

// grain is the size of one fish across its box, the finest part the
// school gives, or nought for a school with no fish.
func (c crowd) grain() float64 {
	if c.count == 0 {
		return 0
	}
	across := c.bounds.Max.Sub(c.bounds.Min)
	return maths.V(across.X/float64(c.count)*fishSlot, across.Y*fishHigh,
		across.Z*fishHigh).Len()
}

// Coverage is nought: the school absorbs light and does not block it, so
// it says less than the truth and never more.
func (crowd) Coverage(float64) float64 { return 0 }

// Detail is the school's fish, each a node with nothing under it. Their
// seeds are the vault's, so they are the fish its lockets hold unedited.
func (c crowd) Detail(scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(yield func(scrooge.Node) bool) {
		for index := range c.count {
			fish := c.fishAt(c.scope, c.version, index)
			if !yield(shoal{fish.Bounds}) {
				return
			}
		}
	}
}

// shoal is one fish as a scrooge node: its box, and no layer under it.
type shoal struct{ box maths.Box }

// Aggregate is the fish's box.
func (f shoal) Aggregate() scrooge.Aggregate { return scrooge.Aggregate{Box: f.box} }

// Coverage is nought, as the school's is.
func (shoal) Coverage(float64) float64 { return 0 }

// Detail is nothing: a fish has no finer layer.
func (shoal) Detail(scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(func(scrooge.Node) bool) {}
}
