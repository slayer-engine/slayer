package trace

import (
	"context"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/render/colour"
)

type lampProofFilm struct {
	colour maths.Light
	cover  float64
}

func (h lampProofFilm) Capture(PaintView) (CaptureSpec, error) { return CaptureSpec{}, nil }
func (h lampProofFilm) PrepareHand(context.Context, PaintInput) (HandSampler, error) {
	return func(q HandQuery) Deposit { return Deposit{Cover: h.cover, Reflectance: h.colour} }, nil
}

func saveLampProof(t *testing.T, name string, f *frame.Frame) {
	t.Helper()
	dir := os.Getenv("SLAYER_PAINT_PROOF_DIR")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, "lamp-"+name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, colour.Develop(f, 1))
	closed := file.Close()
	if err != nil || closed != nil {
		t.Fatal(err, closed)
	}
}

func TestPoweredLanternMatchedProof(t *testing.T) {
	w := thing.NewWorld()
	w.Add(thing.Thing{Shape: shape.Plane{}, Material: matte})
	w.Add(thing.Thing{Shape: shape.Sphere{Radius: .55}, Motion: resting(maths.V(0, .55, 0)), Material: matte})
	lampAt := maths.V(-1.8, 2.3, -1)
	spot := film.Spot{At: lampAt, Aim: maths.V(.2, 0, .2).Sub(lampAt).Unit(), Strength: maths.Grey(30), Cone: .62}
	w.Lamp(spot)
	w.Lamp(film.Flood{Strength: maths.Grey(.035)})
	name := "top"
	conf := Paint{Hands: []HandSpec{{Name: "base", Hand: lampProofFilm{maths.RGB(.08, .1, .6), .8}}, {Name: name, Hand: lampProofFilm{maths.RGB(1, .12, .04), .7}}}, Stack: []HandID{1}}
	req := PaintRequest{World: w, Eye: lookingAt(maths.V(0, 3.6, 4), maths.Vec{}), Size: image.Pt(112, 80), RaysPerSide: 2}
	var hard *frame.Frame
	for _, edge := range []string{"hard", "soft"} {
		if edge == "soft" {
			spot.Soft = .32
		}
		w.Lamps[0] = spot
		base := sampled(w, req.Eye, req.Lens, 0, req.Size.X, req.Size.Y, req.RaysPerSide)
		saveLampProof(t, edge+"-ordinary", base)
		under, err := RenderPaint(t.Context(), req, conf)
		if err != nil {
			t.Fatal(err)
		}
		saveLampProof(t, edge+"-underpaint", under)
		var push *frame.Frame
		for _, mode := range []string{"push", "replace"} {
			c := film.Carries{Hand: &name}
			if mode == "replace" {
				c.Stack = extant.StackReplace
			}
			w.Lamps[0] = film.Carry(spot, c)
			got, err := RenderPaint(t.Context(), req, conf)
			if err != nil {
				t.Fatal(err)
			}
			saveLampProof(t, edge+"-"+mode, got)
			changed, kept := 0, 0
			for i, v := range got.Pix {
				if v.Depth != base.Pix[i].Depth || v.Cover != base.Pix[i].Cover {
					t.Fatal("hand changed geometry", i)
				}
				if v != under.Pix[i] {
					changed++
				} else if v.Cover == 1 {
					kept++
				}
			}
			if changed < 200 || kept < 200 {
				t.Fatal("lit and clean floor", changed, kept)
			}
			if mode == "push" {
				push = got
			} else if slices.Equal(push.Pix, got.Pix) {
				t.Fatal("push and replace produced same image")
			}
		}
		if edge == "hard" {
			hard = push
		} else if slices.Equal(push.Pix, hard.Pix) {
			t.Fatal("softness produced no change")
		}
	}
}

func TestPoweredVoxelLampMatchedProof(t *testing.T) {
	w := thing.NewWorld()
	for _, x := range []float64{-1.2, 1.2} {
		w.Add(thing.Thing{Shape: shape.Sphere{Radius: .9}, Motion: resting(maths.V(x, 0, 0)), Material: matte})
	}
	spot := film.Spot{At: maths.V(-1.2, 0, 5), Aim: maths.V(0, 0, -1), Strength: maths.Grey(100), Cone: .25}
	w.Lamp(spot)
	w.Lamp(film.Flood{Strength: maths.Grey(.02)})
	req := PaintRequest{World: w, Eye: lookingAt(maths.V(0, 0, 5), maths.Vec{}), Lens: film.Pinhole{Wide: 55 * maths.Degree}, Size: image.Pt(120, 64), RaysPerSide: 1}
	base := sampled(w, req.Eye, req.Lens, 0, req.Size.X, req.Size.Y, 1)
	saveLampProof(t, "voxel-ordinary", base)
	kind := extant.Voxel
	w.Lamps[0] = film.Carry(spot, film.Carries{Extant: &kind})
	got, err := RenderPaint(t.Context(), req, Paint{VoxelCell: .36})
	if err != nil {
		t.Fatal(err)
	}
	saveLampProof(t, "voxel-selected", got)
	depth, silhouette := 0, 0
	for i, v := range got.Pix {
		old := base.Pix[i]
		if i%got.W >= got.W/2 && v != old {
			t.Fatal("voxel escaped lamp", i)
		}
		if v.Depth != old.Depth {
			depth++
			if math.IsInf(float64(v.Depth), 1) != math.IsInf(float64(old.Depth), 1) {
				silhouette++
			}
		}
	}
	if depth < 100 || silhouette < 1 {
		t.Fatal("missing voxel intersections or silhouette", depth, silhouette)
	}
}
