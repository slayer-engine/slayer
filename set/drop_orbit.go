package set

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/generate"
)

// DropOrbit resolves the generated planet's light source and its orbit in
// native world units. The body builder supplies the appearance's facing.
func (world World) DropOrbit(body Body, shift maths.Vec) (generate.Planet, thing.Orbit, error) {
	for _, pair := range world.Binaries() {
		if pair.Name() == body.Circles() {
			return world.orbitAround(body, pair, shift)
		}
	}
	return generate.Planet{}, thing.Orbit{}, fmt.Errorf("there is no pair of stars named %q", body.Circles())
}

// orbitAround places the orbiting body with respect to the pair’s centre and world scale.
func (world World) orbitAround(body Body, pair Pair, shift maths.Vec) (generate.Planet, thing.Orbit, error) {
	placed, middle, err := pair.Placed(world.Unit())
	if err != nil {
		return generate.Planet{}, thing.Orbit{}, err
	}
	if placed.Drop == nil {
		return generate.Planet{}, thing.Orbit{}, fmt.Errorf("the pair %q has no lava drop to go round", body.Circles())
	}
	planet, ok := body.Generated()
	if !ok {
		return generate.Planet{}, thing.Orbit{}, fmt.Errorf("body %q must be generated to circle a drop", body.Name())
	}
	planet.Sun = generate.Sun{Mass: placed.Drop.Shine.Mass,
		Luminosity: placed.Drop.Shine.Luminosity.InSolarLuminosities()}
	drop := middle.Add(shift).Add(placed.Drop.At.Scale(1 / world.Unit()))
	orbit, err := OrbitAroundDrop(planet, drop, body.Phase(), world.Unit())
	return planet, orbit, err
}

// OrbitAroundDrop turns a planet's resolved lighting or explicit distance
// into the circular locked orbit used for staging and epoch attachments.
func OrbitAroundDrop(planet generate.Planet, centre maths.Vec, phase, unit float64) (thing.Orbit, error) {
	distance, err := planet.Distance()
	if err != nil {
		return thing.Orbit{}, err
	}
	metres := distance.InMetres()
	heavy := planet.Sun.Mass.InKilograms() + planet.Mass.InKilograms()
	return thing.Orbit{
		Centre: centre, Radius: metres / unit, Period: thing.Period(heavy, metres),
		Phase: phase * maths.Degree, Locked: true,
	}, nil
}
