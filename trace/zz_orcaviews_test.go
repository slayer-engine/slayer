package trace

import (
	"image"
	imagedraw "image/draw"
	"image/png"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/render/colour"
)

// fromTheFish is the orca's paint read from a net placed at middle: a
// point in the net's space, carried to the fish's own, then to the point
// of its rest shape nearest it, where its markings are.
type fromTheFish struct {
	paint  texture.Texture
	body   *mesh.Mesh
	at     maths.Subspace
	middle maths.Vec
}

// At is the fish's paint at the rest point nearest the net's point.
func (f fromTheFish) At(p maths.Vec) maths.Light {
	local := f.at.In(p.Add(f.middle))
	if rest, ok := f.body.NearestRestPoint(local); ok {
		return f.paint.At(rest)
	}
	return f.paint.At(local)
}

// TestZZOrcaViews draws the orca, still and dorsal up, on a blue sky, in
// one picture: the mesh along the top row, its voxel cast as a ronin (cut,
// nothing a millimetre thick lost) below it, and the cast netted at the
// foot, each from above, from below and from the side, nose to the right.
// ORCA_SHEET names the file; ORCA_ACROSS the voxels along its length
// (default 48).
func TestZZOrcaViews(t *testing.T) {
	out := os.Getenv("ORCA_SHEET")
	if out == "" {
		t.Skip("ORCA_SHEET names the file")
	}
	across := 48
	if text := os.Getenv("ORCA_ACROSS"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil {
			t.Fatal(err)
		}
		across = n
	}
	profile, ok := whales.Default().Get("orca")
	if !ok {
		t.Fatal("no orca in the whales' book")
	}
	// the orca is built y up, nose to +x, as the world is
	began := time.Now()
	parts, err := profile.Swim(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("swum in %v", time.Since(began))
	whole := thing.NewWorld()
	var cast []voxel.Part
	for _, p := range parts {
		if p.Shape == nil || p.Hidden() {
			continue
		}
		whole.Add(p)
		part := voxel.Part{Shape: p.Shape, At: p.At(0)}
		if p.Material != nil {
			part.Colour, part.Texture = p.Material.Colour, p.Material.Texture
		}
		cast = append(cast, part)
	}
	// a ronin: nothing a millimetre thick is lost, and each surface voxel
	// takes the cut of its faces
	began = time.Now()
	grid, middle, err := voxel.Casting{Across: across, Cut: true, Finest: .001}.Cast(cast)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("cast in %v", time.Since(began))
	still := thing.Still(maths.NewSubspace(middle, maths.Local().Orientation, 1))
	voxels := thing.NewWorld()
	voxels.Add(thing.Thing{Shape: grid, Motion: still, Material: &thing.Material{Texture: grid.Paint()}})
	// the net: the cast's surface contoured and relaxed, a mesh a paint
	began = time.Now()
	skins, err := grid.FittedSurface(1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("netted in %v, %d paints", time.Since(began), len(skins))
	// the net is painted from the fish, not the voxels: each point of it
	// asks the orca's own paint, carried from the net's space to the fish's
	netted := thing.NewWorld()
	body, ok := parts[0].Shape.(*mesh.Mesh)
	if !ok {
		t.Fatalf("the orca is a %T, not a mesh", parts[0].Shape)
	}
	fish := fromTheFish{paint: parts[0].Material.Texture, body: body, at: parts[0].At(0), middle: middle}
	for _, skin := range skins {
		netted.Add(thing.Thing{Shape: skin.Mesh, Motion: still, Material: &thing.Material{Texture: fish}})
	}
	length := grid.Bounds().Max.Sub(grid.Bounds().Min)
	long := max(length.X, length.Y, length.Z)
	t.Logf("%d parts, grid %v voxels of %.3f, %.2f long, middle %v", len(cast), grid.Dims(), grid.Size(), long, middle)
	rows := []*thing.World{whole, voxels, netted}
	for _, w := range rows {
		w.Sky = even(maths.RGB(.2, .42, .7))
		w.Lamp(film.Sun{Toward: maths.V(-.4, 1, .6), Strength: maths.RGB(1.6, 1.5, 1.35)})
	}
	far := 2.2 * long
	// each view keeps the nose (+x) to the right of the picture: a
	// picture's right is its forward crossed with its up
	above := middle.Add(maths.V(0, far, 0))
	below := middle.Add(maths.V(0, -far, 0))
	views := []maths.Subspace{
		{Origin: above, Orientation: maths.LookAtUp(above, middle, maths.ZAxis.Neg())},
		{Origin: below, Orientation: maths.LookAtUp(below, middle, maths.ZAxis)},
		lookingAt(middle.Add(maths.V(0, 0, far)), middle),
		// the head, close, from the side and a little below, for the mouth
		lookingAt(maths.V(2.5, -.25, 2.2), maths.V(2.6, -.05, 0)),
	}
	tile := image.Pt(640, 320)
	sheet := image.NewRGBA(image.Rect(0, 0, tile.X*len(views), tile.Y*len(rows)))
	for row, w := range rows {
		for col, eye := range views {
			req := PaintRequest{World: w, Eye: eye, Lens: film.Pinhole{Wide: 38 * maths.Degree}, Size: tile, RaysPerSide: 3}
			got, err := RenderPaint(t.Context(), req, Paint{})
			if err != nil {
				t.Fatal(err)
			}
			at := image.Pt(col*tile.X, row*tile.Y)
			imagedraw.Draw(sheet, image.Rectangle{Min: at, Max: at.Add(tile)}, colour.Develop(got, 1), image.Point{}, imagedraw.Src)
		}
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
