package trace

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestSubsurfaceSpreadsLightAcrossTheFront checks that red light
// reaches a darker vertex while shorter radii leave green and blue local.
func TestSubsurfaceSpreadsLightAcrossTheFront(t *testing.T) {
	specimen, err := mesh.New(
		[]maths.Vec{{}, maths.ZAxis, maths.XAxis},
		[][3]int{{0, 1, 2}},
		[]maths.Vec{maths.XAxis, maths.Up, maths.Up}, true,
	)
	if err != nil {
		t.Fatal(err)
	}
	diffusion, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: [3]float64{.75, .30, .10}, Share: .75,
	})
	if err != nil {
		t.Fatal(err)
	}

	world := thing.NewWorld()
	material := &thing.Material{Colour: maths.Grey(1)}
	world.Add(thing.Thing{Shape: specimen, Material: material})
	world.Lamp(film.Sun{Toward: maths.Up, Strength: maths.Grey(1)})
	placedView := view{world: world}
	plain, err := placedView.staging()
	if err != nil {
		t.Fatal(err)
	}
	material.Subsurface = diffusion
	diffused, err := placedView.staging()
	if err != nil {
		t.Fatal(err)
	}

	from := maths.V(.01, 1, .01)
	above := look{ray: maths.NewRay(from, maths.Up.Neg())}
	before := shade(plain, above).Light()
	after := shade(diffused, above).Light()
	const tolerance = 1e-9
	want := maths.RGB(after.R, before.G, before.B)
	if after.R-before.R < .01 || !near(after, want, tolerance) {
		t.Errorf("shading changed from %v to %v, want more red only", before, after)
	}
	from.Y = -1
	below := look{ray: maths.NewRay(from, maths.Up)}
	if back, control := shade(diffused, below).Light(),
		shade(plain, below).Light(); !near(back, control, tolerance) {
		t.Errorf("reverse side is %v with diffusion, want %v", back, control)
	}
}

// TestSubsurfaceRequiresASmoothMesh checks the staging refusal for a
// shape that has no vertices over which to diffuse light.
func TestSubsurfaceRequiresASmoothMesh(t *testing.T) {
	diffusion, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: [3]float64{.75, .30, .10}, Share: .75,
	})
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{
		Shape:    shape.Plane{},
		Material: &thing.Material{Name: "sample", Subsurface: diffusion},
	})
	placedView := view{world: world}
	_, err = placedView.staging()
	if err == nil || !strings.Contains(err.Error(), `"sample" needs a smooth, opaque dielectric mesh`) {
		t.Fatalf("stage subsurface plane: %v", err)
	}
}
