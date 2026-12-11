package set

import (
	yaml "gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/plants/cover"
)

// A terrain may grow plants over its ground, as it strews stones: kinds of
// plant in the cells of an outline, each as often as it takes to the
// ground's slope, how wet it lies, how near a cliff's edge and its
// patches, on one surface of the cover; and stands of plants of the set's
// recipes along hedges and in clumps. Everything about them is the set's.

// the bounds of a plant cover's keys
const (
	// sparsestPlants and densestPlants bound how many cells a square metre
	// holds. Picked: a plant to a hundred square metres, and a hundred to
	// one.
	sparsestPlants = 0.01
	densestPlants  = 100
	// shortestPlant and tallestPlant bound a kind's height, metres: a
	// moss's cushion, and past a hedge left to grow. Picked.
	shortestPlant = 0.01
	tallestPlant  = 10
	// farthestPlants bounds a cover's near, metres. Picked, as the strew's
	// longest reach.
	farthestPlants = 5000
	// leastAround and mostAround bound how far about a place the ground is
	// read for how low it lies, and leastLow and mostLow how deep under it
	// a place lies wholly wet, metres. Picked.
	leastAround, mostAround = 0.1, 100
	leastLow, mostLow       = 0.01, 50
	// leastWetReach and mostWetReach bound how far a wet line wets the
	// ground, metres. Picked: a ditch's lip, and a river's flood plain.
	leastWetReach, mostWetReach = 0.1, 1000
	// leastDownhill and mostDownhill bound how far down the fall line a
	// cliff's edge is looked for, metres. Picked.
	leastDownhill, mostDownhill = 1, 500
	// leastSpan and mostSpan bound a kind's patches across, metres. Picked.
	leastSpan, mostSpan = 0.5, 5000
	// mostBlades bounds a clump's blades. Picked: the grasses' most.
	mostBlades = 2000
	// widestShoot bounds a clump's blade's width at its foot, metres, as
	// made a metre tall. Picked: a broad sedge's leaf.
	widestShoot = 0.1
	// leastFoot and mostFoot bound a clump's foot, as a share of its
	// height. Picked: a rush's tight foot, and a mat twice as wide as tall.
	leastFoot, mostFoot = 0.01, 2
	// leastSpacing and mostSpacing bound how far apart a hedge's plants
	// stand, and leastAcross and mostAcross how far from its middle a
	// clump's do, metres. Picked.
	leastSpacing, mostSpacing = 0.1, 50
	leastAcross, mostAcross   = 0.1, 100
	// mostInClump bounds how many plants a clump holds. Picked.
	mostInClump = 10000
	// leastWetLine is the fewest corners a wet line has: one is a place.
	leastWetLine = 1
)

// Plants is the plants a terrain grows, as the set says them. Lengths are
// metres, shares nought to one, places [east, north] in the terrain's
// metres, as things' are.
type Plants struct {
	// On is the surface of the cover they grow on.
	On string
	// Within is where the kinds grow, and Density how many cells a square
	// metre of it holds, a plant to a cell at most.
	Within  [][2]float64
	Density float64
	// Near is how far from the camera a kind's plants are drawn whole;
	// past it they are drawn thinned.
	Near float64
	// Around and Depth say how low ground lies wet, and WetLines where
	// ground is wet along lines.
	Around, Depth float64
	WetLines      []PlantsWetLine
	// Downhill and Steep say how a cliff's edge is found.
	Downhill, Steep float64
	// Kinds are the plants that grow in the cells, Clear the outlines none
	// stands in, and Stands the plants the set places.
	Kinds  []PlantKind
	Clear  [][][2]float64
	Stands []PlantStand
	// Seed is the number every plant and every place is drawn from.
	Seed uint64
}

// PlantsWetLine is ground wet along a line, or about one place, out to a
// reach.
type PlantsWetLine struct {
	Line  [][2]float64
	Reach float64
}

// PlantKind is one kind of a terrain's plants: where it grows, as the
// cover's Kind says, and the clump of blades it is.
type PlantKind struct {
	// Kind is where it grows and how tall.
	cover.Kind
	// Blades, Width, Foot, Lean and Bend are its clump's, as the grasses'
	// Clump says them.
	Blades                  int
	Width, Foot, Lean, Bend float64
	// Colours are its living blades' reflectances, DryShare the share of
	// its blades that are straw and Straw their reflectance, linear.
	Colours  [][3]float64
	DryShare float64
	Straw    [3]float64
	// Source is where it came from.
	Source string
}

// PlantStand is plants of a recipe the set places: a hedge along a line,
// or a clump about a place.
type PlantStand struct {
	// Recipe is the set's recipe its plants are.
	Recipe string
	// Stand is where they stand.
	cover.Stand
}

// Plants is the plants the terrain grows, and whether it says any.
func (ground Terrain) Plants() (Plants, bool) {
	if ground.plants == nil {
		return Plants{}, false
	}
	return *ground.plants, true
}

// Laying is the plants as the cover lays them: places x east of a west and
// z south of a north, in the scene's metres.
func (made Plants) Laying(west, north float64) cover.Cover {
	kinds := make([]cover.Kind, 0, len(made.Kinds))
	for _, kind := range made.Kinds {
		kinds = append(kinds, kind.Kind)
	}
	lines := make([]cover.WetLine, 0, len(made.WetLines))
	for _, line := range made.WetLines {
		lines = append(lines, cover.WetLine{Reach: line.Reach,
			Line: scenePlaces(line.Line, west, north)})
	}
	clearings := make([][][2]float64, 0, len(made.Clear))
	for _, outline := range made.Clear {
		clearings = append(clearings, scenePlaces(outline, west, north))
	}
	return cover.Cover{Outline: scenePlaces(made.Within, west, north),
		Density: made.Density, Kinds: kinds, Near: made.Near,
		Wet: cover.Wet{Around: made.Around, Depth: made.Depth,
			Lines: lines},
		Edge:  cover.Edge{Downhill: made.Downhill, Steep: made.Steep},
		Clear: clearings, Stands: made.standsLaid(west, north),
		Seed: made.Seed}
}

// standsLaid is the plants' stands in the scene's metres.
func (made Plants) standsLaid(west, north float64) []cover.Stand {
	stands := make([]cover.Stand, 0, len(made.Stands))
	for _, stand := range made.Stands {
		laid := stand.Stand
		if len(laid.Line) > 0 {
			laid.Line = scenePlaces(laid.Line, west, north)
		} else {
			laid.At = scenePlaces([][2]float64{laid.At}, west, north)[0]
		}
		stands = append(stands, laid)
	}
	return stands
}

// plantsOf is a step that reads a terrain's plants: the surface they grow
// on, their outline, density, near, wet, edge and kinds are said; their
// clearings, hedges, clumps and seed where they are; and they lay no more
// than the most.
func (reading reader) plantsOf(ground *Terrain) step {
	return func(_, value *yaml.Node) error {
		made := &Plants{}
		ground.plants = made
		err := reading.keys(value, reading.plantsKeys(made), nil)
		if err == nil {
			err = reading.all(value, "a terrain's plants", "on", "within",
				"density", "near", "wet", "edge", "kinds")
		}
		if err != nil {
			return err
		}
		return reading.plantsCap(value, *made)
	}
}

// plantsCap refuses plants that may lay more than the most, with what
// they said and how many they may lay.
func (reading reader) plantsCap(value *yaml.Node, made Plants) error {
	plants := made.Laying(0, 0).Plants()
	if plants <= cover.MostPlants {
		return nil
	}
	return reading.refuse(value, "plants of %g cells a square metre lay "+
		"up to %.0f plants, past the most, %d: say a lower density, a "+
		"smaller outline or fewer in the stands", made.Density, plants,
		cover.MostPlants)
}

// plantsKeys is the steps that read a terrain's plants' keys into them.
func (reading reader) plantsKeys(made *Plants) map[string]step {
	return map[string]step{
		"on":     reading.text(&made.On),
		"within": reading.corners(&made.Within),
		"density": reading.number(&made.Density, sparsestPlants,
			densestPlants),
		"near": reading.quantity(&made.Near, "m", flattest,
			farthestPlants),
		"wet":    reading.plantsWet(made),
		"edge":   reading.plantsEdge(made),
		"kinds":  reading.plantKinds(&made.Kinds),
		"clear":  reading.clearings(&made.Clear),
		"hedges": reading.plantStands(&made.Stands, true),
		"clumps": reading.plantStands(&made.Stands, false),
		"seed":   reading.swardSeed(&made.Seed),
	}
}

// plantsWet is a step that reads how wet plants' ground lies: how far
// about a place and how deep under it low ground is wholly wet, both said,
// and wet lines where there are any.
func (reading reader) plantsWet(made *Plants) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"around": reading.quantity(&made.Around, "m", leastAround,
				mostAround),
			"depth": reading.quantity(&made.Depth, "m", leastLow, mostLow),
			"lines": reading.wetLines(&made.WetLines),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a terrain's plants' wet", "around",
			"depth")
	}
}

// wetLines is a step that reads wet lines, each by its name a line of one
// corner or more and a reach, both said.
func (reading reader) wetLines(into *[]PlantsWetLine) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(_, block *yaml.Node) error {
			made := PlantsWetLine{}
			err := reading.keys(block, map[string]step{
				"line": reading.placeList(&made.Line, leastWetLine,
					"a wet line"),
				"reach": reading.quantity(&made.Reach, "m", leastWetReach,
					mostWetReach),
			}, nil)
			if err == nil {
				err = reading.all(block, "a wet line", "line", "reach")
			}
			*into = append(*into, made)
			return err
		})
	}
}

// plantsEdge is a step that reads how plants find a cliff's edge: how far
// down the fall line and how steep, both said.
func (reading reader) plantsEdge(made *Plants) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"downhill": reading.quantity(&made.Downhill, "m", leastDownhill,
				mostDownhill),
			"steep": reading.number(&made.Steep, flattest, steepest),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a terrain's plants' edge", "downhill",
			"steep")
	}
}

// plantKinds is a step that reads plants' kinds, each by its name.
func (reading reader) plantKinds(into *[]PlantKind) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(name, block *yaml.Node) error {
			made := PlantKind{}
			made.Name = name.Value
			err := reading.keys(block, reading.plantKindKeys(&made), nil)
			if err == nil {
				err = reading.all(block, "a kind of plant", "share",
					"height", "steep", "wet", "edge", "tuft", "source")
			}
			*into = append(*into, made)
			return err
		})
	}
}

// plantKindKeys is the steps that read a kind of plant's keys into it.
func (reading reader) plantKindKeys(made *PlantKind) map[string]step {
	return map[string]step{
		"share":   reading.number(&made.Share, noShare, wholeShare),
		"height":  reading.plantHeight(made),
		"steep":   reading.plantSteep(made),
		"wet":     reading.plantWet(made),
		"edge":    reading.number(&made.AtEdge, noShare, wholeShare),
		"patches": reading.plantPatches(made),
		"tuft":    reading.plantTuft(made),
		"source":  reading.text(&made.Source),
	}
}

// plantHeight is a step that reads how tall a kind stands: its least and
// most, both said, the least no taller than the most.
func (reading reader) plantHeight(made *PlantKind) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"least": reading.quantity(&made.Least, "m", shortestPlant,
				tallestPlant),
			"most": reading.quantity(&made.Most, "m", shortestPlant,
				tallestPlant),
		}, nil)
		if err == nil {
			err = reading.all(value, "a kind's height", "least", "most")
		}
		if err == nil && made.Most < made.Least {
			err = reading.refuse(value, "a kind's most height, %g m, is "+
				"under its least, %g m", made.Most, made.Least)
		}
		return err
	}
}

// plantSteep is a step that reads the slopes a kind grows on: whole up to
// its until and none from its none, both said, the until under the none.
func (reading reader) plantSteep(made *PlantKind) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"until": reading.number(&made.SteepUntil, flattest, steepest),
			"none":  reading.number(&made.SteepNone, flattest, steepest),
		}, nil)
		if err == nil {
			err = reading.all(value, "a kind's steep", "until", "none")
		}
		if err == nil && made.SteepNone <= made.SteepUntil {
			err = reading.refuse(value, "a kind's steep none, %g, is not "+
				"past its until, %g", made.SteepNone, made.SteepUntil)
		}
		return err
	}
}

// plantWet is a step that reads the shares of its cells a kind keeps on
// dry ground and on wet, both said.
func (reading reader) plantWet(made *PlantKind) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"dry": reading.number(&made.Dry, noShare, wholeShare),
			"wet": reading.number(&made.Wet, noShare, wholeShare),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a kind's wet", "dry", "wet")
	}
}

// plantPatches is a step that reads a kind's patches: how far across and
// the share of the outline they cover, both said.
func (reading reader) plantPatches(made *PlantKind) step {
	return func(_, value *yaml.Node) error {
		patches := &cover.Patches{}
		made.Patches = patches
		err := reading.keys(value, map[string]step{
			"span": reading.quantity(&patches.Span, "m", leastSpan,
				mostSpan),
			"share": reading.number(&patches.Share, noShare, wholeShare),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a kind's patches", "span", "share")
	}
}

// plantTuft is a step that reads the clump a kind is: its blades, width,
// foot, lean, bend and colours said, its straw where it has any.
func (reading reader) plantTuft(made *PlantKind) step {
	var blades float64
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"blades": reading.whole(&blades, 1, mostBlades),
			"width": reading.quantity(&made.Width, "m", narrowestBlade,
				widestShoot),
			"foot":    reading.number(&made.Foot, leastFoot, mostFoot),
			"lean":    reading.number(&made.Lean, noShare, wholeShare),
			"bend":    reading.number(&made.Bend, noShare, wholeShare),
			"colours": reading.swardColours(&made.Colours),
			"dry":     reading.plantStraw(made),
		}, nil)
		made.Blades = int(blades)
		if err != nil {
			return err
		}
		return reading.all(value, "a kind's tuft", "blades", "width",
			"foot", "lean", "bend", "colours")
	}
}

// plantStraw is a step that reads a clump's straw: the share of its blades
// that are straw and their reflectance, both said.
func (reading reader) plantStraw(made *PlantKind) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"share": reading.number(&made.DryShare, noShare,
				wholeShare),
			"reflectance": reading.three(&made.Straw, noLight, allLight),
		}, nil)
		if err != nil {
			return err
		}
		return reading.all(value, "a tuft's dry", "share", "reflectance")
	}
}

// plantStands is a step that reads hedges or clumps, each by its name: a
// hedge's recipe, line and spacing, or a clump's recipe, middle, reach and
// count, all said.
func (reading reader) plantStands(into *[]PlantStand, hedge bool) step {
	return func(_, value *yaml.Node) error {
		return reading.each(value, func(name, block *yaml.Node) error {
			made := PlantStand{}
			made.Name = name.Value
			keys, said := reading.clumpKeys(&made)
			if hedge {
				keys, said = reading.hedgeKeys(&made)
			}
			err := reading.keys(block, keys, nil)
			if err == nil {
				err = reading.all(block, "a stand of plants", said...)
			}
			*into = append(*into, made)
			return err
		})
	}
}

// hedgeKeys is the steps that read a hedge's keys, and the keys it says.
func (reading reader) hedgeKeys(made *PlantStand) (map[string]step,
	[]string) {
	return map[string]step{
		"recipe": reading.text(&made.Recipe),
		"line":   reading.placeList(&made.Line, leastLine, "a hedge's line"),
		"spacing": reading.quantity(&made.Spacing, "m", leastSpacing,
			mostSpacing),
	}, []string{"recipe", "line", "spacing"}
}

// clumpKeys is the steps that read a clump's keys, and the keys it says.
func (reading reader) clumpKeys(made *PlantStand) (map[string]step,
	[]string) {
	var count float64
	steps := map[string]step{
		"recipe": reading.text(&made.Recipe),
		"at":     reading.place(&made.At, "a clump's middle"),
		"across": reading.quantity(&made.Across, "m", leastAcross,
			mostAcross),
		"count": func(name, value *yaml.Node) error {
			err := reading.whole(&count, 1, mostInClump)(name, value)
			made.Count = int(count)
			return err
		},
	}
	return steps, []string{"recipe", "at", "across", "count"}
}
