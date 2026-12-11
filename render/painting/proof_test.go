package painting

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/trace"
)

func TestMatchedNocturneProof(t *testing.T) {
	world := thing.NewWorld()
	for _, b := range []struct {
		position maths.Vec
		radius   float64
		glow     maths.Light
	}{{maths.V(-.65, -.2, -3.8), .7, maths.RGB(.8, .2, .1)}, {maths.V(1.7, .4, -9), 2, maths.RGB(.1, .6, .4)}} {
		world.Add(thing.Thing{Shape: shape.Sphere{Radius: b.radius}, Motion: thing.Still(maths.Subspace{Origin: b.position}), Material: &thing.Material{Glow: b.glow}})
	}
	req := trace.PaintRequest{World: world, Size: image.Pt(128, 80), RaysPerSide: 2}
	ordinary, err := trace.Sampled(world, req.Eye, req.Lens, 0, req.Size.X, req.Size.Y, req.RaysPerSide)
	if err != nil {
		t.Fatal(err)
	}
	proof := func(name string, picture *frame.Frame) {
		if dir := os.Getenv("SLAYER_PAINT_PROOF_DIR"); dir != "" {
			file, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, colour.Develop(picture, 1))
			closed := file.Close()
			if err != nil || closed != nil {
				t.Fatalf("proof write: %v %v", err, closed)
			}
		}
	}
	proof("ordinary", ordinary)
	previous := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(previous)
	var plain *frame.Frame
	for _, name := range []string{"nocturne", "nocturne-outline"} {
		style, err := NewStyle(name, 5, 7)
		if err != nil {
			t.Fatal(err)
		}
		runtime.GOMAXPROCS(1)
		a, err := trace.RenderPaintPass(t.Context(), req, style)
		if err != nil {
			t.Fatal(err)
		}
		runtime.GOMAXPROCS(4)
		b, err := trace.RenderPaintPass(t.Context(), req, style)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(a.Pix, b.Pix) {
			t.Fatal("worker-dependent", name)
		}
		proof(name, a)
		near, far, sky, changed := 0, 0, 0, 0
		for i, p := range a.Pix {
			o := ordinary.Pix[i]
			if p.Cover != o.Cover || p.Depth != o.Depth {
				t.Fatal("altered geometry", i, p, o)
			}
			switch {
			case math.IsInf(float64(o.Depth), 1):
				if p.Light() != o.Light() {
					sky++
				}
			case o.Depth >= 7 && o.Cover == 1:
				if p.Light() != o.Light() {
					far++
				}
			case o.Cover == 1 && o.Depth < 5:
				if p == o {
					near++
				}
			}
			if plain != nil && p != plain.Pix[i] {
				changed++
			}
		}
		if near == 0 || far == 0 || sky == 0 {
			t.Fatalf("%s: near unchanged %d, far changed %d, sky changed %d", name, near, far, sky)
		}
		if plain != nil && changed == 0 {
			t.Fatal("outline did not affect the picture")
		}
		plain = a
	}
}
