package set

import (
	yaml "gopkg.in/yaml.v3"

	"github.com/slayer-engine/scrith/elements/earth/strew"
)

// A terrain may strew stones over its ground: stones of many sizes lying
// on the drawn ground about the camera that draws it, more where the
// ground is steep or below a face, none in its clearings, and walls of
// stacked stones along lines. Everything about the stones is the set's.

// the bounds of a strew's keys
const (
	// fewestStones and mostStrewn bound how many stones of at least the
	// smallest lie on a square metre of the steepest ground. Picked.
	fewestStones = 0.0001
	mostStrewn   = 100000
	// smallestStone and largestStone bound a stone's longest axis, metres:
	// a millimetre's grit, and past a house. Picked.
	smallestStone = 0.001
	largestStone  = 10
	// leastPower and mostPower bound how fast stones grow fewer with their
	// length. Picked: wide about the 2.5 broken rock is often found at.
	leastPower = 0.5
	mostPower  = 5
	// leastStoneReach and mostStoneReach bound how far, metres, a stone a
	// metre long is laid from the camera. Picked: a metre, and past where
	// any film's pixel is a metre wide.
	leastStoneReach = 1
	mostStoneReach  = 5000
	// leastUphill and mostUphill bound how far uphill, metres, a face is
	// read for the stones below it. Picked.
	leastUphill = 0.1
	mostUphill  = 100
	// mostSink is the most of its height a stone may sink. Picked: one
	// sunk whole would not be seen.
	mostSink = 0.9
	// leastLine is the fewest corners a wall's line has. Defined.
	leastLine = 2
	// lowestWall and highestWall bound a wall's height, metres. Picked.
	lowestWall  = 0.1
	highestWall = 10
)

// Strew is stones lying on the terrain, as the set says them. Lengths
// are metres, shares nought to one, places [east, north] in the terrain's
// metres, as things' are.
type Strew struct {
	// Density is how many stones of at least Smallest lie on a square
	// metre of the steepest ground.
	Density float64
	// Smallest and Largest bound a stone's longest axis; as many stones
	// are longer than a length as that length to minus Power.
	Smallest, Largest, Power float64
	// Flat is the share of the steepest ground's stones on level ground,
	// eased up to whole from SteepFrom to SteepUntil, rise over run, read
	// where a stone lies and Uphill metres uphill of it.
	Flat, SteepFrom, SteepUntil, Uphill float64
	// Reach is how far from the camera a stone a metre long is laid, and
	// a stone of any length as far as its length times it.
	Reach float64
	// SinkLeast and SinkMost are the shares of its height the smallest
	// and the largest stone sink into the ground.
	SinkLeast, SinkMost float64
	// Colours are the stones' reflectances in linear light, each drawn as
	// often as the others, and Source where they came from.
	Colours [][3]float64
	Source  string
	// Clear are outlines no strewn stone lies in, each corners round it.
	// Walls stand through them.
	Clear [][][2]float64
	// Walls are stones stacked along lines.
	Walls []StrewWall
	// Seed is the number every stone and every place is drawn from.
	Seed uint64
}

// StrewWall is a wall of stones stacked dry along a line: its name, its
// corners in order along it, how high it stands and how long its stones
// are, metres.
type StrewWall struct {
	Name          string
	Line          [][2]float64
	Height, Stone float64
}

// Strew is the stones the terrain lies under, and whether it says any.
func (ground Terrain) Strew() (Strew, bool) {
	if ground.strew == nil {
		return Strew{}, false
	}
	return *ground.strew, true
}

// Laying is the strew as stones are laid: places x east of a west and z
// south of a north, in the scene's metres.
func (made Strew) Laying(west, north float64) strew.Strew {
	walls := make([]strew.Wall, 0, len(made.Walls))
	for _, wall := range made.Walls {
		walls = append(walls, strew.Wall{Name: wall.Name,
			Line: scenePlaces(wall.Line, west, north), Height: wall.Height,
			Stone: wall.Stone})
	}
	outlines := make([][][2]float64, 0, len(made.Clear))
	for _, outline := range made.Clear {
		outlines = append(outlines, scenePlaces(outline, west, north))
	}
	return strew.Strew{Density: made.Density, Smallest: made.Smallest,
		Largest: made.Largest, Power: made.Power, Flat: made.Flat,
		SteepFrom: made.SteepFrom, SteepUntil: made.SteepUntil,
		Uphill: made.Uphill, Reach: made.Reach, SinkLeast: made.SinkLeast,
		SinkMost: made.SinkMost, Colours: len(made.Colours), Clear: outlines,
		Walls: walls, Seed: made.Seed}
}

// scenePlaces is places [east, north] as the scene's [x, z]: x east of a
// west and z south of a north.
func scenePlaces(places [][2]float64, west, north float64) [][2]float64 {
	scene := make([][2]float64, len(places))
	for at, place := range places {
		scene[at] = [2]float64{place[0] - west, north - place[1]}
	}
	return scene
}

// strewOf is a step that reads a terrain's strew: its density, sizes,
// steepness, reach, sinks, colours and source are said; its clearings,
// walls and seed where they are; and it lays no more than the most.
func (reading reader) strewOf(ground *Terrain) step {
	return func(_, value *yaml.Node) error {
		made := &Strew{}
		ground.strew = made
		err := reading.keys(value, reading.strewKeys(made), nil)
		if err == nil {
			err = reading.all(value, "a strew", "density", "sizes", "steep",
				"reach", "sink", "colours", "source")
		}
		if err != nil {
			return err
		}
		return reading.strewCap(value, *made)
	}
}

// strewCap refuses a strew that may lay more stones than the most, with
// what it said and how many it may lay.
func (reading reader) strewCap(value *yaml.Node, made Strew) error {
	stones := made.Laying(0, 0).Stones()
	if stones <= strew.MostStones {
		return nil
	}
	return reading.refuse(value, "a strew of %g stones a square metre "+
		"laid to %g m a metre lays up to %.0f stones, past the most, %d: "+
		"say a lower density, a shorter reach or a larger smallest stone",
		made.Density, made.Reach, stones, strew.MostStones)
}

// strewKeys is the steps that read a strew's keys into it.
func (reading reader) strewKeys(made *Strew) map[string]step {
	return map[string]step{
		"density": reading.number(&made.Density, fewestStones, mostStrewn),
		"sizes":   reading.strewSizes(made),
		"steep":   reading.strewSteep(made),
		"reach": reading.number(&made.Reach, leastStoneReach,
			mostStoneReach),
		"sink":    reading.strewSink(made),
		"colours": reading.swardColours(&made.Colours),
		"source":  reading.text(&made.Source),
		"clear":   reading.clearings(&made.Clear),
		"walls":   reading.strewWalls(&made.Walls),
		"seed":    reading.swardSeed(&made.Seed),
	}
}

// strewSizes is a step that reads a strew's sizes: its smallest and
// largest stone and its power, all said, the smallest under the largest.
func (reading reader) strewSizes(made *Strew) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"smallest": reading.quantity(&made.Smallest, "m", smallestStone,
				largestStone),
			"largest": reading.quantity(&made.Largest, "m", smallestStone,
				largestStone),
			"power": reading.number(&made.Power, leastPower, mostPower),
		}, nil)
		if err == nil {
			err = reading.all(value, "a strew's sizes", "smallest",
				"largest", "power")
		}
		if err == nil && made.Largest <= made.Smallest {
			err = reading.refuse(value, "a strew's largest stone, %g m, is "+
				"no longer than its smallest, %g m", made.Largest,
				made.Smallest)
		}
		return err
	}
}

// strewSteep is a step that reads how a strew's stones gather on steep
// ground: the flat share, the slopes it eases up from and to, the from
// under the until, and how far uphill a face is read, all said.
func (reading reader) strewSteep(made *Strew) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"flat":  reading.number(&made.Flat, noShare, wholeShare),
			"from":  reading.number(&made.SteepFrom, flattest, steepest),
			"until": reading.number(&made.SteepUntil, flattest, steepest),
			"uphill": reading.quantity(&made.Uphill, "m", leastUphill,
				mostUphill),
		}, nil)
		if err == nil {
			err = reading.all(value, "a strew's steep", "flat", "from",
				"until", "uphill")
		}
		if err == nil && made.SteepFrom >= made.SteepUntil {
			err = reading.refuse(value, "a strew's steep from, %g, is not "+
				"under its until, %g", made.SteepFrom, made.SteepUntil)
		}
		return err
	}
}

// strewSink is a step that reads how far a strew's stones sink: the share
// of its height the smallest and the largest sink, both said.
func (reading reader) strewSink(made *Strew) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"least": reading.number(&made.SinkLeast, noShare, mostSink),
			"most":  reading.number(&made.SinkMost, noShare, mostSink),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a strew's sink", "least", "most")
	}
}

// clearings is a step that reads a strew's clearings, each by its name an
// outline of corners round it.
func (reading reader) clearings(into *[][][2]float64) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(name, block *yaml.Node) error {
			var outline [][2]float64
			err := reading.corners(&outline)(name, block)
			*into = append(*into, outline)
			return err
		})
	}
}

// strewWalls is a step that reads a strew's walls, each by its name: its
// line, its height and its stones' length, all said.
func (reading reader) strewWalls(into *[]StrewWall) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(name, block *yaml.Node) error {
			made := StrewWall{Name: name.Value}
			err := reading.keys(block, map[string]step{
				"line": reading.placeList(&made.Line, leastLine,
					"a wall's line"),
				"height": reading.quantity(&made.Height, "m", lowestWall,
					highestWall),
				"stone": reading.quantity(&made.Stone, "m", smallestStone,
					largestStone),
			}, nil)
			if err == nil {
				err = reading.all(block, "a wall", "line", "height", "stone")
			}
			*into = append(*into, made)
			return err
		})
	}
}
