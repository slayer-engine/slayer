package trace_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/slayer/trace"
)

// Slayer draws a grid as it draws any shape: a one pixel picture looking
// at a tower of three voxels meets its front face where it should, and
// brings back the tower's paint. Slayer has no single-ray trace, so this is a
// frame of one pixel, from a camera that looks straight at the tower.
func TestSlayerDrawsAGrid(t *testing.T) {
	g := voxelGrid(1, 3, 1, 1)
	for y := 0; y < 3; y++ {
		g.Set(0, y, 0, 1)
	}
	g.Palette[1] = maths.RGB(0.2, 0.6, 0.3)
	w := thing.NewWorld()
	w.Add(thing.Thing{Shape: g,
		Material: &thing.Material{Texture: g.Paint()}})
	w.Lamp(thing.Sun(maths.V(0, 0, 1), maths.Grey(1)))
	eye := maths.NewSubspace(maths.V(0, 0, 5),
		maths.LookAt(maths.V(0, 0, 5), maths.V(0, 0, 0)), 1)
	lens, err := film.PinholeOf(0.1)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := trace.Render(w, eye, lens, time.Duration(0), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := picture.At(0, 0)
	if math.Abs(float64(p.Depth)-4.5) > 1e-3 {
		t.Errorf("met the tower %v away, wanted 4.5", p.Depth)
	}
	if p.G <= p.R || p.G <= p.B {
		t.Errorf("the tower came back %v", p)
	}
}

// voxelGrid is a grid of x by y by z voxels, each size on a side, for a
// test that has no use for the refusals.
func voxelGrid(x, y, z int, size float64) *voxel.Grid {
	g, err := voxel.New(maths.V(float64(x), float64(y), float64(z)), size)
	if err != nil {
		panic(err)
	}
	return g
}
