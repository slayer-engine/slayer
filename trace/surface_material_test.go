package trace

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestCoverShadingUsesThePosedSlope checks that a wall keeps its base
// colour while a flat surface uses the slope-dependent layer.
func TestCoverShadingUsesThePosedSlope(t *testing.T) {
	allHeights := texture.NewRange(math.Inf(-1), math.Inf(1), 0)
	level := texture.NewRange(math.Inf(-1), .1, .02)
	base, layer := maths.RGB(.6, .1, .2), maths.RGB(.1, .7, .3)
	cover := texture.NewCover(base, 0).Over(layer, allHeights, level)
	for _, example := range []struct {
		name string
		turn maths.Orientation
		want maths.Light
	}{
		{"floor", maths.Identity, layer},
		{"wall", maths.About(maths.ZAxis, math.Pi/2), base},
	} {
		t.Run(example.name, func(t *testing.T) {
			world := thing.NewWorld()
			at := maths.NewSubspace(maths.Vec{}, example.turn, 1)
			world.Add(thing.Thing{
				Shape: shape.Plane{}, Motion: thing.Still(at),
				Material: &thing.Material{Texture: cover},
			})
			normal := example.turn.Out(maths.Up)
			world.Lamp(film.Flood{Up: normal, Strength: maths.Grey(1)})
			ray := maths.NewRay(normal.Scale(2), normal.Neg())
			got := lone(world, ray, 0).Light()
			if !near(got, example.want, 1e-6) {
				t.Fatalf("shaded colour %v, want %v", got, example.want)
			}
		})
	}
}

// TestCoverReliefTiltsTheShadingNormal checks the light from a vertical
// source before and after applying the material's texture gradient.
func TestCoverReliefTiltsTheShadingNormal(t *testing.T) {
	point := maths.V(.32, 0, .19)
	cover := texture.NewCover(maths.Grey(1), 0).WithMottle(
		texture.Mottle{Span: .35, ReliefM: .12}, maths.Vec{},
	)
	slope, _ := cover.FinishAt(point, 0)
	if slope.Len() < .05 {
		t.Fatalf("test point has too little surface relief: %v", slope)
	}

	world := thing.NewWorld()
	material := &thing.Material{Colour: maths.Grey(1)}
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: material})
	world.Lamp(film.Sun{Toward: maths.Up, Strength: maths.Grey(1)})
	ray := maths.NewRay(point.Add(maths.Up), maths.Up.Neg())
	plain := lone(world, ray, 0).Light()
	if plain.R <= 0 {
		t.Fatalf("plain surface received no light: %v", plain)
	}
	material.Finish = cover
	got := lone(world, ray, 0).Light()
	normal := maths.Up.Sub(slope).Unit()
	want := plain.Scale(normal.Dot(maths.Up))
	if near(got, plain, 1e-6) || !near(got, want, 1e-6) {
		t.Fatalf("finished surface = %v, want %v from tilted normal; plain = %v", got, want, plain)
	}
}

// uniformFinish supplies a known gradient in the mesh's rest coordinates.
type uniformFinish struct{ gradient maths.Vec }

// FinishAt keeps the same gradient across positions and footprints.
func (finish uniformFinish) FinishAt(maths.Vec, float64) (maths.Vec, float64) {
	return finish.gradient, 0
}

// TestMeshReliefFollowsThePosedSurface checks that stretching a mesh
// flattens its painted relief and keeps it visible at grazing angles.
func TestMeshReliefFollowsThePosedSurface(t *testing.T) {
	rest := []maths.Vec{{}, maths.ZAxis, maths.XAxis}
	posed := []maths.Vec{{}, maths.ZAxis.Scale(4), maths.XAxis.Scale(2)}
	skin, err := mesh.NewWithRestPoints(posed, rest, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	material := &thing.Material{Colour: maths.Grey(1)}
	world.Add(thing.Thing{Shape: skin, Material: material})
	world.Lamp(film.Sun{Toward: maths.Up, Strength: maths.Grey(1)})

	point := maths.V(.5, 0, 1)
	above := maths.NewRay(point.Add(maths.Up), maths.Up.Neg())
	plain := lone(world, above, 0).Light()
	material.Finish = uniformFinish{}
	if flat := lone(world, above, 0).Light(); flat != plain {
		t.Fatalf("zero relief changed the light from %v to %v", plain, flat)
	}

	material.Finish = uniformFinish{gradient: maths.V(1, 0, 1)}
	posedGradient := maths.V(.5, 0, .25) // The reciprocal stretches.
	tilted := maths.Up.Sub(posedGradient).Unit()
	want := plain.Scale(tilted.Dot(maths.Up))
	if got := lone(world, above, 0).Light(); !near(got, want, 1e-6) {
		t.Errorf("relief on the stretched mesh = %v, want %v", got, want)
	}

	way := posedGradient.Neg().Add(maths.Up.Scale(-.01)).Unit()
	if tilted.Dot(way) <= 0 {
		t.Fatal("the grazing ray must face away from the tilted normal")
	}
	glancing := maths.NewRay(point.Sub(way), way)
	if got := lone(world, glancing, 0).Light(); !near(got, plain, 1e-6) {
		t.Errorf("shading of the grazing ray = %v, want the mesh's normal at %v", got, plain)
	}
}
