package trace

import (
	"image"
	imagedraw "image/draw"
	"image/png"
	"os"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
)

// TestZZOrcaSpyHop draws the orca's head as it spy-hops, on a blue sky,
// to set beside photographs of orcas doing it: from the throat's side,
// three quarters on, and side on, in one picture. ORCA_SPYHOP names the
// file.
func TestZZOrcaSpyHop(t *testing.T) {
	out := os.Getenv("ORCA_SPYHOP")
	if out == "" {
		t.Skip("ORCA_SPYHOP names the file")
	}
	profile, ok := whales.Default().Get("orca")
	if !ok {
		t.Fatal("no orca in the whales' book")
	}
	parts, err := profile.SpyHop(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	top := maths.V(0, -1e9, 0)
	for _, p := range parts {
		if p.Shape == nil || p.Hidden() {
			continue
		}
		world.Add(p)
		body, ok := p.Shape.(*mesh.Mesh)
		if !ok {
			continue
		}
		for _, point := range body.Points() {
			if q := p.At(0).Out(point); q.Y > top.Y {
				top = q
			}
		}
	}
	world.Sky = even(maths.RGB(.2, .42, .7))
	world.Lamp(film.Sun{Toward: maths.V(.5, 1, .6), Strength: maths.RGB(1.6, 1.5, 1.35)})
	// the head's middle, a little below the snout's tip
	head := maths.V(top.X, top.Y-.6, top.Z)
	t.Logf("snout at %v", top)
	views := []maths.Vec{maths.V(2.6, -.3, .4), maths.V(1.9, -.3, 1.9), maths.V(.2, -.3, 2.7)}
	tile := image.Pt(640, 640)
	sheet := image.NewRGBA(image.Rect(0, 0, tile.X*len(views), tile.Y))
	for col, from := range views {
		req := PaintRequest{World: world, Eye: lookingAt(head.Add(from), head), Lens: film.Pinhole{Wide: 38 * maths.Degree},
			Size: tile, RaysPerSide: 3}
		got, err := RenderPaint(t.Context(), req, Paint{})
		if err != nil {
			t.Fatal(err)
		}
		at := image.Pt(col*tile.X, 0)
		imagedraw.Draw(sheet, image.Rectangle{Min: at, Max: at.Add(tile)}, colour.Develop(got, 1), image.Point{}, imagedraw.Src)
	}
	file, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, sheet)
	if closed := file.Close(); err != nil || closed != nil {
		t.Fatal(err, closed)
	}
}
