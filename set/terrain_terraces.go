package set

import (
	yaml "gopkg.in/yaml.v3"

	"github.com/slayer-engine/scrith/elements/earth/titan/terrace"
)

// A terrain may lay flights of terraces on its ground, built as terraces
// are: a dry-stone wall along each step's downhill edge, earth cut from the
// uphill part and filled behind the wall until the tread is level, and
// topsoil on the tread. Everything about a flight is the set's.

// the bounds of a flight's keys
const (
	// leastTread and mostTread bound how deep a tread is, metres: half a
	// metre, too narrow to stand on, and a hundred, a field. Picked.
	leastTread = 0.5
	mostTread  = 100
	// mostBatter is the most a wall leans into the hill, run over rise:
	// one in one. Picked: a dry-stone face leans far less.
	mostBatter = 1
	// leastMargin and mostMargin bound how wide a flight's graded margin
	// is, metres: a tenth of a metre, a kerb, and a hundred. Picked.
	leastMargin = 0.1
	mostMargin  = 100
	// leastGrade and mostGrade bound how steeply the margin departs from
	// the natural ground, rise over run: one in twenty, and two in one,
	// steeper than any earth stands. Picked.
	leastGrade = 0.05
	mostGrade  = 2
)

// Terraces is a flight of terraces as the set says it: its name, its
// outline's corners [east, north] in the terrain's metres, its rise or its
// tread, its walls' batter, stone and cope, metres, its margin's grade and
// width (nought where it does not say one: the rise over the grade), and
// the cover its treads take, tilled where a field lies over them and soil
// elsewhere.
type Terraces struct {
	Name                string
	Outline             [][2]float64
	Rise, Tread, Batter float64
	Stone, Cope         float64
	Margin, Grade       float64
	Soil, Tilled        CoverLayer
	// Water is how the flight carries water down it, or nil.
	Water *Waterway
}

// Waterway is a flight's water as the set says it: its head and outfall
// [east, north] in the terrain's metres, its channels' width and depth,
// the water's flow deep in them, metres, the fall of their beds, rise
// over run, how far a spout reaches past its wall, and the lining's cover.
type Waterway struct {
	Head, Outfall      [2]float64
	Width, Depth, Flow float64
	Fall, Spout        float64
	Lining             CoverLayer
}

// the bounds of a flight's water
const (
	// leastChannel and mostChannel bound a channel's width, depth and flow,
	// and a spout's reach, metres: a centimetre, and ten metres, a river's
	// cut. Picked.
	leastChannel = 0.01
	mostChannel  = 10
	// leastFall and mostFall bound how far a channel's bed falls along it,
	// rise over run: one in a hundred thousand, flatter than any surveyed
	// canal, and one in two, a chute. Picked.
	leastFall = 1e-5
	mostFall  = 0.5
)

// Terraces are the flights of terraces the terrain lays, in the order the
// set says them.
func (ground Terrain) Terraces() []Terraces { return ground.terraces }

// Flight is the flight as the terraces lay it: places x east of a west and
// z south of a north, in the scene's metres.
func (made Terraces) Flight(west, north float64) terrace.Flight {
	flight := terrace.Flight{
		Outline: scenePlaces(made.Outline, west, north), Rise: made.Rise, Tread: made.Tread, Batter: made.Batter,
		Stone: made.Stone, Cope: made.Cope, Margin: made.Margin,
		Grade: made.Grade}
	if made.Water != nil {
		ends := scenePlaces([][2]float64{made.Water.Head, made.Water.Outfall},
			west, north)
		flight.Water = &terrace.Water{Head: ends[0], Outfall: ends[1],
			Width: made.Water.Width, Depth: made.Water.Depth,
			Flow: made.Water.Flow, Fall: made.Water.Fall,
			Spout: made.Water.Spout}
	}
	return flight
}

// terracesOf is a step that reads a terrain's flights of terraces, each by
// its name.
func (reading reader) terracesOf(ground *Terrain) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(name, block *yaml.Node) error {
			made := Terraces{Name: name.Value}
			err := reading.keys(block, reading.flightKeys(&made), nil)
			if err == nil {
				err = reading.flightSaid(block, made)
			}
			ground.terraces = append(ground.terraces, made)
			return err
		})
	}
}

// flightKeys is the steps that read a flight's keys into it.
func (reading reader) flightKeys(made *Terraces) map[string]step {
	return map[string]step{
		"outline": reading.placeList(&made.Outline, leastCorners,
			"a flight's outline"),
		"rise": reading.quantity(&made.Rise, "m", lowestWall, highestWall),
		"tread": reading.quantity(&made.Tread, "m", leastTread,
			mostTread),
		"batter": reading.number(&made.Batter, 0, mostBatter),
		"stone": reading.quantity(&made.Stone, "m", smallestStone,
			largestStone),
		"cope": reading.quantity(&made.Cope, "m", smallestStone,
			largestStone),
		"margin": reading.quantity(&made.Margin, "m", leastMargin,
			mostMargin),
		"grade":  reading.number(&made.Grade, leastGrade, mostGrade),
		"soil":   reading.surface(&made.Soil),
		"tilled": reading.surface(&made.Tilled),
		"water":  reading.waterway(&made.Water),
	}
}

// waterway is a step that reads a flight's water: every key said, and
// its flow under its channels' depth.
func (reading reader) waterway(into **Waterway) step {
	return func(_, block *yaml.Node) error {
		made := &Waterway{}
		*into = made
		err := reading.keys(block, map[string]step{
			"head":    reading.place(&made.Head, "a flight's head"),
			"outfall": reading.place(&made.Outfall, "a flight's outfall"),
			"width": reading.quantity(&made.Width, "m", leastChannel,
				mostChannel),
			"depth": reading.quantity(&made.Depth, "m", leastChannel,
				mostChannel),
			"flow": reading.quantity(&made.Flow, "m", leastChannel,
				mostChannel),
			"fall":   reading.number(&made.Fall, leastFall, mostFall),
			"spout":  reading.quantity(&made.Spout, "m", 0, mostChannel),
			"lining": reading.surface(&made.Lining),
		}, nil)
		if err == nil {
			err = reading.all(block, "a flight's water", "head", "outfall",
				"width", "depth", "flow", "fall", "spout", "lining")
		}
		if err == nil && made.Flow >= made.Depth {
			err = reading.refuse(block, "a flight's water runs under the "+
				"top of its channels: say a flow less than the depth")
		}
		return err
	}
}

// place is a step that reads one place, [east, north], refused as what it
// is where it is not.
func (reading reader) place(into *[2]float64, what string) step {
	return func(name, row *yaml.Node) error {
		if row.Kind != yaml.SequenceNode || len(row.Content) != 2 {
			return reading.refuse(row, "%s is a place, [east, north]", what)
		}
		for at, each := range row.Content {
			if err := reading.number(&into[at], -farthest,
				farthest)(name, each); err != nil {
				return err
			}
		}
		return nil
	}
}

// surface is a step that reads a cover's surface laid everywhere it is
// put: a name, a reflectance and its source, and a mottle if said.
func (reading reader) surface(into *CoverLayer) step {
	return func(_, value *yaml.Node) error {
		layer, err := reading.coverLayer(value, true)
		*into = layer
		return err
	}
}

// flightSaid refuses a flight that does not say its outline, batter,
// stone, cope, grade and covers, that says both or neither of a rise and
// a tread, or whose outline is not convex.
func (reading reader) flightSaid(block *yaml.Node, made Terraces) error {
	err := reading.all(block, "a flight of terraces", "outline", "batter",
		"stone", "cope", "grade", "soil", "tilled")
	switch {
	case err != nil:
		return err
	case says(block, "rise") == says(block, "tread"):
		return reading.refuse(block, "a flight of terraces says its rise "+
			"or its tread, one of the two")
	case !terrace.Convex(made.Outline):
		return reading.refuse(block, "a flight's outline is convex: each "+
			"corner turns the same way, once round")
	}
	return nil
}

// terrainTerraces refuses terraces on a terrain with no strew, whose
// stones their walls are stacked of, and on one with a near window, whose
// ground they would not be laid in.
func (reading reader) terrainTerraces(at *yaml.Node, ground *Terrain) error {
	switch {
	case len(ground.terraces) == 0:
		return nil
	case ground.strew == nil:
		return reading.refuse(at, "a terrain's terraces stack their walls "+
			"of its strew's stones and colours: say a strew")
	case ground.near != nil:
		return reading.refuse(at, "terraces are laid in the terrain's own "+
			"window, so a terrain with a near window does not say them")
	}
	return nil
}
