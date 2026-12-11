package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
)

// TestGPUPaintNamesUnsupportedViews holds that each thing the GPU cannot
// paint yet is refused on the GPU, by its own name.
func TestGPUPaintNamesUnsupportedViews(t *testing.T) {
	pass, err := painting.NewStyle("nocturne", 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*asked, *trace.Paint){
		"voxel":           func(_ *asked, p *trace.Paint) { p.Extant = extant.Voxel },
		"sextants":        func(_ *asked, p *trace.Paint) { p.Screen = &trace.ScreenSpec{View: extant.Sextants} },
		"screen grain":    func(_ *asked, p *trace.Paint) { p.Screen = &trace.ScreenSpec{} },
		"lens region":     func(_ *asked, p *trace.Paint) { p.Regions = []trace.LensRegion{{}} },
		"post-light pass": func(_ *asked, p *trace.Paint) { p.Pass = pass },
		"portal":          func(_ *asked, p *trace.Paint) { p.Portals = []trace.Portal{{}} },
		"moment world": func(_ *asked, p *trace.Paint) {
			p.MomentWorld = func(context.Context, time.Duration) (*thing.World, error) { return nil, nil }
		},
		"restir":       func(a *asked, _ *trace.Paint) { a.restir = true },
		"open shutter": func(a *asked, _ *trace.Paint) { a.optics.closing = &maths.Subspace{} },
		"gpu-native":   func(a *asked, _ *trace.Paint) { a.nativeMeshes = false },
	} {
		t.Run(name, func(t *testing.T) {
			paint := trace.Paint{}
			req := asked{paint: &paint, onGPU: true, nativeMeshes: true}
			change(&req, &paint)
			if err := req.paintRefusal(); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("got %v, want a refusal naming %q", err, name)
			}
		})
	}
}

// TestGPUPaintRefusesNothingPlain is the anti-test: a plain painted frame
// on gpu-native is not refused, and neither is a light shortcut with it,
// so the refusals above are each about their own thing.
func TestGPUPaintRefusesNothingPlain(t *testing.T) {
	for name, req := range map[string]asked{
		"plain":      {paint: &trace.Paint{}, onGPU: true, nativeMeshes: true},
		"fast light": {paint: &trace.Paint{}, onGPU: true, nativeMeshes: true, fastLighting: true, skyLooks: true, cachedLighting: true},
	} {
		if err := req.paintRefusal(); err != nil {
			t.Errorf("%s: refused with %v", name, err)
		}
	}
}
