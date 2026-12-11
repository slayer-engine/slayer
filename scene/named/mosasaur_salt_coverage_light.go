package named

import (
	"fmt"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

type saltDuskSky struct {
	daylight thing.Sky
}

// Light returns the dimmed dusk sky radiance toward the given direction.
func (sky saltDuskSky) Light(toward maths.Vec) maths.Light {
	return sky.daylight.Light(toward).Times(maths.RGB(.30, .41, .54))
}

// dimSaltReefDaylight keeps the single, tagged distant source and its sky
// directions, giving the bioluminescent material an authored dusk contrast.
func dimSaltReefDaylight(world *thing.World) error {
	if len(world.Lamps) != 1 || world.Sky == nil {
		return fmt.Errorf("salt bioluminescence requires the single Earth Sun and sky")
	}
	way, _, strength := world.Lamps[0].Light(maths.Vec{}, maths.Up)
	sun, err := emit.NewDistant(way, strength.Times(maths.RGB(.23, .34, .47)))
	if err != nil {
		return err
	}
	world.Lamps[0] = sun
	world.Sky = saltDuskSky{daylight: world.Sky}
	return nil
}
