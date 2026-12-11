package trace

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// panelessCount is how many balls stand on the paneless floor: picked,
// enough that the tree of boxes over them splits many times.
const panelessCount = 120

// panelessWide and panelessTall are the paneless picture's size in
// pixels: picked, small enough to draw in a moment.
const panelessWide, panelessTall = 64, 36

// panelessDrawn is the paneless picture's pixels hashed, as the tracer
// drew it before a pane let light through, at 274e072f0.
const panelessDrawn = 0x7878eb1d71dc3acb

// paneless is a picture with no pane in it: a grey floor and balls on
// it, one in five of them clear, under a sun and an even sky, seen from
// above and to one side.
func paneless() (*thing.World, maths.Subspace) {
	random := rand.New(rand.NewPCG(12, 2))
	world := thing.NewWorld()
	world.Sky = even(maths.Grey(0.3))
	world.Lamp(thing.Sun(maths.V(0.4, 1, 0.3).Unit(), maths.Grey(3)))
	clay := &thing.Material{Name: "clay", Colour: maths.Grey(0.5)}
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: clay})
	for index := range panelessCount {
		at := maths.V(between(random, -8, 8), between(random, 0.2, 2),
			between(random, -8, 8))
		world.Add(thing.Thing{
			Shape:    shape.Sphere{Radius: between(random, 0.2, 0.8)},
			Material: clay, Motion: resting(at),
			Attrs: thing.Attrs{Clear: index%5 == 0}})
	}
	return world, lookingAt(maths.V(0, 9, 14), maths.Vec{})
}

// drawnPaneless is the paneless picture drawn.
func drawnPaneless() *frame.Frame {
	world, eye := paneless()
	return draw(world, eye, film.Pinhole{Wide: 50 * maths.Degree}, 0,
		panelessWide, panelessTall)
}

// hashed is a picture's pixels, every channel's bits in order, run
// through FNV-1a.
func hashed(picture *frame.Frame) uint64 {
	sum := fnv.New64a()
	for _, pixel := range picture.Pix {
		for _, channel := range []float32{pixel.R, pixel.G, pixel.B,
			pixel.Cover} {
			bits := math.Float32bits(channel)
			sum.Write([]byte{byte(bits), byte(bits >> 8), byte(bits >> 16),
				byte(bits >> 24)})
		}
	}
	return sum.Sum64()
}

// drawnStill is a picture drawn as Render draws it, but each pixel's look
// with no pixel of its own, so every surface takes the sixteen still
// looks at the sky, as every surface did before the looks were turned
// with each pixel (2026-12-02).
// A scene that cannot be drawn panics with why, as must does.
func drawnStill(world *thing.World, eye maths.Subspace, lens film.Sensor,
	width, height int) *frame.Frame {
	seen, err := newView(world, eye, lens, 0, width, height, 1)
	var scene *staged
	if err == nil {
		scene, err = seen.staging()
	}
	if err != nil {
		panic(err)
	}
	wide := seen.wide()
	return paint(width, height, func(x, y int) frame.Pixel {
		return shade(scene, look{ray: seen.look(x, y), pixel: wide,
			grain: seen.grain(wide)})
	})
}

// A picture with no pane in it draws as it did before a pane let light
// through, bit for bit, where its surfaces take the still looks at the
// sky. The turn of those looks (skylight.go) is the one change since
// 274e072f0 to such a picture; bounces, the other, this world leaves at
// none.
func TestAPictureWithNoPaneDrawsAsBefore(t *testing.T) {
	world, eye := paneless()
	still := drawnStill(world, eye, film.Pinhole{Wide: 50 * maths.Degree},
		panelessWide, panelessTall)
	if got := hashed(still); got != panelessDrawn {
		t.Errorf("the paneless picture hashes to %#x, not %#x as before",
			got, uint64(panelessDrawn))
	}
}

// Anti: drawn as Render draws it, its looks turned with each pixel, the
// same picture moves off the old hash, as one whose balls shade the sky
// should: the pin above holds only with the looks still.
func TestATurnedPanelessPictureMovesOffTheStillOne(t *testing.T) {
	if got := hashed(drawnPaneless()); got == panelessDrawn {
		t.Error("the turned paneless picture hashes as the still one")
	}
}

// BenchmarkAPictureWithNoPane draws the paneless picture once a round.
// It is read beside the same benchmark at 274e072f0, with benchstat, and
// not by a test: a test of wall-clock time fails on a busy machine.
func BenchmarkAPictureWithNoPane(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		drawnPaneless()
	}
}
