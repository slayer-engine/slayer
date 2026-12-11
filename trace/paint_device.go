package trace

import (
	"context"
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// NewPaintView makes the same pinhole projection used to prepare CPU hands.
func NewPaintView(req PaintRequest) (PaintView, error) {
	seen, err := newView(req.World, req.Eye, req.Lens, req.At, req.Size.X, req.Size.Y, 1)
	if err != nil {
		return PaintView{}, err
	}
	return paintViewOf(seen)
}

// ColourProbe finds, on the processor, the colour shading uses where a
// ray first meets a surface: a textured surface's colour at the hit, which
// a device that knows only each material's flat colour cannot find. It
// stages its world once, and is safe to share among goroutines, as the
// render's own workers share a staged world.
type ColourProbe struct {
	scene *staged
	seen  view
}

// NewColourProbe stages a request's world for colour probes over its view.
func NewColourProbe(req PaintRequest) (*ColourProbe, error) {
	seen, err := newView(req.World, req.Eye, req.Lens, req.At, req.Size.X, req.Size.Y, 1)
	if err != nil {
		return nil, err
	}
	return &ColourProbe{scene: stage(seen.world, seen.at), seen: seen}, nil
}

// Colour is the colour shading uses where ray first meets a surface, as
// a paint capture's Reflectance is, read at the width of a pixel of a
// frame across samples wide; and whether the ray met a surface at all.
func (probe *ColourProbe) Colour(ray maths.Ray, across int) (maths.Light, bool) {
	met, found := probe.scene.crowd.first(ray, 0)
	if !found {
		return maths.Light{}, false
	}
	wide := probe.seen.wide() * float64(probe.seen.width) / float64(max(1, across))
	asked := look{ray: ray, pixel: wide, grain: wide, part: 0, parts: 1,
		inside: probe.seen.inside, holding: probe.seen.holding}
	return capturedColour(asked, met), true
}

// SurfaceFilm is the mixed pigment and relief to shade at a primary hit.
type SurfaceFilm struct {
	Colour        maths.Light
	Normal        maths.Vec
	Height, Cover float64
}

// PrepareSurfaceHands prepares the primary surface samplers using references
// supplied by the drawer. The drawer shades the returned film at the hit.
func PrepareSurfaceHands(ctx context.Context, conf Paint, view PaintView, capture func(CaptureSpec) (PaintReferences, error)) (func(HandQuery) (SurfaceFilm, error), error) {
	state, err := conf.initial()
	if err != nil {
		return nil, err
	}
	p := &preparedPaint{}
	for _, h := range conf.Hands {
		if h.AllRays {
			return nil, fmt.Errorf("gpu: hand %q asks for secondary rays", h.Name)
		}
		if _, ok := h.Hand.(PaintPass); ok {
			return nil, fmt.Errorf("gpu: hand %q asks for a post-light pass", h.Name)
		}
		spec, err := h.Hand.Capture(view)
		if err != nil {
			return nil, err
		}
		if err = spec.validate(); err != nil {
			return nil, err
		}
		refs, err := capture(spec)
		if err != nil {
			return nil, err
		}
		sampler, err := prepareSampler(ctx, h.Hand, PaintInput{View: view, Refs: refs})
		if err != nil {
			return nil, err
		}
		if sampler == nil {
			return nil, fmt.Errorf("hand %q prepared no sampler", h.Name)
		}
		p.hands = append(p.hands, preparedHand{sample: sampler, name: h.Name})
	}
	return func(q HandQuery) (SurfaceFilm, error) {
		film := p.mixSurface(look{ray: q.Ray, state: &state}, q, q.Reflectance, maths.Vec{})
		if why := p.fault.Load(); why != nil {
			return SurfaceFilm{}, fmt.Errorf("trace: %s", *why)
		}
		if film.glow.Alpha != 0 {
			return SurfaceFilm{}, fmt.Errorf("gpu: surface hand requests post-light glow")
		}
		return SurfaceFilm{film.colour, film.normal, film.height, film.cover}, nil
	}, nil
}
