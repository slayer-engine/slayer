package trace

import (
	"fmt"
	"image"
	imagedraw "image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/render/colour"
)

// TestZZOrcaMoves draws each of the orca's moves as panels side by side:
// the parametric skin, the voxset cast from it once at rest and bound to
// its skeleton, and the skeleton beneath, all posed alike, on a blue sky,
// from the side, the camera following, over the water's surface. Beside
// each it draws the cut: one whole frame that cuts between the skin,
// traced, and the voxset each second. Frames are <move>-NNN.png and
// <move>-cut-NNN.png in the folder ORCA_MOVES names, twelve a second;
// ORCA_MOVE draws one move alone.
func TestZZOrcaMoves(t *testing.T) {
	out := os.Getenv("ORCA_MOVES")
	if out == "" {
		t.Skip("ORCA_MOVES names the folder")
	}
	profile, ok := whales.Default().Get("orca")
	if !ok {
		t.Fatal("no orca in the whales' book")
	}
	moves := whales.Moves()
	if one := os.Getenv("ORCA_MOVE"); one != "" {
		moves = []whales.Move{whales.Move(one)}
	}
	const perSecond = 12
	tile, whole := image.Pt(640, 480), image.Pt(960, 540)
	rig, err := profile.Voxels(voxel.Casting{Across: 48})
	if err != nil {
		t.Fatal(err)
	}
	water, err := surfaceSlab()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range moves {
		length, ok := m.Length()
		if !ok {
			t.Fatalf("no move %q", m)
		}
		frames := int(length.Seconds()*perSecond) + 1
		set, err := rig.Performing(m)
		if err != nil {
			t.Fatal(err)
		}
		voxels := []thing.Thing{{Shape: set, Motion: thing.Still(maths.NewSubspace(rig.Middle(), maths.Local().Orientation, 1)),
			Material: &thing.Material{Texture: set.Paint()}}}
		draw := func(body []thing.Thing, eye maths.Subspace, at time.Duration, size image.Point) image.Image {
			world := thing.NewWorld()
			for _, p := range body {
				world.Add(p)
			}
			world.Add(water)
			world.Sky = even(maths.RGB(.2, .42, .7))
			world.Lamp(film.Sun{Toward: maths.V(-.4, 1, .6), Strength: maths.RGB(1.6, 1.5, 1.35)})
			req := PaintRequest{World: world, Eye: eye, Lens: film.Pinhole{Wide: 50 * maths.Degree}, At: at, Size: size, RaysPerSide: 2}
			got, err := RenderPaint(t.Context(), req, Paint{})
			if err != nil {
				t.Fatal(err)
			}
			return colour.Develop(got, 1)
		}
		began := time.Now()
		for i := range frames {
			at := time.Duration(i) * time.Second / perSecond
			skin, bones, err := profile.Perform(m, at, maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			eye := following(skin)
			sheet := image.NewRGBA(image.Rect(0, 0, tile.X*3, tile.Y))
			for col, body := range [][]thing.Thing{skin, voxels, bones} {
				corner := image.Pt(col*tile.X, 0)
				imagedraw.Draw(sheet, image.Rectangle{Min: corner, Max: corner.Add(tile)}, draw(body, eye, at, tile), image.Point{}, imagedraw.Src)
			}
			cut := skin
			if i/perSecond%2 == 1 {
				cut = voxels
			}
			writePNG(t, filepath.Join(out, fmt.Sprintf("%s-%03d.png", m, i)), sheet)
			writePNG(t, filepath.Join(out, fmt.Sprintf("%s-cut-%03d.png", m, i)), draw(cut, eye, at, whole))
		}
		t.Logf("%s: %d frames over %v in %v", m, frames, length, time.Since(began).Round(time.Second))
	}
}

// following is an eye from the side, +z, eleven metres off, level with
// the middle of the box the skin fills and looking straight at it.
func following(skin []thing.Thing) maths.Subspace {
	low, high := maths.V(math.Inf(1), math.Inf(1), math.Inf(1)), maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, part := range skin {
		drawn, ok := part.Shape.(*mesh.Mesh)
		if !ok {
			continue
		}
		for _, p := range drawn.Points() {
			q := part.At(0).Out(p)
			low = maths.V(min(low.X, q.X), min(low.Y, q.Y), min(low.Z, q.Z))
			high = maths.V(max(high.X, q.X), max(high.Y, q.Y), max(high.Z, q.Z))
		}
	}
	middle := low.Add(high).Scale(.5)
	return lookingAt(middle.Add(maths.V(0, 0, 11)), middle)
}

// surfaceSlab is the water's surface as a thin dark slab whose top is at
// y = 0, 60 m along x and 8 m across z, so from above it is the sea below
// and from beneath the surface overhead, and it never reaches the eye.
func surfaceSlab() (thing.Thing, error) {
	low, high := maths.V(-30, -.03, -4), maths.V(30, 0, 4)
	var corners []maths.Vec
	for i := range 8 {
		pick := func(bit int, a, b float64) float64 {
			if i&bit == 0 {
				return a
			}
			return b
		}
		corners = append(corners, maths.V(pick(1, low.X, high.X), pick(2, low.Y, high.Y), pick(4, low.Z, high.Z)))
	}
	faces := [][3]int{{0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5}, {0, 1, 5}, {0, 5, 4},
		{2, 6, 7}, {2, 7, 3}, {0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}}
	slab, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		return thing.Thing{}, err
	}
	return thing.Thing{Shape: slab, Motion: thing.Still(maths.Local()),
		Material: &thing.Material{Colour: maths.RGB(.03, .12, .2)}}, nil
}

// writePNG writes a picture to a file.
func writePNG(t *testing.T, path string, picture image.Image) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, picture)
	if closed := file.Close(); err != nil || closed != nil {
		t.Fatal(err, closed)
	}
}
