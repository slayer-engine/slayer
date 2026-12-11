//go:build draw

package trace_test

import (
	"os"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/forest"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/interfaces/file"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/trace"
)

// the smoke test of the manufactory, moved up from its tests to the tracer
// it draws with: everything the manufactory makes so far, stood on a
// ground and drawn on the cpu. It proves a picture comes out and that the
// things are in it. Set HILLSIDE_OUT to a path for a larger picture.
//
// the scene, its ground and its light are this test's own, set by eye.
var hillsideSoil = &thing.Material{Name: "soil",
	Colour: maths.RGB(0.2, 0.17, 0.1)}

const (
	// the ground is so many cells of so many metres, and things stand
	// on a grid of places this far apart
	hillsideCells, hillsideSize   = 8, 160.0
	hillsidePlaces, hillsideApart = 6, 2.4
)

// hillsideBooks are the plant books the hillside's plants are read from.
var hillsideBooks = []string{"conifer", "fern"}

// placeable is what the manufactory makes, as a scene stands it.
type placeable interface {
	Things(at maths.Subspace) ([]thing.Thing, error)
}

// hillsideBare is the hillside with nothing on it: ground, sky and sun.
func hillsideBare(t *testing.T) *thing.World {
	t.Helper()
	world := thing.NewWorld()
	world.Sky = sky.Gradient{Horizon: maths.RGB(0.7, 0.8, 0.95),
		Zenith: maths.RGB(0.25, 0.45, 0.9),
		Ground: maths.RGB(0.34, 0.29, 0.18)}
	// a sun, and a faint second one from the other side standing in
	// for the light of the sky, which the tracer does not gather
	world.Lamp(thing.Sun(maths.V(-0.5, 0.8, 0.45), maths.Grey(1.5)))
	world.Lamp(thing.Sun(maths.V(0.6, 0.5, -0.3), maths.Grey(0.4)))
	ground, err := forest.Ground(hillsideCells, hillsideSize)
	if err != nil {
		t.Fatal(err)
	}
	corner := maths.V(-hillsideSize/2, 0, -hillsideSize/2)
	world.Add(thing.Thing{Shape: ground, Material: hillsideSoil,
		Motion: thing.Still(maths.Subspace{Origin: corner})})
	return world
}

// hillsideKindAt is which kind stands at a place: mostly stones, a fern
// at every third place and a spruce at every ninth.
func hillsideKindAt(index int) string {
	if index%9 == 0 {
		return "spruce"
	}
	if index%3 == 1 {
		return "fern"
	}
	return []string{"boulder", "cobble", "boulder", "log"}[index%4]
}

// hillsideKind is a kind by name: a plant of the books it is in, as the
// manufactory's own tests take it, or any other kind it names.
func hillsideKind(t *testing.T, name string) manufacture.Kind {
	t.Helper()
	for _, family := range hillsideBooks {
		path, raw, err := manufacture.EmbeddedPlantBook(family)
		if err != nil {
			t.Fatal(err)
		}
		book, err := manufacture.ReadPlantBook(family, path, raw)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(book.Species(), name) {
			row, err := book.New(manufacture.PlantOptions{Species: name})
			if err != nil {
				t.Fatal(err)
			}
			return row
		}
	}
	row, err := manufacture.KindNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// hillsideMade is a kind made from a seed, or the test's end.
func hillsideMade(t *testing.T, name string, number uint64) placeable {
	t.Helper()
	made, err := manufacture.Make(hillsideKind(t, name),
		manufacture.Sow(number))
	if err != nil {
		t.Fatalf("%s from seed %d: %v", name, number, err)
	}
	return made
}

// hillsidePut stands a made thing in a world.
func hillsidePut(t *testing.T, world *thing.World, made placeable,
	at maths.Subspace) {
	t.Helper()
	things, err := made.Things(at)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range things {
		world.Add(one)
	}
}

// hillside is the bare hillside with a thing stood at every place, and
// somebody's can at the front.
func hillside(t *testing.T) *thing.World {
	t.Helper()
	world := hillsideBare(t)
	places, err := forest.Placements(11, hillsidePlaces, hillsideApart,
		0.8)
	if err != nil {
		t.Fatal(err)
	}
	middle := hillsideApart * (hillsidePlaces - 1) / 2
	for index, placed := range places {
		made := hillsideMade(t, hillsideKindAt(index), uint64(1000+index))
		at := placed.At().Sub(maths.V(middle, 0, middle))
		hillsidePut(t, world, made, maths.Subspace{Origin: at,
			Orientation: maths.About(maths.YAxis, placed.Turn())})
	}
	hillsidePut(t, world, hillsideMade(t, "can", 2),
		maths.Subspace{Origin: maths.V(3.2, 0, middle+4)})
	return world
}

// hillsideDrawn is a world seen from above head height at its front
// corner.
func hillsideDrawn(t *testing.T, world *thing.World,
	width, height, rays int) *frame.Frame {
	t.Helper()
	from := maths.V(6, 3.4, 15)
	eye := maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(-0.5, 1.8, 0))}
	drawn, err := trace.Sampled(world, eye,
		film.Pinhole{Wide: 55 * maths.Degree}, 0, width, height, rays)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

func TestAHillsideIsDrawnWithItsThingsInIt(t *testing.T) {
	const width, height = 120, 75
	empty := hillsideDrawn(t, hillsideBare(t), width, height, 1)
	full := hillsideDrawn(t, hillside(t), width, height, 1)
	lit, changed := 0, 0
	for index, pixel := range full.Pix {
		light, was := pixel.Light(), empty.Pix[index].Light()
		if light.R+light.G+light.B > 0 {
			lit++
		}
		if light != was {
			changed++
		}
	}
	if lit < len(full.Pix)/2 {
		t.Errorf("%d of %d pixels have any light: the picture is "+
			"dark", lit, len(full.Pix))
	}
	// the things stand across the middle of the picture; if under a
	// tenth of it changed when they were added, they are not in it
	if changed < len(full.Pix)/10 {
		t.Errorf("%d of %d pixels changed when the things were stood "+
			"on the ground", changed, len(full.Pix))
	}
	out := os.Getenv("HILLSIDE_OUT")
	if out == "" {
		return
	}
	large := hillsideDrawn(t, hillside(t), 960, 600, 2)
	picture := colour.Tone{Knee: 0.7, Top: 8}.Develop(large)
	if err := file.PNG(out, picture, 1); err != nil {
		t.Fatal(err)
	}
}
