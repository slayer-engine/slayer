package trace

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"reflect"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
)

type paintSelection struct {
	uv          UV
	seed        uint32
	part, parts int
	// made is whether the selection was drawn: a zero selection was not.
	made bool
}

// sampleUV is the point of the picture, from zero to one on each side,
// that a ray through pixel (x, y) with the given offset in the pixel
// falls on, for a picture w wide and h high.
func sampleUV(x, y int, across, down float64, w, h int) UV {
	return UV{(float64(x) + .5 + across) / float64(w), (float64(y) + .5 + down) / float64(h)}
}

// start gives a look its paint at the point uv of the picture, keeping the
// look's own seed and share of the pixel's rays. See birth.
func (p *preparedPaint) start(in look, uv UV) look {
	return p.birth(in, paintSelection{uv, in.seed, in.part, in.parts, true})
}

// startExact gives a look its paint when a pixel is drawn with an exact
// count of rays. The seed comes from the pixel, and the look is ray index
// of count, so each pixel's rays are spread over the same strata.
func (p *preparedPaint) startExact(in look, uv UV, x, y, index, count int) look {
	return p.birth(in, paintSelection{uv, pcgHash(uint32(x) ^ pcgHash(uint32(y))), index, count, true})
}

// birth sets a look's paint selection and applies the lens regions that
// contain its point of the picture. A region that is selected for the
// look, by its cone, pushes or replaces the hand, and sets the extant and
// the moment, as a portal crossing would. A full stack marks the render
// invalid.
func (p *preparedPaint) birth(in look, sel paintSelection) look {
	in.paint = sel
	in.seed, in.part, in.parts = sel.seed, sel.part, sel.parts
	for i, r := range p.regions {
		u, v := sel.uv.U, sel.uv.V
		if u < r.Min.U || v < r.Min.V || u >= r.Max.U || v >= r.Max.V {
			continue
		}
		c := r.Start
		cosine := -p.camera.eye.Orientation.In(in.ray.Dir).Z
		if !portalSelected(in, SurfaceID(i+1), c.weight(cosine)) {
			continue
		}
		s := in.state.value()
		if c.Hand != nil {
			if c.Stack == StackReplace {
				s.stacked = 0
				s.hands = [maxHands]HandID{}
			}
			if s.stacked == maxHands {
				p.refuse(fmt.Sprintf("a lens region stacks a hand past "+
					"the %d a ray holds", maxHands))
				continue
			}
			s.hands[s.stacked] = *c.Hand
			s.stacked++
		}
		if c.Extant != nil {
			s.extant = *c.Extant
		}
		if c.Moment != nil {
			s.world = p.moments[*c.Moment]
		}
		if c.Place != nil {
			in.ray = maths.Ray{At: c.Place.Out(in.ray.At), Dir: c.Place.Orientation.Out(in.ray.Dir)}
		}
		in = in.withInterned(&p.states, s)
	}
	return in
}

type captureDecl interface {
	Capture(PaintView) (CaptureSpec, error)
}

// absentPaint reports whether a value is nil, including a nil pointer,
// func, map, slice or interface held inside an interface.
func absentPaint(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Func, reflect.Map, reflect.Slice, reflect.Interface:
		return r.IsNil()
	}
	return false
}

// prepare captures the reference pictures each hand and the pass ask for
// and has each one build its sampler. A hand that is also a pass gets its
// post sampler too. It refuses a capture on a scene with relativistic
// fields, a missing sampler, and a context that has ended.
func (p *preparedPaint) prepare(ctx context.Context, scene *staged, seen view, conf Paint) error {
	p.hands = make([]preparedHand, len(conf.Hands))
	for i, h := range conf.Hands {
		input, err := p.capture(ctx, scene, seen, h.Hand)
		if err != nil {
			return err
		}
		sampler, err := prepareSampler(ctx, h.Hand, input)
		if err != nil {
			return err
		}
		if sampler == nil {
			return fmt.Errorf("trace: hand %d prepared no sampler", i+1)
		}
		ph := preparedHand{sample: sampler, all: h.AllRays, name: h.Name}
		if post, ok := h.Hand.(PaintPass); ok {
			ph.post, err = preparePass(ctx, post, input)
			if err != nil {
				return err
			}
			if ph.post == nil {
				return errors.New("trace: hand prepared no post-light sampler")
			}
		}
		p.hands[i] = ph
	}
	if conf.Pass != nil {
		input, err := p.capture(ctx, scene, seen, conf.Pass)
		if err != nil {
			return err
		}
		p.sample, err = preparePass(ctx, conf.Pass, input)
		if err != nil {
			return err
		}
		if p.sample == nil {
			return errors.New("trace: paint pass prepared no sampler")
		}
	}
	return ctx.Err()
}

// initial checks the paint and builds the state every ray starts in: the
// extant and the initial stack. It refuses a stack or hand count that is
// too large, a duplicate or absent hand, an unknown hand in the stack, a
// nil pass, and a lens region that is not a proper part of the picture or
// has an invalid crossing.
func (p Paint) initial() (rayState, error) {
	s := rayState{extant: p.Extant}
	if !p.Extant.World() || len(p.Hands) > math.MaxUint16 || len(p.Stack) > maxHands {
		return s, errors.New("trace: invalid initial paint state")
	}
	names := map[string]bool{}
	for i, h := range p.Hands {
		if h.Name != "" && names[h.Name] {
			return s, fmt.Errorf("trace: duplicate hand name %q at hand %d", h.Name, i+1)
		}
		if absentPaint(h.Hand) {
			return s, fmt.Errorf("trace: invalid hand %d", i+1)
		}
		names[h.Name] = true
	}
	for _, id := range p.Stack {
		if id == 0 || int(id) > len(p.Hands) {
			return s, fmt.Errorf("trace: unknown hand %d", id)
		}
		s.hands[s.stacked] = id
		s.stacked++
	}
	if err := p.refuseKeyedMoments(); err != nil {
		return s, err
	}
	if p.Pass != nil && absentPaint(p.Pass) {
		return s, errors.New("trace: nil paint pass")
	}
	for i, r := range p.Regions {
		if !validUnit(r.Min.U) || !validUnit(r.Min.V) || !validUnit(r.Max.U) || !validUnit(r.Max.V) || r.Min.U >= r.Max.U || r.Min.V >= r.Max.V {
			return s, fmt.Errorf("trace: invalid lens region %d", i)
		}
		if err := r.Start.validatePortal(len(p.Hands)); err != nil {
			return s, err
		}
	}
	return s, nil
}

// stagePortalScene stages the fine view's scene and prepares its portal
// worlds exactly once. Every moment world is staged and every voxel cast
// is built in that one call. The fine view is used because the scene itself
// was staged from it, so the moment worlds are staged the same way.
//
// The voxel need is decided inside from the extant, the portals and the
// lamps' carried extants, so no flag is passed. Lamp states resolve
// afterward, across the source scene and every portal world.
func stagePortalScene(ctx context.Context, seen view, conf Paint) (*staged, error) {
	fine := seen.fine()
	scene, err := fine.staging()
	if err != nil {
		return nil, err
	}
	if err := preparePortalWorlds(ctx, fine, scene, conf, false); err != nil {
		return nil, err
	}
	if err := scene.resolveLampStates(conf.Hands, conf.lampEveryLeg); err != nil {
		return nil, err
	}
	return scene, nil
}

// bindPaint prepares conf's hands and pass against the staged scene and
// binds the result to the scene and its portal worlds. An empty paint does
// not come here: it takes the ordinary path, with nothing to bind.
func bindPaint(ctx context.Context, scene *staged, seen view, camera PaintView,
	conf Paint) (*preparedPaint, error) {
	prepared := &preparedPaint{camera: camera, ids: paintSurfaceIDs(scene), regions: conf.Regions}
	if w := scene.portalWorlds; w != nil {
		prepared.moments = w.moments
	}
	if err := prepared.prepare(ctx, scene, seen, conf); err != nil {
		return nil, err
	}
	scene.prepared = prepared
	if scene.portalWorlds != nil {
		scene.portalWorlds.bind(prepared)
	}
	return prepared, nil
}

// RenderPaint draws a request as a painting: the paint's hands and pass
// are prepared, its lens regions, stack and extant set on each ray, and
// the picture, or the chosen region of it, drawn by rows or with an exact
// count of rays. It refuses an invalid paint, size, region or sample
// count, and stops when the context or the keeping's stop ends.
func RenderPaint(ctx context.Context, req PaintRequest, conf Paint) (*frame.Frame, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state, err := conf.initial()
	if err != nil {
		return nil, err
	}
	side := req.RaysPerSide
	if req.ExactSamples != 0 {
		side = 1
	}
	seen, err := newView(req.World, req.Eye, req.Lens, req.At, req.Size.X, req.Size.Y, side)
	if err != nil {
		return nil, err
	}
	if req.ExactSamples < 0 || req.ExactSamples > mostPixels/req.Size.X/req.Size.Y {
		return nil, errors.New("trace: invalid exact paint sample count")
	}
	seen, err = seen.withInitialMedia(req.InitialMedia)
	if err != nil {
		return nil, err
	}
	camera, err := paintViewOf(seen)
	if err != nil {
		return nil, err
	}
	seen.lens = camera.lens
	box := image.Rectangle{Max: req.Size}
	if req.Region != (image.Rectangle{}) {
		if req.Region.Empty() || !req.Region.In(box) {
			return nil, fmt.Errorf("trace: invalid paint region %v", req.Region)
		}
		box = req.Region
	}
	keeping := req.Keeping
	if keeping.stop != nil {
		combined, cancel := context.WithCancel(ctx)
		stop := context.AfterFunc(keeping.stop, cancel)
		defer stop()
		defer cancel()
		if keeping.told() {
			return nil, keeping.stop.Err()
		}
		ctx = combined
	}
	keeping.stop = ctx
	scene, err := stagePortalScene(ctx, seen, conf)
	if err != nil {
		return nil, err
	}
	if !conf.asksNothing(req.World) {
		seen.prepared, err = bindPaint(ctx, scene, seen, camera, conf)
		if err != nil {
			return nil, err
		}
	}
	if state != (rayState{}) {
		seen.state = &state
	}
	// the final rays, until the picture is made: preparation is behind us
	// and nothing in the workers touches the evidence
	defer beginPaintStage(ctx, "render")()
	if req.ExactSamples != 0 {
		return exactRegionStaged(seen, scene, req.ExactSamples, keeping, box)
	}
	made := newPainting(keeping, seen, scene)
	if box != (image.Rectangle{Max: req.Size}) {
		made.picture = frame.New(box.Dx(), box.Dy())
		made.regionLeft, made.regionTop = box.Min.X, box.Min.Y
	}
	made.paint()
	if err := scene.refusal(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return made.picture, nil
}
