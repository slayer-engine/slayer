//go:build draw && darwin

package gpu

import (
	"math"
	"testing"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// inFront is a small ball in front of the backdrop.
func inFront() thing.Thing {
	return thing.Thing{Shape: shape.Sphere{Radius: 2},
		Material: &thing.Material{Colour: maths.RGB(0.2, 0.3, 0.9)},
		Motion: thing.Still(maths.Subspace{
			Origin: maths.V(4.5, 3, -4)})}
}

// sceneWithoutTrees is the backdrop, the ball and the lamp alone: no
// mesh, so nothing for the kernel to bake.
func sceneWithoutTrees() *thing.World {
	world := thing.NewWorld()
	world.Lamp(emit.Lit{At: maths.V(6, 14, -12), Strength: maths.Grey(2e3)})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 30},
		Material: &thing.Material{Colour: maths.RGB(0.4, 0.3, 0.2)}})
	world.Add(inFront())
	return world
}

// differ is whether two pixels are not the same: by more than a small
// share of the light, or in how much of the pixel is covered
func differ(left, right frame.Pixel) bool {
	gap := math.Abs(float64(left.R-right.R)) +
		math.Abs(float64(left.G-right.G)) +
		math.Abs(float64(left.B-right.B))
	share := math.Abs(float64(left.R+left.G+left.B)) + 1e-3
	return gap > 0.03*share ||
		math.Abs(float64(left.Cover-right.Cover)) > 0.2
}

// apartBy is how many pixels of two pictures are not the same
func apartBy(one, other *frame.Frame) int {
	apart := 0
	for row := range one.H {
		for column := range one.W {
			if differ(one.At(column, row), other.At(column, row)) {
				apart++
			}
		}
	}
	return apart
}

// the picture that is its own is not apart from itself, and one pixel
// changed is apart by one: the count the comparisons above rest on.
func TestApartByCountsThePixelsThatDiffer(t *testing.T) {
	one := frame.New(2, 2)
	other := frame.New(2, 2)
	if got := apartBy(one, other); got != 0 {
		t.Fatalf("two empty pictures are apart by %d", got)
	}
	other.Set(1, 1, frame.Pixel{R: 1, G: 1, B: 1, Cover: 1})
	if got := apartBy(one, other); got != 1 {
		t.Fatalf("one pixel changed and the pictures are apart by %d", got)
	}
}
