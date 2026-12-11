package session

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// evenSky is a sky of one light every way.
type evenSky struct{ light maths.Light }

// Light is the sky's one light, whichever way.
func (over evenSky) Light(maths.Vec) maths.Light { return over.light }

// TestALevelCardMetersAnEvenSky finds a level card under an even sky of
// two taking two pi of it, and the meter's exposure a half, at which the
// card reads its own reflectance. The anti-test: a black sky, a sun too
// far down to light any air, is refused, not metered to no end.
func TestALevelCardMetersAnEvenSky(t *testing.T) {
	const radiance, tolerance = 2, 1e-3
	landing := levelCard(evenSky{maths.Grey(radiance)}).Luminance()
	if math.Abs(landing-radiance*math.Pi) > tolerance*landing {
		t.Errorf("a level card takes %v of an even sky of %v", landing,
			float64(radiance))
	}
	exposure, err := cardExposure(evenSky{maths.Grey(radiance)})
	if err != nil || math.Abs(exposure-1/float64(radiance)) > tolerance {
		t.Errorf("the meter gives %v, %v, want a half", exposure, err)
	}
	if _, err := cardExposure(evenSky{}); !errors.Is(err, errTooDark) {
		t.Errorf("a black sky is metered: %v", err)
	}
}

// TestAFlameGlowsAtThePicturesExposure finds a thing whose glow is in the
// kit's light given the picture's exposure, three times as bright at an
// exposure of three, on a copy of its material, its own untouched; and
// the anti-test, a thing whose glow is the picture's own left as it is.
func TestAFlameGlowsAtThePicturesExposure(t *testing.T) {
	const exposure = 3
	flame := &thing.Material{Name: "flame", Glow: maths.Grey(2),
		Exposed: true}
	lamp := &thing.Material{Name: "lamp glass", Glow: maths.Grey(2)}
	things := []thing.Thing{{Material: flame}, {Material: lamp},
		{Material: flame}}
	made := exposedGlows(things, exposure)
	if made[0].Material.Glow != maths.Grey(6) || made[0].Material.Exposed {
		t.Errorf("the flame glows %v at an exposure of three",
			made[0].Material.Glow)
	}
	if made[0].Material != made[2].Material {
		t.Error("two flames of one material are given two copies")
	}
	if flame.Glow != maths.Grey(2) || !flame.Exposed {
		t.Errorf("the flame's own material was changed to %v", flame.Glow)
	}
	if made[1].Material != lamp {
		t.Error("a glow of the picture's own was put at the exposure")
	}
}
