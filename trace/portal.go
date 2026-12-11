package trace

import (
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/trace/extant"
)

type Stacking = extant.Stacking

const (
	StackPush    = extant.StackPush
	StackReplace = extant.StackReplace
)

type Crossing struct {
	Cone, Soft float64
	Hand       *HandID
	Stack      Stacking
	Screen     *ScreenSpec
	Extant     *extant.Kind
	Place      *maths.Subspace
	Moment     *time.Duration
}
type Portal struct {
	Surface     SurfaceID
	Front, Back Crossing
}

const MaxPortalDepth = 8

type portalEntry struct {
	surface SurfaceID
	front   bool
	prior   *rayState
	place   *maths.Subspace
}

// validatePortal checks one side of a portal against the number of hands
// the job has: a finite cone and softness that fit within a right angle,
// a world extant, a hand known to the job with a stack mode that needs
// one, and a place that is a rigid transform.
func (c Crossing) validatePortal(hands int) error {
	if !finite(c.Cone, c.Soft) || c.Cone < 0 || c.Soft < 0 || c.Cone+c.Soft > math.Pi/2 || c.Cone == 0 && c.Soft != 0 {
		return fmt.Errorf("trace: invalid portal cone or softness (%v, %v)", c.Cone, c.Soft)
	}
	if c.Extant != nil && !c.Extant.World() {
		return fmt.Errorf("trace: a crossing requires a world extant")
	}
	if c.Stack > StackReplace || c.Hand == nil && c.Stack != StackPush || c.Hand != nil && (*c.Hand == 0 || int(*c.Hand) > hands) {
		return fmt.Errorf("trace: unknown crossing hand or stacking mode")
	}
	if p := c.Place; p != nil && (!shape.ValidPlacement(*p) || unitScale(*p) != 1) {
		return fmt.Errorf("trace: portal place must be a finite rigid transform")
	}
	return nil
}

// weight is how much of a crossing applies to a ray that meets the
// surface at the given cosine to its normal: one inside the cone, falling
// to zero across the softness, and one everywhere when there is no cone.
func (c Crossing) weight(cosine float64) float64 {
	if cosine == 0 || !finite(cosine) {
		return 0
	}
	if c.Cone == 0 {
		return 1
	}
	angle := math.Acos(min(1, math.Abs(cosine)))
	if angle <= c.Cone {
		return 1
	}
	if c.Soft == 0 {
		return 0
	}
	return max(0, 1-(angle-c.Cone)/c.Soft)
}

// portalSelected decides whether the ray takes a crossing of the given
// weight. Zero never takes it and one always does. Between, it divides the
// rays of a pixel into strata so the share taken matches the weight, and
// the same ray on the same surface always gives the same answer.
func portalSelected(seen look, id SurfaceID, weight float64) bool {
	if weight <= 0 {
		return false
	}
	if weight >= 1 {
		return true
	}
	if p := seen.paint; p.made {
		seen.parts, seen.part, seen.seed = p.parts, p.part, p.seed
	}
	n := uint32(max(1, seen.parts))
	seed := pcgHash(seen.seed ^ pcgHash(uint32(id)) ^ pcgHash(uint32(seen.state.value().depth)))
	stratum := (uint32(seen.part) + seed%n) % n
	return (float64(stratum)+hashShare(pcgHash(seed^uint32(seen.part))))/float64(n) < weight
}

// crossPortal updates a look that met a portal surface. A ray that leaves
// the portal it is in goes back to the state it had on entering, and its
// place is undone. A ray that enters takes the front or back crossing if
// it is selected: nesting is deepened, hands pushed or replaced, extant
// and moment set, and the ray moved by the place. The look is returned
// unchanged when no crossing applies. A fault fails the scene.
func (s *staged) crossPortal(in look, met hit, out look) look {
	w := s.portalWorlds
	if w == nil {
		return out
	}
	id := w.surfaces[met.thing.thing]
	portal, ok := w.portals[id]
	if !ok {
		return out
	}
	cos := met.paintNormal(in.ray.Point(met.dist)).Dot(in.ray.Dir)
	front := cos < 0
	state := in.state.value()
	if top := state.portal; top != nil && top.surface == id && top.front != front {
		out.state = top.prior
		if top.place != nil {
			out.ray = top.place.RayIn(out.ray)
		}
		return out
	}
	for p := state.portal; p != nil; p = p.prior.value().portal {
		if p.surface == id && p.front != front {
			w.fail("non-nested portal exit")
			return out
		}
	}
	c := portal.Back
	if front {
		c = portal.Front
	}
	if c == (Crossing{}) || !portalSelected(in, id, c.weight(cos)) {
		return out
	}
	if state.depth >= MaxPortalDepth {
		w.fail("portal nesting limit exceeded")
		return out
	}
	table := s.table()
	state.portal = table.entry(portalEntry{id, front, in.state, c.Place})
	state.depth++
	if c.Hand != nil {
		if c.Stack == StackReplace {
			state.hands = [maxHands]HandID{}
			state.stacked = 0
		}
		if int(state.stacked) >= len(state.hands) {
			w.fail("portal hand stack limit exceeded")
			return out
		}
		state.hands[state.stacked] = *c.Hand
		state.stacked++
	}
	if c.Extant != nil {
		state.extant = *c.Extant
	}
	if c.Moment != nil {
		state.world = w.moments[*c.Moment]
	}
	if c.Place != nil {
		out.ray = maths.Ray{At: c.Place.Out(out.ray.At), Dir: c.Place.Orientation.Out(out.ray.Dir)}
	}
	return out.withInterned(table, state)
}
