package trace

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/render/colour"
)

// TestZZOrcaVoxset draws the orca as a ronin, cast into one voxset,
// turning once while its voxels fly out from its middle at their own size
// and come back: ORCA_OUT names the folder for its frames, ORCA_FRAMES how
// many (default 72), ORCA_ACROSS the voxels along its length (default 48),
// ORCA_SECONDS the film's length (default 6).
func TestZZOrcaVoxset(t *testing.T) {
	out := os.Getenv("ORCA_OUT")
	if out == "" {
		t.Skip("ORCA_OUT names the folder")
	}
	number := func(name string, fallback float64) float64 {
		if text := os.Getenv(name); text != "" {
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		return fallback
	}
	frames, across, seconds := int(number("ORCA_FRAMES", 72)), int(number("ORCA_ACROSS", 48)), number("ORCA_SECONDS", 6)
	profile, ok := whales.Default().Get("orca")
	if !ok {
		t.Fatal("no orca in the whales' book")
	}
	// the orca is built y up, nose to +x, as the world is
	parts, err := profile.Swim(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	var cast []voxel.Part
	for _, p := range parts {
		if p.Shape == nil || p.Hidden() {
			continue
		}
		part := voxel.Part{Shape: p.Shape, At: p.At(0)}
		if p.Material != nil {
			part.Colour, part.Texture = p.Material.Colour, p.Material.Texture
		}
		cast = append(cast, part)
	}
	grid, _, err := voxel.Cast(cast, across)
	if err != nil {
		t.Fatal(err)
	}
	length := grid.Bounds().Max.Sub(grid.Bounds().Min)
	long := max(length.X, length.Y, length.Z)
	t.Logf("%d parts, grid %v voxels of %.3f, %.2f long", len(cast), grid.Dims(), grid.Size(), long)
	running := time.Duration(seconds * float64(time.Second))
	// out between a fifth and four fifths of the film, furthest at the
	// middle, home before and after
	explode := func(home voxel.Home, at time.Duration) voxel.Pose {
		u := float64(at) / float64(running)
		if u <= .2 || u >= .8 {
			return voxel.Pose{}
		}
		amount := .6 * math.Pow(math.Sin(math.Pi*(u-.2)/.6), 2)
		return voxel.Pose{Offset: home.Middle.Scale(amount)}
	}
	set := voxel.Set{Grid: grid, Motion: explode}
	spin, err := thing.NewAxisSpin(thing.Still(maths.Local()), maths.Vec{}, maths.Up, 60/seconds, 0)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: set, Motion: spin, Material: &thing.Material{Texture: set.Paint()}})
	world.Lamp(film.Sun{Toward: maths.V(-.5, 1, .8), Strength: maths.RGB(2.6, 2.45, 2.2)})
	world.Lamp(film.Flood{Strength: maths.Grey(.35)})
	eye := lookingAt(maths.V(0, .7*long, 2.6*long), maths.Vec{})
	for i := range frames {
		at := time.Duration(float64(running) * float64(i) / float64(frames))
		req := PaintRequest{World: world, Eye: eye, Lens: film.Pinhole{Wide: 38 * maths.Degree}, At: at,
			Size: image.Pt(960, 540), RaysPerSide: 2}
		got, err := RenderPaint(t.Context(), req, Paint{})
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(filepath.Join(out, fmt.Sprintf("orca-%03d.png", i)))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, colour.Develop(got, 1))
		if closed := file.Close(); err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
}
