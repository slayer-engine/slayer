package trace

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/trace/extant"
)

const maxPortalWorlds = 32

type portalWorlds struct {
	surfaces      paintIDs
	portals       map[SurfaceID]Portal
	moments       map[time.Duration]WorldID
	source, casts []*staged
	fault         atomic.Pointer[string]
	cells         int
	// solids holds each cast made, by shape and local cell size, so
	// things sharing a shape share one cast across every moment.
	solids map[castKey]shape.Shape
	// cut is whether casts choose a cut kind for each cell the surface
	// crosses, as the paint's VoxelCut asks
	cut bool
}

// fail records the first reason the worlds could not serve a ray.
func (w *portalWorlds) fail(reason string) { w.fault.CompareAndSwap(nil, &reason) }

// voxel is the cast world with the given id, or nil when there is none.
func (w *portalWorlds) voxel(id WorldID) *staged {
	if w == nil || int(id) >= len(w.casts) {
		return nil
	}
	return w.casts[id]
}

// scene is the world a ray in the given state is traced in.
func (w *portalWorlds) scene(state *rayState) *staged {
	s := state.value()
	if s.extant == extant.Voxel {
		return w.voxel(s.world)
	}
	return w.source[s.world]
}

// bind points every prepared world at the prepared paint.
func (w *portalWorlds) bind(p *preparedPaint) {
	for _, s := range w.source {
		s.prepared = p
	}
	for _, s := range w.casts {
		s.prepared = p
	}
	for t, id := range w.surfaces {
		p.ids[t] = id
	}
}

// clonePortalValue copies the value a pointer names, or keeps nil.
func clonePortalValue[T any](src *T) *T {
	if src == nil {
		return nil
	}
	val := *src
	return &val
}

// frozen is a copy of the crossing that later edits to the original cannot
// reach.
func (c Crossing) frozen() Crossing {
	c.Hand = clonePortalValue(c.Hand)
	c.Extant = clonePortalValue(c.Extant)
	c.Place = clonePortalValue(c.Place)
	c.Moment = clonePortalValue(c.Moment)
	c.Screen = clonePortalValue(c.Screen)
	return c
}

// preparePortalWorlds stages each moment world once and, when a voxel
// crossing needs it, casts each world, sharing casts between things.
func preparePortalWorlds(ctx context.Context, seen view, s *staged, config Paint, needVoxel bool) error {
	cell := config.VoxelCell
	if !finite(cell) || cell < 0 {
		return errors.New("trace: voxel cell must be nought or positive and finite")
	}
	if !config.Extant.World() {
		return errors.New("trace: expected world extant")
	}
	needVoxel = needVoxel || config.Extant == extant.Voxel
	for _, lamp := range seen.world.Lamps {
		_, c, _ := film.Carried(lamp)
		needVoxel = needVoxel || c.Extant != nil && *c.Extant == extant.Voxel
	}
	if !needVoxel && len(config.Portals) == 0 && len(config.Regions) == 0 {
		return nil
	}
	w := &portalWorlds{surfaces: paintSurfaceIDs(s), source: []*staged{s}, moments: map[time.Duration]WorldID{0: 0}, portals: make(map[SurfaceID]Portal), cut: config.VoxelCut}
	offsets := []time.Duration{0}
	add := func(c Crossing) error {
		if err := c.validatePortal(len(config.Hands)); err != nil {
			return err
		}
		if c.Extant != nil && *c.Extant == extant.Voxel {
			needVoxel = true
		}
		if c.Moment != nil {
			d := *c.Moment
			if _, ok := w.moments[d]; !ok {
				if len(offsets) >= maxPortalWorlds {
					return errors.New("trace: too many portal worlds")
				}
				if d > 0 && seen.at > math.MaxInt64-d || d < 0 && seen.at < math.MinInt64-d {
					return errors.New("trace: portal moment overflows")
				}
				w.moments[d] = WorldID(len(offsets))
				offsets = append(offsets, d)
			}
		}
		return nil
	}
	for _, p := range config.Portals {
		if p.Surface == 0 || uint64(p.Surface) > uint64(len(s.crowd.things)) {
			return fmt.Errorf("trace: unknown portal surface %d", p.Surface)
		}
		if _, ok := w.portals[p.Surface]; ok {
			return fmt.Errorf("trace: duplicate portal surface %d", p.Surface)
		}
		m := s.crowd.things[int(p.Surface)-1].thing.Material
		if m == nil || !(m.Through > 0) {
			return fmt.Errorf("trace: portal surface %d is not transmissive", p.Surface)
		}
		p.Front, p.Back = p.Front.frozen(), p.Back.frozen()
		if err := add(p.Front); err != nil {
			return err
		}
		if err := add(p.Back); err != nil {
			return err
		}
		w.portals[p.Surface] = p
	}
	for _, r := range config.Regions {
		if err := add(r.Start); err != nil {
			return err
		}
	}
	if len(w.portals) == 0 && len(offsets) == 1 && !needVoxel {
		return nil
	}
	budget := maxCastCells
	for i, d := range offsets {
		if err := ctx.Err(); err != nil {
			return err
		}
		v := seen
		v.at += d
		src := s
		if i > 0 {
			var err error
			if config.MomentWorld != nil {
				v.world, err = config.MomentWorld(ctx, v.at)
				if err != nil {
					return err
				}
				if v.world == nil {
					return errors.New("trace: missing moment world")
				}
				if err := ValidateClearState(v.world, nil); err != nil {
					return err
				}
				if err := validateOceanDirectSunWorld(v.world); err != nil {
					return err
				}
			}
			src, err = v.staging()
			if err != nil {
				return err
			}
			if len(src.crowd.things) != len(s.crowd.things) {
				return errors.New("trace: moment changed staged surface count")
			}
			for index, placed := range src.crowd.things {
				id := SurfaceID(index + 1)
				old := s.crowd.things[index].thing
				before, ok1 := seen.world.AuthorOf(old)
				after, ok2 := v.world.AuthorOf(placed.thing)
				if ok1 != ok2 || before != after {
					return fmt.Errorf("trace: moment changed surface identity %d", id)
				}
				if exists := w.surfaces[placed.thing]; exists != 0 && exists != id {
					return errors.New("trace: moment reordered staged surfaces")
				}
				w.surfaces[placed.thing] = id
				if _, ok := w.portals[id]; ok && (placed.thing.Material == nil || !(placed.thing.Material.Through > 0)) {
					return fmt.Errorf("trace: portal %d is no longer transmissive", id)
				}
			}
			w.source = append(w.source, src)
		}
		if needVoxel {
			cast, err := w.cast(ctx, v, src, cell, &budget)
			if err != nil {
				return err
			}
			w.casts = append(w.casts, cast)
		}
	}
	w.cells = maxCastCells - budget
	for _, scenes := range [][]*staged{w.source, w.casts} {
		for _, scene := range scenes {
			scene.portalWorlds = w
		}
	}
	return nil
}
