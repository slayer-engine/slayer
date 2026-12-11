package trace

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestSecondaryRayScaleUsesReflectingSurfacesRegardlessOfDistance(t *testing.T) {
	for _, test := range []struct {
		name     string
		material *thing.Material
		reflects bool
	}{
		{"black", &thing.Material{}, false},
		{"pure glow", &thing.Material{Glow: maths.Grey(1)}, false},
		{"emission texture", &thing.Material{Shine: flat(maths.Grey(1))}, false},
		{"default material", nil, true},
		{"diffuse", &thing.Material{Colour: maths.Grey(0.1)}, true},
		{"reflectance texture", &thing.Material{Texture: flat(maths.Grey(0.1))}, true},
		{"gloss", &thing.Material{Gloss: 0.5}, true},
		{"spectral", &thing.Material{Radiant: thing.Spectrum{}}, true},
	} {
		for _, far := range []bool{false, true} {
			world := thing.NewWorld()
			world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Material: &thing.Material{Colour: maths.Grey(1)}})
			local := Spread(world, 0)
			space := maths.Local()
			if far {
				space.Origin = maths.V(0, 0, -3.8e8)
			}
			world.Add(thing.Thing{Shape: shape.Sphere{Radius: 100}, Material: test.material, Motion: thing.Still(space)})
			got := Spread(world, 0)
			if test.reflects && got <= local || !test.reflects && got != local {
				t.Fatalf("%s far=%v: local %g, scale %g", test.name, far, local, got)
			}
			if scene := stage(world, 0); scene.spread != got {
				t.Fatal("CPU stage changed the shared policy")
			}
		}
	}
}
