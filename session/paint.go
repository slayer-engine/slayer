package session

import (
	"context"
	"errors"
	"fmt"
	"github.com/slayer-engine/slayer/gpu"
	"image"

	"github.com/slayer-engine/ninjafilm/crystal"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

// paintRefusal returns the error for a request that asks for painting
// together with something painting cannot be drawn with: a composite
// pass, wire mode, a lens other than a pinhole, a lighting shortcut on
// the CPU, or on the GPU anything gpuPaintRefusal names. It returns nil
// when no painting is asked or none conflicts.
func (given asked) paintRefusal() error {
	if given.paint == nil {
		return nil
	}
	if given.onGPU {
		if err := given.gpuPaintRefusal(); err != nil {
			return err
		}
	}
	switch {
	case given.composite != nil:
		return errors.New("painting cannot use composite passes")
	case given.wire:
		return errors.New("painting cannot be combined with wire mode")
	case given.optics.aperture != 0 || given.glass != nil || given.frame != nil:
		return errors.New("painting requires a pinhole camera")
	case !given.onGPU && (given.fastLighting || given.restir || given.skyLooks || given.cachedLighting):
		return errors.New("painting cannot use GPU lighting shortcuts")
	}
	return nil
}

// gpuPaintRefusal names what a painted frame on the GPU cannot draw yet.
// The GPU paints only the primary hit of a whole pinhole frame in air,
// sampled in whole-width bands, by hands that read the visible layer.
// ReSTIR is refused because its resampling does not read the paint.
func (given asked) gpuPaintRefusal() error {
	paint := given.paint
	switch {
	case !given.nativeMeshes:
		return errors.New("GPU painting requires gpu-native")
	case given.restir:
		return errors.New("GPU painting cannot use restir: its resampling does not read the paint")
	case given.optics.closing != nil:
		return errors.New("GPU painting cannot draw an open shutter")
	case paint.Extant == extant.Voxel:
		return errors.New("GPU painting cannot draw the voxel extant")
	case paint.Screen != nil && paint.Screen.View == extant.Sextants:
		return errors.New("GPU painting cannot draw the sextants screen")
	case paint.Screen != nil:
		return errors.New("GPU painting cannot draw screen grain")
	case len(paint.Regions) != 0:
		return errors.New("GPU painting cannot draw a lens region")
	case paint.Pass != nil:
		return errors.New("GPU painting cannot draw a post-light pass")
	case len(paint.Portals) != 0:
		return errors.New("GPU painting cannot draw a portal")
	case paint.MomentWorld != nil:
		return errors.New("GPU painting cannot draw a moment world")
	case given.exactSamples > 0 || given.region != nil || len(given.initialMedia) > 0:
		return errors.New("GPU painting requires a full sampled frame starting in air")
	}
	return nil
}

// paintWorld turns the extant named in a job, "ray3d" or "voxel", into the
// tracer's kind. An empty name means ray3d. Any other name is refused.
func paintWorld(name string) (extant.Kind, error) {
	switch name {
	case "ray3d", "":
		return extant.Ray3D, nil
	case "voxel":
		return extant.Voxel, nil
	}
	return 0, fmt.Errorf("invalid world extant %q", name)
}

// paintScreen turns a job's screen into the tracer's screen spec. The view
// may be "sextants" or empty, and a grain becomes a crystal stock and its
// seed. A nil spec gives nil. An unknown view or bad crystal is refused.
func paintScreen(spec *job.Screen) (*trace.ScreenSpec, error) {
	if spec == nil {
		return nil, nil
	}
	screen := new(trace.ScreenSpec)
	switch spec.View {
	case "sextants":
		screen.View = extant.Sextants
	case "":
	default:
		return nil, fmt.Errorf("invalid screen view %q", spec.View)
	}
	if spec.Grain != nil {
		stock, err := crystal.New(spec.Grain.Micrometres())
		if err != nil {
			return nil, err
		}
		screen.Grain = &trace.GrainSpec{Crystal: stock, Seed: spec.Grain.Seed}
	}
	return screen, nil
}

// jobPaint turns a job's painting into the paint the tracer takes: the
// extant and screen, each hand built and numbered in order, the initial
// stack by hand name, and each lens region with its own hand, extant and
// screen. It refuses an unknown extant, hand kind or hand name.
func jobPaint(config job.Painting) (*trace.Paint, error) {
	kind, err := paintWorld(config.Extant)
	if err != nil {
		return nil, err
	}
	screen, err := paintScreen(config.Screen)
	if err != nil {
		return nil, err
	}
	paint := &trace.Paint{Extant: kind, Screen: screen, Stack: make([]trace.HandID, 0, len(config.Stack))}
	switch config.Cells {
	case "cubes", "":
	case "cut":
		paint.VoxelCut = true
	default:
		return nil, fmt.Errorf("invalid voxel cells %q", config.Cells)
	}
	ids := map[string]trace.HandID{}
	for i, spec := range config.Hands {
		palette := ""
		if spec.Pigments != nil {
			palette = spec.Pigments.Palette
		}
		h, err := hand.New(spec.Kind, palette, spec.Profile)
		if err != nil {
			return nil, fmt.Errorf("hand %s: %w", spec.Name, err)
		}
		paint.Hands = append(paint.Hands, trace.HandSpec{Name: spec.Name, Hand: h, AllRays: spec.Rays == "all"})
		ids[spec.Name] = trace.HandID(i + 1)
	}
	for _, name := range config.Stack {
		id, ok := ids[name]
		if !ok {
			return nil, fmt.Errorf("unknown stack hand %q", name)
		}
		paint.Stack = append(paint.Stack, id)
	}
	for _, spec := range config.Lens {
		var cross trace.Crossing
		if spec.Hand != "" {
			id, ok := ids[spec.Hand]
			if !ok {
				return nil, fmt.Errorf("unknown lens hand %q", spec.Hand)
			}
			cross.Hand = &id
			if spec.Stack == "replace" {
				cross.Stack = extant.StackReplace
			}
		}
		if spec.Extant != "" {
			kind, err := paintWorld(spec.Extant)
			if err != nil {
				return nil, err
			}
			cross.Extant = &kind
		}
		cross.Screen, err = paintScreen(spec.Screen)
		if err != nil {
			return nil, err
		}
		paint.Regions = append(paint.Regions, trace.LensRegion{Min: trace.UV{U: spec.Min[0], V: spec.Min[1]}, Max: trace.UV{U: spec.Max[0], V: spec.Max[1]}, Start: cross})
	}
	return paint, nil
}

// paintFrame draws one frame of a painting from the request's eye, lens,
// moment, size and sampling, and returns it with its evidence recorded. It
// stops early when the request's context ends.
func (given asked) paintFrame(world *thing.World, across float64) (*frame.Frame, gpu.Profile, error) {
	ctx := given.frameContext
	if ctx == nil {
		ctx = context.Background()
	}
	req := trace.PaintRequest{World: world, Eye: eyeFor(given, across), Lens: lensFor(given), At: given.at, Size: image.Pt(given.width, given.height), RaysPerSide: given.samples, InitialMedia: given.initialMedia, ExactSamples: given.exactSamples}
	if given.region != nil {
		req.Region = *given.region
	}
	if given.keeping != nil {
		req.Keeping = *given.keeping
	}
	if given.onGPU {
		if err := fastRefusal(given); err != nil {
			return nil, gpu.Profile{}, err
		}
		return gpu.PaintFrame(ctx, framesMode(given), given.restir, req, *given.paint)
	}
	pic, err := renderPaintWithEvidence(ctx, req, *given.paint)
	if err != nil {
		return nil, gpu.Profile{}, err
	}
	styleSextants(pic, *given.paint)
	return pic, gpu.Profile{}, nil
}
