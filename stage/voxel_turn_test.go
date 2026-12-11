package stage

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
	"github.com/slayer-engine/slayer/set"
	"pgregory.net/rapid"
)

// turnFile is a .vox file of an L of three cubes, so a turn of it shows.
func turnFile(t *testing.T) []byte {
	t.Helper()
	file := vox.File{Painted: true, Models: []vox.Model{{Size: [3]int{3, 2, 2},
		Voxels: []vox.Voxel{{X: 0, Y: 0, Z: 0, Paint: 1},
			{X: 1, Y: 0, Z: 0, Paint: 1}, {X: 0, Y: 1, Z: 1, Paint: 1}}}}}
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// turnedGrid is the L read from a set that places it at at and turns it
// by turn degrees.
func turnedGrid(draw *rapid.T, folder string, at [3]float64,
	turn float64) set.Voxels {
	source := fmt.Sprintf(`scene:
  world:
    materials:
      clay: {colour: {srgb_linear: [0.5, 0.5, 0.5]}, source: eye}
    voxels:
      ell:
        file: ell.vox
        at: [%v, %v, %v]
        size: {value: 0.75, unit: m}
        turn: {value: %v, unit: deg}
        material: clay
        source: eye
`, at[0], at[1], at[2], turn)
	read, err := set.Read(filepath.Join(folder, "ell.yaml"), []byte(source))
	if err != nil {
		draw.Fatal(err)
	}
	said, _ := read.World()
	return said.Voxels()[0]
}

// A grid placed and turned by its set is met by a ray where the grid as
// it stands in its own space is met by the same ray brought into that
// space: the same distance along it, and the same place, carried out. The
// offsets keep a drawn ray out of the planes between cubes, as the voxel
// package's own properties do.
func TestATurnedGridIsMetWhereTheUnturnedOneIs(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "ell.vox"), turnFile(t),
		0o600); err != nil {
		t.Fatal(err)
	}
	off := maths.V(math.Sqrt2*1e-3, math.Sqrt(3)*1e-3, math.Sqrt(5)*1e-3)
	rapid.Check(t, func(draw *rapid.T) {
		place := func(name string) float64 {
			return rapid.Float64Range(-50, 50).Draw(draw, name)
		}
		turn := rapid.Float64Range(0, 360).Draw(draw, "turn")
		placed := turnedGrid(draw, folder, [3]float64{place("east"),
			place("north"), place("up")}, turn)
		g, space := placed.Grid(), voxelPlace(placed, unmoved)
		way := func(name string) float64 {
			return rapid.Float64Range(-1, 1).Draw(draw, name)
		}
		local := maths.Ray{At: maths.V(way("x"), way("y"), way("z")).
			Scale(4).Add(off), Dir: maths.V(way("dx"), way("dy"),
			way("dz")).Add(off).Unit()}
		world := maths.Ray{At: space.Out(local.At),
			Dir: space.Orientation.Out(local.Dir)}
		const far = 100
		alone, met := g.Hit(local, 0, far)
		turned, found := g.Hit(space.RayIn(world), 0, far)
		if met != found {
			draw.Fatalf("turned %v: met %v alone and %v placed", turn, met,
				found)
		}
		if !met {
			return
		}
		if math.Abs(alone-turned) > 1e-9 {
			draw.Fatalf("turned %v: met at %v alone and %v placed", turn,
				alone, turned)
		}
		there := space.Out(local.At.Add(local.Dir.Scale(alone)))
		if !there.Near(world.At.Add(world.Dir.Scale(turned)), 1e-9) {
			draw.Fatalf("turned %v: met at %v placed", turn, there)
		}
	})
}
