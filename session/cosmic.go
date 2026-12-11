package session

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bdo/lantern"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

// The stage's own kinds of thing, for a scene in space: a star and a
// lantern. They are not made from the manufactory's seeds and complexity.
// A set says every number of one, and a general constructor, in package
// lantern, builds it from them. What a star or a lantern is lit by is its
// own light, a black body at the surface it says, so a scene made of them
// needs no sun: it says light: none.
//
// Each stands at the origin, in the world's unit: the set's world half
// says how many metres one is, and a length written in metres or
// kilometres is divided by it once, so a set written in its own unit comes
// to the same numbers as the same lengths written in metres.

// cosmicKinds are the kinds the stage builds from a thing's own keys, by
// kind, each as the thing that places it into the world.
var cosmicKinds = map[string]func(*staging, set.Set, set.Thing) error{
	"star":    (*staging).setStar,
	"lantern": (*staging).setLantern,
}

// metresInKilometre is the metres in a kilometre. Defined.
const metresInKilometre = 1000

// worldLength is a length a set says, in the world's unit, which is
// metresPerUnit metres: its metres, or its kilometres, divided once. A
// length in the radii of a star is not drawn by this stage. A world that
// says no unit has one metre to the unit.
func worldLength(value float64, unit string, metresPerUnit float64) (float64,
	error) {
	if !(metresPerUnit > nothing) {
		metresPerUnit = 1
	}
	switch unit {
	case "m":
		return value / metresPerUnit, nil
	case "km":
		return value * metresInKilometre / metresPerUnit, nil
	}
	return 0, fmt.Errorf("a length in %s is not drawn here: say metres or "+
		"kilometres", unit)
}

// statedStar is the star a thing says: where it stands, how big it is and
// what its surface is, or why it says too little to be drawn.
func statedStar(read set.Set, each set.Thing) (lantern.Star, error) {
	if each.PlacedAt() != "origin" {
		return lantern.Star{}, fmt.Errorf("%s stands at the origin: say "+
			"place: {at: origin}", each.Kind())
	}
	value, unit, said := each.Radius()
	if !said {
		return lantern.Star{}, fmt.Errorf("a %s says no radius", each.Kind())
	}
	radius, err := worldLength(value, unit, worldMetresPerUnit(read))
	if err != nil {
		return lantern.Star{}, err
	}
	surface, said := each.Surface()
	if !said {
		return lantern.Star{}, fmt.Errorf("a %s says no surface, and a "+
			"named star is read and not yet drawn", each.Kind())
	}
	return lantern.Star{At: maths.Vec{}, Radius: radius,
		Kelvin: surface.Kelvin, Green: surface.Green}, nil
}

// setStar places a star by itself: its ball and its light.
func (stage *staging) setStar(read set.Set, each set.Thing) error {
	star, err := statedStar(read, each)
	if err != nil {
		return err
	}
	star.Place(stage.world)
	stage.made.lamps++
	return nil
}

// setLantern places a lantern: its star, its light and its rings of
// panels, turning unless the thing says they do not.
func (stage *staging) setLantern(read set.Set, each set.Thing) error {
	star, err := statedStar(read, each)
	if err != nil {
		return err
	}
	swarm, said := each.Swarm()
	if !said {
		return fmt.Errorf("a lantern says no swarm")
	}
	if turns, said := each.Turning(); said && !turns {
		swarm.Turn = 0
	}
	glass := swarm.Glass
	_, err = lantern.Lantern{At: star.At, Radius: star.Radius,
		Orbits: swarm.Orbits, Panels: swarm.Panels, Kelvin: star.Kelvin,
		Green: star.Green, Wide: swarm.BandWidth, Wear: swarm.Wear,
		Turn: swarm.Turn, Skin: lantern.BlackGlass(glass),
		Lining: lantern.Matte(glass),
		Shells: lantern.Shells{Spread: swarm.Spread,
			Fastest: swarm.Fastest, Narrowest: swarm.Narrowest},
	}.Place(stage.world)
	stage.made.lamps++
	return err
}
