package set

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	yaml "gopkg.in/yaml.v3"
)

// placeAt is where the thing says it stands: the origin, the anchor or
// the frame; or nothing, when it says none.
func (made Thing) placeAt() string { return made.space.place }

// aroundName is the name of the thing this one goes around, or nothing.
func (made Thing) aroundName() string { return made.space.around }

// spaceThing is what a thing says in schema version 2 that the ground's
// things do not. A key a thing does not say leaves its field empty.
type spaceThing struct {
	place, around string
	star, limb    string
	corona        *corona
	panels        string
	turning       *bool
	radius        *length
	width, walls  *length
	lean          *float64 // degrees
	sense         int
	kelvin        *kelvinRange
	surface       *Surface
	swarm         *Swarm
	thickness     *float64
	neon, argon   *float64
	glow          *float64
	orbit         *orbitOf
	attitude      *attitudeOf
	eye           *instrumentEye
}

// corona is a star's corona: how far it reaches, in the star's radii,
// how many streamers it has, and the seed they are drawn from.
type corona struct {
	reach, streamers, seed float64
}

// kelvinRange is the temperatures a thing's lights have, as black bodies',
// in kelvin: the coolest and the hottest, or, when the set lists them,
// each one, in the order written.
type kelvinRange struct {
	from, to float64
	list     []float64
}

// Surface is a star's surface as a set says it: its temperature in
// kelvin, and how bright its light is at its own radius, in the green.
type Surface struct{ Kelvin, Green float64 }

// Swarm is a lantern's rings of panels as a set says them: how many rings
// and how many panels to a ring; how wide each band is, in radii of the
// star; how worn the panels are, nought to one; the index of their black
// glass, nought for warm metal; how far apart the rings are in radii of
// the star; the outermost ring's width; how long the innermost ring takes
// to turn and how long the outermost does. A time not said is nought.
type Swarm struct {
	Orbits, Panels         int
	BandWidth, Wear, Glass float64
	Spread, Narrowest      float64
	Turn, Fastest          time.Duration
}

// length is a length as a set says it: a number and its unit, which is
// metres, kilometres, or the radii of the star the set is about.
type length struct {
	value float64
	unit  string
}

// spaceKinds are the kinds of thing only schema version 2 has.
var spaceKinds = []string{"point", "star", "lantern", "culture-orbital",
	"nebula"}

// kindKeys are the keys that belong to one kind of thing, by kind: a
// thing of another kind that says one is refused.
var kindKeys = map[string][]string{
	"star":            {"star", "limb", "corona", "radius", "surface"},
	"lantern":         {"panels", "turning", "radius", "surface", "swarm"},
	"culture-orbital": {"radius", "width", "walls", "lean", "sense", "lights"},
	"nebula":          {"thickness", "neon", "argon", "glow"},
}

// kind reads a thing's kind: any kind the manufactory makes, and in a
// file that names schema version 2, the kinds that only it has, which are
// features read and not yet drawn.
func (reading reader) kind(name, value *yaml.Node) error {
	words := manufacture.KindNames()
	if reading.second {
		words = append(slices.Clone(words), spaceKinds...)
	}
	if err := reading.only(words...)(name, value); err != nil {
		return err
	}
	if slices.Contains(spaceKinds, value.Value) {
		reading.note("thing.kind", name, value)
	}
	return nil
}

// owned refuses a thing that says a key of one kind and is another. A key
// that more than one kind takes, such as radius, is the thing's own if its
// kind is one of them.
func (reading reader) owned(block *yaml.Node, made Thing) error {
	for _, key := range block.Content[firstKey:] {
		if slices.Contains(kindKeys[made.kind], key.Value) {
			continue
		}
		for _, kind := range slices.Sorted(maps.Keys(kindKeys)) {
			keys := kindKeys[kind]
			if kind != made.kind && slices.Contains(keys, key.Value) &&
				says(block, key.Value) && isKey(block, key) {
				return reading.refuse(key, "%s is a key of a %s, and thing "+
					"%s is a %s", key.Value, kind, made.name, made.kind)
			}
		}
	}
	return nil
}

// isKey is whether a node of a block is one of its keys, not a value.
func isKey(block *yaml.Node, node *yaml.Node) bool {
	for at := firstKey; at+valueAfter < len(block.Content); at += pairWidth {
		if block.Content[at] == node {
			return true
		}
	}
	return false
}

// spaceThing is the keys of a thing that only schema version 2 has, read
// into the thing.
func (reading reader) spaceThing(made *Thing) map[string]step {
	steps := reading.placing(&made.space)
	maps.Copy(steps, reading.sizing(made))
	maps.Copy(steps, reading.starring(&made.space))
	maps.Copy(steps, reading.lanterning(&made.space))
	maps.Copy(steps, reading.shining(&made.space))
	maps.Copy(steps, reading.orbiting(&made.space))
	maps.Copy(steps, reading.nebulous(&made.space))
	maps.Copy(steps, reading.spacecraft(&made.space))
	return steps
}

// sizing reads the version 2 uniform scale of an explicitly placed thing.
func (reading reader) sizing(made *Thing) map[string]step {
	return map[string]step{
		"scale": reading.onlyTwo(func(key, value *yaml.Node) error {
			var amount float64
			if err := reading.number(&amount, 0.01, 100)(key, value); err != nil {
				return err
			}
			made.scale = &amount
			return nil
		}),
	}
}

// placing is the keys that say where a thing stands in space.
func (reading reader) placing(into *spaceThing) map[string]step {
	return map[string]step{
		"place": reading.versionTwo("thing.place",
			reading.placeStep(&into.place)),
		"around": reading.versionTwo("thing.around",
			reading.text(&into.around)),
	}
}

// starring is the keys of a star.
func (reading reader) starring(into *spaceThing) map[string]step {
	return map[string]step{
		"star": reading.versionTwo("thing.star",
			reading.word(&into.star, "sun")),
		"limb": reading.versionTwo("thing.limb",
			reading.word(&into.limb, "uniform", "darkened")),
		"corona": reading.versionTwo("thing.corona",
			reading.coronaStep(&into.corona)),
	}
}

// coronaStep reads a star's corona: how far it reaches, how many
// streamers and their seed, all three.
func (reading reader) coronaStep(into **corona) step {
	return func(_, value *yaml.Node) error {
		got := &corona{}
		err := reading.keys(value, map[string]step{
			"reach":     reading.number(&got.reach, leastReach, mostReach),
			"streamers": reading.whole(&got.streamers, leastCount, mostStreamers),
			"seed":      reading.whole(&got.seed, leastCount, mostSeed),
		}, nil)
		if err == nil {
			err = reading.all(value, "a corona", "reach", "streamers", "seed")
		}
		if err == nil && !(got.reach > noReach) {
			err = reading.refuse(value, "a corona reaches past the star")
		}
		if err == nil {
			*into = got
		}
		return err
	}
}

// noReach is a corona that reaches no further than its star. It is
// defined as none.
const noReach = 0

// leastReach is the least a corona's reach may be, in the star's radii.
// It is defined as none; the reader then refuses a reach of none.
const leastReach = 0

// mostReach is the most a corona's reach may be, in the star's radii.
// Picked: far beyond any star's corona.
const mostReach = 1e6

// leastCount is the least a count of streamers or a seed may be. It is
// defined as none.
const leastCount = 0

// mostStreamers is the most streamers a corona may have. Picked: more
// than a limb has room to draw.
const mostStreamers = 1e4

// lanterning is the keys of a lantern.
func (reading reader) lanterning(into *spaceThing) map[string]step {
	return map[string]step{
		"panels": reading.versionTwo("thing.panels",
			reading.word(&into.panels, "baseline")),
		"turning": reading.versionTwo("thing.turning",
			reading.maybeYes(&into.turning)),
	}
}

// maybeYes is a step that reads true or false into a pointer, which it
// leaves unset for a key not said.
func (reading reader) maybeYes(into **bool) step {
	return func(name, value *yaml.Node) error {
		var got bool
		if err := reading.yes(&got)(name, value); err != nil {
			return err
		}
		*into = &got
		return nil
	}
}

// maybe is a step that reads a number from least to most into a pointer.
func (reading reader) maybe(into **float64, least, most float64) step {
	return func(name, value *yaml.Node) error {
		var got float64
		if err := reading.number(&got, least, most)(name, value); err != nil {
			return err
		}
		*into = &got
		return nil
	}
}

// shining is the keys of a star and of a lantern's star and swarm: how hot
// and how bright its surface is, and the rings of panels round it.
func (reading reader) shining(into *spaceThing) map[string]step {
	return map[string]step{
		"surface": reading.versionTwo("thing.surface",
			reading.surfaceStep(&into.surface)),
		"swarm": reading.versionTwo("thing.swarm",
			reading.swarmStep(&into.swarm)),
	}
}

// surfaceStep reads a star's surface: its temperature in kelvin and its
// brightness at its own radius, in the green, both.
func (reading reader) surfaceStep(into **Surface) step {
	return func(_, value *yaml.Node) error {
		got := &Surface{}
		err := reading.keys(value, map[string]step{
			"kelvin": reading.number(&got.Kelvin, leastKelvin, mostKelvin),
			"green":  reading.number(&got.Green, leastGreen, mostGreen),
		}, nil)
		if err == nil {
			err = reading.all(value, "a surface", "kelvin", "green")
		}
		if err == nil {
			*into = got
		}
		return err
	}
}

// leastGreen is the least a star's brightness at its radius may be.
// Picked: a hair over none, since a star with no light is no lamp.
const leastGreen = 1e-9

// mostGreen is the most a star's brightness at its radius may be. Picked:
// far brighter than any star the renderer can show.
const mostGreen = 1e12

// swarmStep reads a lantern's swarm. The rings, panels, band width and
// turn are required; wear, glass, spread, narrowest and fastest are
// nought where not said.
func (reading reader) swarmStep(into **Swarm) step {
	return func(_, value *yaml.Node) error {
		got := &Swarm{}
		var orbits, panels, turn, fastest float64
		err := reading.keys(value, map[string]step{
			"orbits":     reading.whole(&orbits, leastRing, mostRing),
			"panels":     reading.whole(&panels, leastRing, mostRing),
			"band-width": reading.number(&got.BandWidth, noShare, mostSwarm),
			"wear":       reading.number(&got.Wear, noShare, wholeShare),
			"glass":      reading.number(&got.Glass, noShare, mostSwarm),
			"spread":     reading.number(&got.Spread, noShare, mostSwarm),
			"narrowest":  reading.number(&got.Narrowest, noShare, mostSwarm),
			"turn":       reading.quantity(&turn, "s", noShare, mostSwarmTurn),
			"fastest":    reading.quantity(&fastest, "s", noShare, mostSwarmTurn),
		}, nil)
		if err == nil {
			err = reading.all(value, "a swarm", "orbits", "panels",
				"band-width", "turn")
		}
		if err == nil {
			got.Orbits, got.Panels = int(orbits), int(panels)
			got.Turn = time.Duration(turn * float64(time.Second))
			got.Fastest = time.Duration(fastest * float64(time.Second))
			*into = got
		}
		return err
	}
}

// leastRing is the least a swarm's rings, or a ring's panels, may be.
// It is defined as one.
const leastRing = 1

// mostRing is the most a swarm's rings, or a ring's panels, may be.
// Picked: past what a picture holds.
const mostRing = 1e5

// mostSwarm is the most a swarm's width, spread, narrowest ring or glass
// index may be, in radii of the star or as an index. Picked: far past any
// swarm.
const mostSwarm = 1e6

// mostSwarmTurn is the most a swarm's turn may be, in seconds. Picked: a
// century.
const mostSwarmTurn = 3.2e9

// PlacedAt is where the thing says it stands: origin, anchor or frame; or
// nothing, when it says none.
func (made Thing) PlacedAt() string { return made.space.place }

// Radius is the radius a thing says, as its number and its unit, which is
// m, km or radii; and whether it says one.
func (made Thing) Radius() (value float64, unit string, said bool) {
	if made.space.radius == nil {
		return 0, "", false
	}
	return made.space.radius.value, made.space.radius.unit, true
}

// Surface is the surface a star or a lantern's star says, and whether it
// says one.
func (made Thing) Surface() (Surface, bool) {
	if made.space.surface == nil {
		return Surface{}, false
	}
	return *made.space.surface, true
}

// Swarm is the swarm a lantern says, and whether it says one.
func (made Thing) Swarm() (Swarm, bool) {
	if made.space.swarm == nil {
		return Swarm{}, false
	}
	return *made.space.swarm, true
}

// Turning is whether a lantern says its rings turn, and whether it says.
func (made Thing) Turning() (turns, said bool) {
	if made.space.turning == nil {
		return false, false
	}
	return *made.space.turning, true
}

// Temperatures is the kelvins a thing's lights are listed at, in the
// order written, and whether it lists them. A thing that says a range
// lists none.
func (made Thing) Temperatures() ([]float64, bool) {
	if made.space.kelvin == nil || made.space.kelvin.list == nil {
		return nil, false
	}
	return slices.Clone(made.space.kelvin.list), true
}

// orbiting is the keys of a culture orbital.
func (reading reader) orbiting(into *spaceThing) map[string]step {
	return map[string]step{
		"radius": reading.versionTwo("thing.radius",
			reading.lengthStep(&into.radius)),
		"width": reading.versionTwo("thing.width",
			reading.lengthStep(&into.width)),
		"walls": reading.versionTwo("thing.walls",
			reading.lengthStep(&into.walls)),
		"lean":  reading.versionTwo("thing.lean", reading.leanStep(&into.lean)),
		"sense": reading.versionTwo("thing.sense", reading.senseStep(&into.sense)),
		"lights": reading.versionTwo("thing.lights",
			reading.lightsStep(&into.kelvin)),
	}
}

// leanStep reads a lean, a number of degrees from the axis.
func (reading reader) leanStep(into **float64) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"value": reading.maybe(into, -mostLean, mostLean),
			"unit":  reading.only("deg"),
		}, nil)
		if err == nil {
			err = reading.all(value, "a lean", "value", "unit")
		}
		return err
	}
}

// mostLean is the most a thing leans from its axis, in degrees. It is
// defined as a right angle: past it the thing leans the other way.
const mostLean = 90

// senseStep reads which way a thing turns: one way, 1, or the other, -1.
func (reading reader) senseStep(into *int) step {
	return func(name, value *yaml.Node) error {
		var got float64
		if err := reading.number(&got, -turnsOne, turnsOne)(name, value); err != nil {
			return err
		}
		if got != turnsOne && got != -turnsOne {
			return reading.refuse(value, "%s takes 1 or -1, not %q",
				name.Value, value.Value)
		}
		*into = int(got)
		return nil
	}
}

// turnsOne is the size of a sense of turning, either way. It is defined
// as one.
const turnsOne = 1

// lightsStep reads the lights a thing carries: the warmest and the
// coolest of their colours, as black bodies' temperatures in kelvin.
func (reading reader) lightsStep(into **kelvinRange) step {
	return func(_, value *yaml.Node) error {
		return reading.keys(value, map[string]step{
			"kelvin": reading.kelvinStep(into),
		}, nil)
	}
}

// kelvinStep reads temperatures in kelvin: a range, from one to another, or
// a list of them, each as written.
func (reading reader) kelvinStep(into **kelvinRange) step {
	return func(name, value *yaml.Node) error {
		if value.Kind == yaml.SequenceNode {
			return reading.kelvinList(into)(name, value)
		}
		got := kelvinRange{}
		err := reading.keys(value, map[string]step{
			"from": reading.number(&got.from, leastKelvin, mostKelvin),
			"to":   reading.number(&got.to, leastKelvin, mostKelvin),
		}, nil)
		if err == nil {
			err = reading.all(value, "a range of kelvin", "from", "to")
		}
		if err == nil {
			*into = &got
		}
		return err
	}
}

// kelvinList reads a list of temperatures in kelvin, one or more, each from
// the least to the most a light may be.
func (reading reader) kelvinList(into **kelvinRange) step {
	return func(name, value *yaml.Node) error {
		if len(value.Content) == noKelvins {
			return reading.refuse(value, "%s lists no temperatures",
				name.Value)
		}
		got := kelvinRange{list: make([]float64, len(value.Content))}
		for index, each := range value.Content {
			err := reading.number(&got.list[index], leastKelvin,
				mostKelvin)(name, each)
			if err != nil {
				return err
			}
		}
		*into = &got
		return nil
	}
}

// noKelvins is the count of temperatures in a list that has none. It is
// defined as zero.
const noKelvins = 0

// leastKelvin is the coolest a light's temperature may be, in kelvin. It
// is defined as one.
const leastKelvin = 1

// mostKelvin is the hottest a light's temperature may be, in kelvin.
// Picked: a million, which holds every light there is.
const mostKelvin = 1e6

// nebulous is the keys of a nebula.
func (reading reader) nebulous(into *spaceThing) map[string]step {
	return map[string]step{
		"thickness": reading.versionTwo("thing.thickness",
			reading.maybe(&into.thickness, leastThickness, mostThickness)),
		"neon": reading.versionTwo("thing.neon",
			reading.maybe(&into.neon, noShare, wholeShare)),
		"argon": reading.versionTwo("thing.argon",
			reading.maybe(&into.argon, noShare, wholeShare)),
		"glow": reading.versionTwo("thing.glow",
			reading.maybe(&into.glow, noShare, mostGlow)),
	}
}

// leastThickness is the least a nebula's thickness may be. Picked: the
// least the exposure's range takes.
const leastThickness = 1e-12

// mostThickness is the most a nebula's thickness may be. Picked: far
// thicker than any scene wants.
const mostThickness = 1e3

// noShare is a gas that is none of a nebula. It is defined as none.
const noShare = 0

// wholeShare is a gas that is all of a nebula. It is defined as the whole,
// one.
const wholeShare = 1

// mostGlow is the most a nebula's glow may be. Picked: a thousand times
// the base.
const mostGlow = 1e3

// lengthStep reads a length: a number and its unit, metres, kilometres or
// the radii of the star the set is about. A length in radii is kept to be
// checked for a star once the set is read.
func (reading reader) lengthStep(into **length) step {
	return func(_, value *yaml.Node) error {
		got := &length{}
		err := reading.keys(value, map[string]step{
			"value": reading.number(&got.value, -mostLength, mostLength),
			"unit":  reading.word(&got.unit, "m", "km", "radii"),
		}, nil)
		if err == nil {
			err = reading.all(value, "a length", "value", "unit")
		}
		if err == nil {
			*into = got
			if got.unit == "radii" {
				reading.set.radii = append(reading.set.radii,
					position{value.Line, value.Column})
			}
		}
		return err
	}
}

// mostLength is the most a length may be, in its own unit. Picked: well
// beyond any scene in metres.
const mostLength = 1e15

// position is a place in the file a set was read from.
type position struct{ line, column int }

// foundStar refuses a length in radii in a set that has no star for it to
// be the radii of.
func (reading reader) foundStar() error {
	made := reading.set
	if len(made.radii) == noRadii {
		return nil
	}
	if slices.ContainsFunc(made.things, func(each Thing) bool {
		return each.kind == "star"
	}) {
		return nil
	}
	return fmt.Errorf("%s:%d:%d: a length in radii is the radii of a "+
		"star, and the set has no star", reading.file, made.radii[firstKey].line,
		made.radii[firstKey].column)
}

// noRadii is the count of lengths in radii in a set that has none. It is
// defined as zero.
const noRadii = 0

// placeStep reads where a thing says it stands, by name.
func (reading reader) placeStep(into *string) step {
	return func(_, value *yaml.Node) error {
		err := reading.keys(value, map[string]step{
			"at": reading.word(into, "anchor", "frame", "origin"),
		}, nil)
		if err == nil {
			err = reading.all(value, "a place", "at")
		}
		return err
	}
}
