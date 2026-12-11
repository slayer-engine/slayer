package trace

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

type stateLamp struct {
	index int
	film.Carries
	hand HandID
}

type lampStates struct {
	sources  []stateLamp
	geometry bool
	// voxel is true when some lamp carries the voxel extant.
	voxel bool
	// primaryOnly is true when no lamp carries an extant, every hand a
	// lamp carries paints only the eye's own rays and no lamp replaces
	// the stack, so on a later leg the choice of lamp can change
	// nothing. Set by resolve.
	primaryOnly bool
	// everyLeg is true when lampAt must run on every hit, the way the
	// render drew before the skip. Set by resolve from the paint's
	// unexported field, so only tests and the benchmark reach it.
	everyLeg bool
}

// settled is whether lampAt could change nothing for seen, so that the
// shadow rays of choosing a lamp need not be cast. It is so on a later
// leg when only primary hands are carried, and on any ray when every
// lamp carries a hand the ray already holds and applyLamp would keep it.
// It is never so when everyLeg is set.
func (state *lampStates) settled(seen look) bool {
	if state.everyLeg {
		return false
	}
	if seen.onward && state.primaryOnly {
		return true
	}
	held := seen.state.value()
	for i := range state.sources {
		lamp := &state.sources[i]
		if lamp.Extant != nil || lamp.hand == 0 ||
			lamp.Stack != extant.StackPush || lamp.Accrue ||
			!slices.Contains(held.hands[:held.stacked], lamp.hand) {
			return false
		}
	}
	return true
}

// unwrapLamps replaces each carrying lamp in the list by the plain lamp
// inside it, in place, and gathers what they carried into one table. It
// notes whether any carries an extant and whether any names the voxel
// one. It returns nil when no lamp carries anything.
func unwrapLamps(lamps []thing.Lamp) *lampStates {
	var state *lampStates
	for i, lamp := range lamps {
		base, carries, ok := film.Carried(lamp)
		if !ok {
			continue
		}
		lamps[i] = base
		if state == nil {
			state = new(lampStates)
		}
		state.sources = append(state.sources, stateLamp{index: i, Carries: carries})
		state.geometry = state.geometry || carries.Extant != nil
		state.voxel = state.voxel ||
			carries.Extant != nil && *carries.Extant == extant.Voxel
	}
	return state
}

// resolve checks each carried state, names its hand's ID and decides
// primaryOnly. everyLeg turns the later-leg skip off for these states.
func (state *lampStates) resolve(hands []HandSpec, everyLeg bool) error {
	if state == nil {
		return nil
	}
	state.everyLeg = everyLeg
	for i := range state.sources {
		s := &state.sources[i]
		if s.Hand == nil && s.Extant == nil || s.Stack > extant.StackReplace || s.Hand == nil && s.Stack != extant.StackPush || s.Reach > film.ReachBounced || s.Extant != nil && !s.Extant.World() {
			return fmt.Errorf("trace: lamp %d carries invalid state", s.index)
		}
		if s.Hand != nil {
			// Computed fresh each call, so resolving again is harmless.
			// Duplicate names are refused when the paint is validated.
			s.hand = 0
			for j, h := range hands {
				if h.Name == *s.Hand && h.Name != "" {
					s.hand = HandID(j + 1)
					break
				}
			}
			if s.hand == 0 {
				return fmt.Errorf("trace: lamp %d carries unknown hand %q", s.index, *s.Hand)
			}
		}
	}
	state.primaryOnly = true
	for _, s := range state.sources {
		// A Replace lamp clears the hands a ray holds, on any leg, so
		// it is never skipped.
		if s.Extant != nil || s.hand == 0 || hands[s.hand-1].AllRays ||
			s.Stack == extant.StackReplace {
			state.primaryOnly = false
		}
	}
	return nil
}

// resolveLampStates resolves the lamp states of the scene and of every
// portal world it holds, passing everyLeg to each.
func (s *staged) resolveLampStates(hands []HandSpec, everyLeg bool) error {
	if w := s.portalWorlds; w != nil {
		for _, group := range [][]*staged{w.source, w.casts} {
			for _, world := range group {
				if err := world.lampStates.resolve(hands, everyLeg); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return s.lampStates.resolve(hands, everyLeg)
}

// lampDraw is a number from zero to one that picks a lamp for a look. It
// is stratified over the look's rays within a pixel, so that the lamps
// picked match their shares, and it is fixed for the same look.
func lampDraw(seen look) float64 {
	if p := seen.paint; p.made {
		seen.seed, seen.part, seen.parts = p.seed, p.part, p.parts
	}
	n := max(1, seen.parts)
	key := pcgHash(seen.seed ^ pcgHash(uint32(seen.state.value().depth)+0x4c414d50))
	return (float64((seen.part+int(key%uint32(n)))%n) + hashShare(pcgHash(key^uint32(seen.part)))) / float64(n)
}

// chooseLamp picks, for a point and normal, which carrying lamp lit it,
// with chance in proportion to the energy each gives there. It returns nil
// when none gives any.
func (s *staged) chooseLamp(seen look, point, normal maths.Vec) *stateLamp {
	var local [8]float64
	weights := local[:]
	if len(s.lampStates.sources) > len(local) {
		weights = make([]float64, len(s.lampStates.sources))
	}
	total := s.lampEnergy(seen, point, normal, maths.Grey(1), false, weights)
	pick := lampDraw(seen) * total
	for i := range s.lampStates.sources {
		if pick < weights[i] {
			return &s.lampStates.sources[i]
		}
		pick -= weights[i]
	}
	return nil
}

// lampEnergy is the luminance reaching a point from every lamp, direct and
// by the bounces of the look's gathering, seen through a tint. It adds
// each carrying lamp's share into weights, by its place among the
// carriers. A bounce counts for a carrier only if its reach is bounced.
// It returns the total, which chooseLamp divides by weights.
func (s *staged) lampEnergy(seen look, point, normal maths.Vec, tint maths.Light, bounced bool, weights []float64) float64 {
	var total float64
	from := s.lifted(point, normal)
	next := 0
	for i, lamp := range s.lamps {
		carrier := -1
		if next < len(s.lampStates.sources) && s.lampStates.sources[next].index == i {
			carrier = next
			next++
		}
		toward, far, light := lamp.Light(point, normal)
		if light == (maths.Light{}) {
			continue
		}
		gain := 1.
		reached := light
		if toward != (maths.Vec{}) {
			gain = max(0, normal.Dot(toward)) / math.Pi
			if gain == 0 {
				continue
			}
			reached = light.Times(s.unhidden(i, from, toward, far))
		}
		power := tint.Times(reached).Luminance() * gain
		total += power
		if carrier >= 0 && (!bounced || s.lampStates.sources[carrier].Reach == film.ReachBounced) {
			weights[carrier] += power
			peak := light
			switch lamp := lamp.(type) {
			case *emit.Beam:
				width := lamp.Radius().InMetres()
				ratio := width / (width + far*lamp.Slope())
				peak = lamp.Point().Strength.Scale(ratio * ratio)
			case *film.Spot:
				if lamp.Soft > 0 {
					peak = lamp.Strength.Scale(1 / (far * far))
				}
			case *emit.Lit:
				if lamp.Soft > 0 && lamp.Width > 0 {
					d := lamp.At.Sub(point).Len()
					peak = lamp.Strength.Scale(1 / (d * d))
				}
			case film.Spot:
				if lamp.Soft > 0 {
					peak = lamp.Strength.Scale(1 / (far * far))
				}
			case emit.Lit:
				if lamp.Soft > 0 && lamp.Width > 0 {
					d := lamp.At.Sub(point).Len()
					peak = lamp.Strength.Scale(1 / (d * d))
				}
			}
			total += max(0, (tint.Times(peak).Luminance()-tint.Times(light).Luminance())*gain)
			if sun, ok := lamp.(film.Sun); ok && sun.Disc {
				total += max(0, tint.Times(light).Luminance()*gain-power)
			}
		}
	}
	how := s.gatheringOf(seen)
	if s.lighting == nil && how.from == nil {
		return total
	}
	a, b := across(normal)
	scale := tint.Scale(1 / float64(how.looks))
	for j := range how.looks {
		v := how.way(j)
		way := a.Scale(v.X).Add(b.Scale(v.Y)).Add(normal.Scale(v.Z))
		ray := maths.Ray{At: from, Dir: way}
		if how.from != nil {
			if met, ok := s.crowd.blocker(ray); ok {
				p := ray.Point(met.dist)
				m := met.thing.thing.Material
				if m == nil {
					m = grey
				}
				n := met.normal(p, way)
				colour := m.Colour
				if met.thing.paint != nil {
					colour = texture.Sample(met.thing.paint, met.paintPoint(met.thing.at.In(p)), 0)
				}
				trans := scale
				if s.crowd.panes || len(s.volumes) > 0 {
					trans = trans.Times(s.transmit(from, way, max(0, met.dist-paneStep)))
				}
				total += trans.Times(emits(m, met.thing.shine, met.thing.at.In(p), 0)).Luminance()
				total += s.lampEnergy(seen.leg(ray, how.place(j)), met.raised(p, way), n, trans.Times(colour), true, weights)
				continue
			}
		}
		if s.lighting != nil {
			total += scale.Times(s.skyAlong(from, way)).Luminance()
		}
	}
	return total
}

// lampAt applies the carrying lamp that lit the hit, if one did. The look
// is returned as it was when no lamp is chosen or the lamp's extant is not
// the one the look is in.
func (s *staged) lampAt(seen look, met hit) look {
	p := seen.ray.Point(met.dist)
	chosen := s.chooseLamp(seen, met.raised(p, seen.ray.Dir), met.normal(p, seen.ray.Dir))
	if chosen == nil || chosen.Extant != nil && *chosen.Extant != seen.state.value().extant {
		return seen
	}
	return s.applyLamp(seen, chosen)
}

// applyLamp puts a lamp's hand on the look's stack, replacing the stack
// first if the lamp says replace. A pushed hand the stack already holds is
// not pushed again, unless the lamp accrues. A full stack leaves the look
// as it was, and marks the paint invalid unless the lamp accrues.
func (s *staged) applyLamp(seen look, lamp *stateLamp) look {
	state := seen.state.value()
	if lamp.hand != 0 {
		if lamp.Stack == extant.StackReplace {
			state.hands = [maxHands]HandID{}
			state.stacked = 0
		}
		if lamp.Stack == extant.StackPush && !lamp.Accrue &&
			slices.Contains(state.hands[:state.stacked], lamp.hand) {
			return seen
		}
		if int(state.stacked) >= len(state.hands) {
			if lamp.Accrue {
				return seen
			}
			if s.prepared != nil {
				s.prepared.refuse(fmt.Sprintf("a lamp stacks its hand past "+
					"the %d a ray holds", len(state.hands)))
			}
			return seen
		}
		state.hands[state.stacked] = lamp.hand
		state.stacked++
	}
	return seen.withInterned(s.table(), state)
}
