package trace

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestOceanWaveFocusRedistributesTheDirectBeam(t *testing.T) {
	world, _, boundary, seen, _ := oceanSunFixture(t, .20)
	ocean := world.OceanSurface
	ocean.SunWaveNormal, ocean.SunWaveFocus = true, true
	point := maths.V(.11, -6.35, -.28)
	flat := stage(world, 0)
	if gain := flat.oceanSun.waveFocus.gain(point); math.Abs(gain-1) > 1e-6 {
		t.Fatalf("a flat sheet changed the light by a factor of %g", gain)
	}

	const samples, span = 65, 20
	heights := make([]float64, samples*samples)
	for row := range samples {
		for col := range samples {
			x := span*float64(col)/(samples-1) - span*.5
			heights[row*samples+col] = -.035 * x * x
		}
	}
	field, err := shape.NewHeightField(heights, samples, span)
	if err != nil {
		t.Fatal(err)
	}
	boundary.Shape, err = field.WithApproximateSmoothNormals()
	if err != nil {
		t.Fatal(err)
	}
	ocean.SunWaveFocus = false
	control := stage(world, 0)
	_, base, ok := control.oceanSunLightFrom(point, seen)
	if !ok || base.R <= 0 {
		t.Fatalf("local refraction control lost the Sun: %v", base)
	}
	ocean.SunWaveFocus = true
	focused := stage(world, 0)
	_, light, ok := focused.oceanSunLightFrom(point, seen)
	if !ok || light.R/base.R <= 1.055 {
		t.Fatalf("curved water did not concentrate the beam: %v vs %v", light, base)
	}
}

func TestOceanWaveFocusLeavesDryWorldValid(t *testing.T) {
	if err := validateOceanDirectSunWorld(thing.NewWorld()); err != nil {
		t.Fatalf("a dry world selected the ocean route: %v", err)
	}
}
