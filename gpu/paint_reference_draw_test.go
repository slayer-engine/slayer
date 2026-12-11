//go:build darwin && draw

package gpu

import (
	"context"
	"github.com/slayer-engine/scrith/elements/water/arid"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

type visibleProbe struct {
	input trace.PaintInput
	spec  trace.CaptureSpec
}

func (p *visibleProbe) Capture(trace.PaintView) (trace.CaptureSpec, error) { return p.spec, nil }
func (p *visibleProbe) Prepare(_ context.Context, input trace.PaintInput) (trace.PaintSampler, error) {
	p.input = input
	return func(trace.PaintQuery) trace.PaintResult { return trace.PaintResult{} }, nil
}

func paintSpheres() *thing.World {
	world := thing.NewWorld()
	for i := range 4 {
		world.Add(thing.Thing{Shape: shape.Sphere{Radius: 0.7}, Motion: at(float64(i%2)*2-1, float64(i/2)*2-1, -6), Material: &thing.Material{Colour: maths.RGB(.2, .3, .4), Glow: maths.Grey(.1)}})
	}
	world.Lamp(thing.Sun(maths.V(0, 0, 1), maths.Grey(1)))
	return world
}

// TestGPUVisibleCaptureMatchesCPU holds the GPU's visible capture of four
// flat-coloured spheres to the CPU's.
func TestGPUVisibleCaptureMatchesCPU(t *testing.T) {
	visibleCaptureMatches(t, paintSpheres())
}

// TestGPUVisibleCaptureMatchesCPUTextured holds a textured surface's
// reflectance, which the kernel cannot know, to the CPU's at every texel:
// spheres banded red, green and blue by latitude.
func TestGPUVisibleCaptureMatchesCPUTextured(t *testing.T) {
	world := paintSpheres()
	for i := range world.Things {
		world.Things[i].Material.Texture = texture.Banded{
			Paints: []maths.Light{maths.RGB(.8, .1, .1), maths.RGB(.1, .7, .1), maths.RGB(.1, .1, .9)}}
	}
	visibleCaptureMatches(t, world)
}

// visibleCaptureMatches holds the GPU's visible capture of a world to the
// CPU's at 270 by 240: kind, surface and region at all but one texel in
// 200, and geometry, light and reflectance where both met a surface.
func visibleCaptureMatches(t *testing.T, world *thing.World) {
	t.Helper()
	size := image.Pt(270, 240)
	p := &visibleProbe{spec: trace.CaptureSpec{Size: size, Visible: &trace.LayerSpec{Channels: trace.PaintAnchor | trace.PaintReflectance | trace.PaintRadiance | trace.PaintOutwardNormal}}}
	_, err := trace.RenderPaintPass(t.Context(), trace.PaintRequest{World: world, Lens: film.Pinhole{}, Size: size, RaysPerSide: 1}, p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := CapturePaint(t.Context(), world, p.input.View, p.spec)
	if err != nil {
		t.Fatal(err)
	}
	apart, met := 0, 0
	for y := range size.Y {
		for x := range size.X {
			a, _ := p.input.Refs.Visible.At(x, y)
			b, _ := got.Visible.At(x, y)
			if a.Hit.Kind != b.Hit.Kind || a.Hit.Surface != b.Hit.Surface || a.Hit.Region != b.Hit.Region || a.Hit.Available != b.Hit.Available {
				apart++
				continue
			}
			if a.Hit.Kind == trace.HitSurface {
				met++
				if math.Abs(a.Hit.Depth-b.Hit.Depth) > a.Hit.Depth*1e-4 || a.Hit.Point.Sub(b.Hit.Point).Len() > 6e-4 || a.Hit.OutwardNormal.Sub(b.Hit.OutwardNormal).Len() > 1e-3 || a.Hit.Anchor.Local.Sub(b.Hit.Anchor.Local).Len() > 1e-4 {
					t.Fatalf("geometry at %d,%d: %+v vs %+v", x, y, a.Hit, b.Hit)
				}
			}
			for _, v := range [][2]maths.Light{{a.Radiance, b.Radiance}, {a.Reflectance, b.Reflectance}} {
				if math.Abs(v[0].R-v[1].R) > 1e-3 || math.Abs(v[0].G-v[1].G) > 1e-3 || math.Abs(v[0].B-v[1].B) > 1e-3 {
					t.Fatalf("light at %d,%d: %v", x, y, v)
				}
			}
		}
	}
	if met == 0 || apart > size.X*size.Y/200 {
		t.Fatalf("%d common hits and %d disagreements", met, apart)
	}
}

func TestGPUWatercolorMatchesCPU(t *testing.T) {
	world := paintSpheres()
	wash, err := hand.New("watercolor", "", map[string]float64{"hardness": .17, "splay": .68, "density": .55, "intensity": .91, "rim": .23, "wobble": .20})
	if err != nil {
		t.Fatal(err)
	}
	conf := trace.Paint{Hands: []trace.HandSpec{{Name: "wash", Hand: wash}}, Stack: []trace.HandID{1}}
	req := trace.PaintRequest{World: world, Lens: film.Pinhole{}, Size: image.Pt(270, 240), RaysPerSide: 1}
	cpu, err := trace.RenderPaint(t.Context(), req, conf)
	if err != nil {
		t.Fatal(err)
	}
	device, profile, err := PaintFrame(t.Context(), NativeMeshes, false, req, conf)
	if err != nil {
		t.Fatal(err)
	}
	if profile.CaptureTexels == 0 || profile.CaptureGPU <= 0 {
		t.Fatalf("missing capture profile: %+v", profile)
	}
	found := compare(cpu, device, req.Size.X, req.Size.Y)
	t.Logf("paint difference: %+v", found)
	for _, problem := range findings(found, exact) {
		t.Error(problem)
	}
}

func TestGPUCaptureRefusesWhatItCannotFill(t *testing.T) {
	for name, spec := range map[string]trace.CaptureSpec{
		"distant":          {Distant: &trace.DistantSpec{}},
		"radial curvature": {Visible: &trace.LayerSpec{Channels: trace.PaintRadialCurvature}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := CapturePaint(t.Context(), paintSpheres(), trace.PaintView{}, spec)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("got %v", err)
			}
		})
	}
	for name, solid := range map[string]shape.Shape{"height field": new(shape.HeightField), "sea": new(arid.Sea)} {
		t.Run(name, func(t *testing.T) {
			world := thing.NewWorld()
			world.Add(thing.Thing{Shape: solid})
			_, err := paintThings(world)
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
