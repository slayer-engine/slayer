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
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/render/colour"
)

type portalProofFilm struct{}

func (portalProofFilm) Capture(PaintView) (CaptureSpec, error) { return CaptureSpec{}, nil }
func (portalProofFilm) PrepareHand(context.Context, PaintInput) (HandSampler, error) {
	return func(q HandQuery) Deposit { return Deposit{Reflectance: maths.RGB(.95, .2, .08), Cover: 1} }, nil
}
func savePortalProof(t *testing.T, name string, f *frame.Frame) {
	t.Helper()
	dir := os.Getenv("SLAYER_PAINT_PROOF_DIR")
	if dir == "" {
		return
	}
	file, err := os.Create(filepath.Join(dir, "portal-"+name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	enc := png.Encode(file, colour.Develop(f, 1))
	end := file.Close()
	if enc != nil || end != nil {
		t.Fatal(enc, end)
	}
}
func TestPortalMatchedProof(t *testing.T) {
	pane := portalPane()
	pane.Material.Index = 1.18
	mesh, err := shape.NewMesh([]maths.Vec{maths.V(-.68, 0, -.44), maths.V(-.68, 0, .44), maths.V(.68, 0, .44), maths.V(.68, 0, -.44)}, [][3]int{{0, 1, 2}, {2, 3, 0}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	pane.Shape = mesh
	ball := portalBall(maths.V(0, 0, -4), maths.Light{})
	ball.Shape = shape.Sphere{Radius: 1.15}
	ball.Material.Colour = maths.RGB(.05, .4, .8)
	world := &thing.World{Things: []*thing.Thing{pane, ball}, Lamps: []thing.Lamp{film.Flood{Strength: maths.Grey(.7)}, film.Sun{Toward: maths.V(1, 1, 1).Unit(), Strength: maths.Grey(.3)}}}
	req := PaintRequest{World: world, Size: image.Pt(96, 72), RaysPerSide: 2}
	id := HandID(1)
	kind := extant.Voxel
	place := maths.Subspace{Origin: maths.V(.7, 0, 0)}
	offset := time.Second
	conf := Paint{Hands: []HandSpec{{Hand: portalProofFilm{}, AllRays: true}}, VoxelCell: .45, MomentWorld: func(context.Context, time.Duration) (*thing.World, error) {
		w := *world
		b := *ball
		b.Motion = thing.Still(maths.Subspace{Origin: maths.V(0, .6, -4)})
		w.Things = []*thing.Thing{pane, &b}
		return &w, nil
	}}
	var plain, hard *frame.Frame
	for _, tc := range []struct {
		name string
		c    Crossing
	}{{"source", Crossing{}}, {"cone", Crossing{Cone: .2, Hand: &id}}, {"soft-cone", Crossing{Cone: .2, Soft: .15, Hand: &id}}, {"voxel", Crossing{Extant: &kind}}, {"place", Crossing{Place: &place}}, {"moment", Crossing{Moment: &offset}}} {
		conf.Portals = []Portal{{Surface: 1, Front: tc.c}}
		f, err := RenderPaint(t.Context(), req, conf)
		if err != nil {
			t.Fatal(err)
		}
		savePortalProof(t, tc.name, f)
		if plain == nil {
			plain = f
			continue
		}
		changed := 0
		for i, p := range f.Pix {
			if p != plain.Pix[i] {
				changed++
				if math.IsInf(float64(p.Depth), 1) {
					t.Fatalf("%s changed the sky outside its pane", tc.name)
				}
			}
		}
		if changed < 10 || changed >= len(f.Pix) {
			t.Fatalf("%s modified %d pixels", tc.name, changed)
		}
		if tc.name == "cone" {
			hard = f
		}
		if tc.name == "soft-cone" && slices.Equal(hard.Pix, f.Pix) {
			t.Fatal("soft cone matched hard cone")
		}
	}
}
