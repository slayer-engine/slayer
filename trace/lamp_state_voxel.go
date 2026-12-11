package trace

import (
	"math"
	"slices"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/trace/extant"
)

// lampInterval narrows the span lo to hi along a ray to the part the lamp
// lights: for a beam, the stretch inside its reach, and for a spot or
// lit lamp, the stretch inside its cone. It returns the span and whether
// any is left. A lamp of another kind, or a cone of a half turn or more,
// leaves the span as it was.
func lampInterval(lamp film.Emitter, ray maths.Ray, lo, hi float64) (float64, float64, bool) {
	var at, axis maths.Vec
	var angle float64
	switch v := lamp.(type) {
	case *emit.Beam:
		launch := v.Point()
		d := ray.At.Sub(launch.At).Dot(launch.Toward)
		stride := ray.Dir.Dot(launch.Toward)
		length := v.Reach().InMetres()
		if stride == 0 {
			return lo, hi, d > 0 && d < length
		}
		a, b := -d/stride, (length-d)/stride
		lo, hi = max(lo, min(a, b)), min(hi, max(a, b))
		return lo, hi, lo < hi
	case *film.Spot:
		return lampInterval(*v, ray, lo, hi)
	case *emit.Lit:
		return lampInterval(*v, ray, lo, hi)
	case film.Spot:
		at, axis, angle = v.At, v.Aim.Unit(), v.Cone
	case emit.Lit:
		if v.Width == 0 {
			return lo, hi, true
		}
		at, axis, angle = v.At, v.Toward.Unit(), v.Width+v.Soft
	default:
		return lo, hi, true
	}
	if angle >= math.Pi {
		return lo, hi, true
	}
	if angle <= 0 {
		return 0, 0, false
	}
	p := ray.At.Sub(at)
	h := p.Dot(axis)
	k := ray.Dir.Dot(axis)
	cs := math.Cos(angle)
	c2 := cs * cs
	a := k*k - c2*ray.Dir.Dot(ray.Dir)
	b := 2 * (h*k - c2*p.Dot(ray.Dir))
	c := h*h - c2*p.Dot(p)
	cuts := [5]float64{lo, hi}
	n := 2
	add := func(t float64) {
		if t > lo && t < hi {
			cuts[n] = t
			n++
		}
	}
	if k != 0 {
		add(-h / k)
	}
	if a == 0 {
		if b != 0 {
			add(-c / b)
		}
	} else if disc := b*b - 4*a*c; disc >= 0 {
		root := math.Sqrt(disc)
		q := -.5 * (b + math.Copysign(root, b))
		if q != 0 {
			add(q / a)
			add(c / q)
		} else {
			add(-b / (2 * a))
		}
	}
	slices.Sort(cuts[:n])
	start, end := hi, lo
	for i := 1; i < n; i++ {
		mid := (cuts[i-1] + cuts[i]) * .5
		v := p.Add(ray.Dir.Scale(mid))
		if v.Dot(axis) >= cs*v.Len() {
			start = min(start, cuts[i-1])
			end = max(end, cuts[i])
		}
	}
	return start, end, start <= end
}

// lampVoxel looks for a lamp that turns the look into the other extant:
// a ray3d look into voxel, or a voxel look into ray3d. For each lamp that
// names that extant it finds the nearest thing the ray meets within the
// lamp's light in that world, and keeps it if the lamp wins the choice
// there. It returns that world, the look with the lamp applied, the hit
// and true. It returns false when no lamp wins or the world is empty.
func (s *staged) lampVoxel(seen look, source hit, found bool) (*staged, look, hit, bool) {
	state := seen.state.value()
	target := extant.Voxel
	if state.extant == extant.Voxel {
		target = extant.Ray3D
	}
	cast := s.portalWorlds.voxel(state.world)
	if target == extant.Ray3D && s.portalWorlds != nil {
		cast = s.portalWorlds.source[state.world]
	}
	if cast == nil || len(cast.crowd.nodes) == 0 {
		return nil, seen, hit{}, false
	}
	lo, hi, ok := cast.crowd.nodes[0].box.Hit(seen.ray, 0, nowhere)
	if !ok {
		return nil, seen, hit{}, false
	}
	var best hit
	best.dist = nowhere
	var chosen *stateLamp
	for i := range s.lampStates.sources {
		l := &s.lampStates.sources[i]
		if l.Extant == nil || *l.Extant != target {
			continue
		}
		a, b, ok := lampInterval(s.lamps[l.index], seen.ray, lo, hi)
		if !ok {
			continue
		}
		m, ok := cast.crowd.firstWithin(seen.ray, math.Nextafter(a, 0), math.Nextafter(min(b, best.dist), math.Inf(1)), false)
		if !ok || m.dist >= best.dist {
			continue
		}
		if found && m.dist > source.dist && s.portalWorlds.surfaces[m.thing.thing] != s.portalWorlds.surfaces[source.thing.thing] {
			continue
		}
		p := seen.ray.Point(m.dist)
		winner := cast.chooseLamp(seen, m.raised(p, seen.ray.Dir), m.normal(p, seen.ray.Dir))
		if winner == nil || winner.index != l.index {
			continue
		}
		best = m
		chosen = l
	}
	if chosen == nil {
		return nil, seen, hit{}, false
	}
	state.extant = target
	return cast, s.applyLamp(seen.withInterned(s.table(), state), chosen), best, true
}
