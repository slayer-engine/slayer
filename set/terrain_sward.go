package set

import (
	"slices"

	yaml "gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/plants/grasses"
)

// A surface of a cover may grow a sward: grass that stands as blades on
// the ground near the camera that draws it, where the surface lies, and
// thins where the surface does. Everything about the grass is the set's:
// how tall, how wide, how dense, how bent, its colours and its straw.

// the bounds of a sward's keys
const (
	// shortestBlade and tallestBlade bound a blade's height, metres: a
	// lawn mown to stubble, and past the tallest meadow grasses.
	shortestBlade = 0.005 // picked: five millimetres
	tallestBlade  = 2     // picked: two metres
	// narrowestBlade and widestBlade bound a blade's width at its foot,
	// metres: a fine fescue's rolled leaf, and past a cereal's.
	narrowestBlade = 0.0005 // picked: half a millimetre
	widestBlade    = 0.03   // picked: three centimetres
	// mostSpread is the most a blade's height strays from the sward's,
	// as a share of it, so no blade is drawn of no height.
	mostSpread = 0.9 // picked: a tenth of the height at least
	// sparsestSward and densestSward bound how many blades stand on a
	// square metre the surface wholly holds.
	sparsestSward = 1     // picked: one blade
	densestSward  = 40000 // picked: past the densest turf's tillers
	// nearestSward and farthestSward bound how far from the camera blades
	// stand, metres. Past sixty metres a blade is narrower than a pixel
	// at any film this draws, and the cover's own colour carries it.
	nearestSward  = 1  // picked: a metre
	farthestSward = 60 // picked: sixty metres
	// mostSwardColours is how many living colours a sward may say.
	mostSwardColours = 8 // picked: more reads as noise, not as grass
)

// CoverSward is the grass a surface grows near the camera. Heights and
// widths are metres; shares are nought to one.
type CoverSward struct {
	// Height is a blade's middle height, and Spread how far heights
	// stray either side of it, as a share of it.
	Height, Spread float64
	// Width is a blade's middle width at its foot.
	Width float64
	// Density is how many blades stand on a square metre of ground the
	// surface wholly holds.
	Density float64
	// Bend is the most a blade's tip leans out from over its root, as a
	// share of its length.
	Bend float64
	// Colours are the living blades' reflectances in linear light, each
	// drawn as often as the others.
	Colours [][3]float64
	// Dry is the share of blades that are straw, and Straw their
	// reflectance.
	Dry   float64
	Straw [3]float64
	// Tussocks is the share of tufts that are tussocks, and
	// TussockHeight a tussock's middle height.
	Tussocks, TussockHeight float64
	// Near is how far from the camera blades stand.
	Near float64
	// Seed is the number every blade and every place is drawn from.
	Seed uint64
}

// Sward is the grass the surface grows near the camera, and whether it
// says one.
func (layer CoverLayer) Sward() (CoverSward, bool) {
	if layer.sward == nil {
		return CoverSward{}, false
	}
	made := *layer.sward
	made.Colours = slices.Clone(made.Colours)
	return made, true
}

// coverSward is a step that reads a surface's sward: its height, width,
// density, colours and reach are said; its spread, bend, straw, tussocks
// and seed are nought where they are not.
func (reading reader) coverSward(into **CoverSward) step {
	return func(_, value *yaml.Node) error {
		made := &CoverSward{}
		err := reading.keys(value, map[string]step{
			"height": reading.quantity(&made.Height, "m", shortestBlade,
				tallestBlade),
			"spread": reading.number(&made.Spread, noShare, mostSpread),
			"width": reading.quantity(&made.Width, "m", narrowestBlade,
				widestBlade),
			"density": reading.number(&made.Density, sparsestSward,
				densestSward),
			"bend":     reading.number(&made.Bend, noShare, wholeShare),
			"colours":  reading.swardColours(&made.Colours),
			"dry":      reading.swardDry(made),
			"tussocks": reading.swardTussocks(made),
			"near": reading.quantity(&made.Near, "m", nearestSward,
				farthestSward),
			"seed": reading.swardSeed(&made.Seed),
		}, nil)
		if err == nil {
			err = reading.all(value, "a sward", "height", "width",
				"density", "colours", "near")
		}
		if tufts := grasses.Tufts(made.Density, made.Near); err == nil &&
			tufts > grasses.MostTufts {
			err = reading.refuse(value, "a sward of %g blades a square "+
				"metre within %g m stands %.0f tufts, past the most, %d: "+
				"say a shorter near or a lower density", made.Density,
				made.Near, tufts, grasses.MostTufts)
		}
		*into = made
		return err
	}
}

// swardColours is a step that reads a sward's living colours: a list of
// one to mostSwardColours reflectances.
func (reading reader) swardColours(into *[][3]float64) step {
	return func(name, list *yaml.Node) error {
		if list.Kind != yaml.SequenceNode || len(list.Content) == 0 ||
			len(list.Content) > mostSwardColours {
			return reading.refuse(list, "colours is a list of one to %d "+
				"reflectances, each [red, green, blue]", mostSwardColours)
		}
		for _, row := range list.Content {
			var colour [3]float64
			err := reading.three(&colour, noLight, allLight)(name, row)
			if err != nil {
				return err
			}
			*into = append(*into, colour)
		}
		return nil
	}
}

// swardDry is a step that reads a sward's straw: the share of blades that
// are straw and their reflectance, both said.
func (reading reader) swardDry(made *CoverSward) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"share":       reading.number(&made.Dry, noShare, wholeShare),
			"reflectance": reading.three(&made.Straw, noLight, allLight),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a sward's dry", "share", "reflectance")
	}
}

// swardTussocks is a step that reads a sward's tussocks: the share of
// tufts that are tussocks and a tussock's height, both said.
func (reading reader) swardTussocks(made *CoverSward) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"share": reading.number(&made.Tussocks, noShare, wholeShare),
			"height": reading.quantity(&made.TussockHeight, "m",
				shortestBlade, tallestBlade),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a sward's tussocks", "share", "height")
	}
}

// swardSeed is a step that reads a sward's seed, a whole number from
// nought to mostSeed.
func (reading reader) swardSeed(into *uint64) step {
	var number float64
	read := reading.whole(&number, leastDetail, mostSeed)
	return func(name, value *yaml.Node) error {
		if err := read(name, value); err != nil {
			return err
		}
		*into = uint64(number)
		return nil
	}
}
