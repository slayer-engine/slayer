package set

// Ground kept clear: a set may name areas of its ground where nothing
// stands but what it says the area is for, a walk or a stair, say. The
// set is refused, naming both, where a thing's foot stands in one, or a
// flight of terraces or a field lies over one, that it is not for.
//
// It is read whole, after everything else the set says, since the areas
// may be written before or after what stands in them.

import (
	"slices"

	yaml "gopkg.in/yaml.v3"
)

// Clearing is ground the set keeps clear, by its name: its outline's
// corners, [east, north], and the names of what may stand in it, each a
// thing, a recipe, a kind, a flight of terraces or a field.
type Clearing struct {
	Name    string
	Outline [][2]float64
	For     []string
	// at is where it was written, for a refusal to point at.
	at *yaml.Node
}

// Clearings is the ground the set keeps clear, in the order written.
func (made Set) Clearings() []Clearing { return slices.Clone(made.clear) }

// keptClear reads the ground a set keeps clear, each area by its name:
// its outline, which it must say, and what it is for, if anything.
func (reading reader) keptClear(_, value *yaml.Node) error {
	return reading.each(value, func(name, block *yaml.Node) error {
		made := Clearing{Name: name.Value, at: block}
		err := reading.keys(block, map[string]step{
			"outline": reading.placeList(&made.Outline, leastCorners,
				"ground kept clear's outline"),
			"for": reading.words(&made.For),
		}, nil)
		if err == nil {
			err = reading.all(block, "ground kept clear", "outline")
		}
		reading.set.clear = append(reading.set.clear, made)
		return err
	})
}

// cleared refuses a set whose ground kept clear holds something it is
// not for: a thing standing in it, or a flight or a field over it.
func (reading reader) cleared() error {
	for _, area := range reading.set.clear {
		if err := errorsOf(reading.thingsClearOf(area),
			reading.flightsClearOf(area),
			reading.fieldsClearOf(area)); err != nil {
			return err
		}
	}
	return nil
}

// errorsOf is the first of some errors that is one, or nothing.
func errorsOf(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// thingsClearOf refuses a thing whose foot stands in an area, unless the
// area is for its name, its recipe or its kind.
func (reading reader) thingsClearOf(area Clearing) error {
	for _, made := range reading.set.things {
		foot := made.foot()
		if area.takes(made.name, made.recipe, made.kind) ||
			!holdsPlace(area.Outline, foot) {
			continue
		}
		return reading.refuse(area.at, "the ground kept clear as %q "+
			"holds the thing %q, standing at [%g, %g]; move it, or say "+
			"the area is for it", area.Name, made.name, foot[0], foot[1])
	}
	return nil
}

// flightsClearOf refuses a flight of terraces whose outline meets an
// area's, unless the area is for it.
func (reading reader) flightsClearOf(area Clearing) error {
	if reading.set.terrain == nil {
		return nil
	}
	for _, flight := range reading.set.terrain.terraces {
		if area.takes(flight.Name) ||
			!outlinesMeet(area.Outline, flight.Outline) {
			continue
		}
		return reading.refuse(area.at, "the ground kept clear as %q lies "+
			"under the flight of terraces %q; draw the flight's outline "+
			"clear of it, or say the area is for it", area.Name,
			flight.Name)
	}
	return nil
}

// fieldsClearOf refuses a field whose corners meet an area's outline,
// unless the area is for it.
func (reading reader) fieldsClearOf(area Clearing) error {
	for _, field := range reading.set.fields {
		if area.takes(field.name) ||
			!outlinesMeet(area.Outline, field.corners) {
			continue
		}
		return reading.refuse(area.at, "the ground kept clear as %q lies "+
			"under the field %q; draw the field clear of it, or say the "+
			"area is for it", area.Name, field.name)
	}
	return nil
}

// takes is whether an area is for any of some names.
func (area Clearing) takes(names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		return name != "" && slices.Contains(area.For, name)
	})
}

// foot is where a thing stands on the ground, [east, north]: its
// absolute position's where it says one, else its easting and northing.
func (made Thing) foot() [2]float64 {
	if made.position != nil {
		return [2]float64{made.position.east, made.position.north}
	}
	return [2]float64{made.east, made.north}
}

// holdsPlace is whether an outline holds a place, by how many of its
// sides a line from the place toward the east crosses: an odd number.
func holdsPlace(outline [][2]float64, place [2]float64) bool {
	held := false
	for at := range outline {
		one, other := outline[at], outline[(at+1)%len(outline)]
		if (one[1] > place[1]) == (other[1] > place[1]) {
			continue
		}
		share := (place[1] - one[1]) / (other[1] - one[1])
		if place[0] < one[0]+share*(other[0]-one[0]) {
			held = !held
		}
	}
	return held
}

// outlinesMeet is whether two outlines share ground: a side of one
// crosses a side of the other, or a corner of either lies in the other.
func outlinesMeet(one, other [][2]float64) bool {
	within := func(outline [][2]float64) func([2]float64) bool {
		return func(place [2]float64) bool {
			return holdsPlace(outline, place)
		}
	}
	return slices.ContainsFunc(one, within(other)) ||
		slices.ContainsFunc(other, within(one)) || sidesCross(one, other)
}

// sidesCross is whether a side of one outline crosses a side of another.
func sidesCross(one, other [][2]float64) bool {
	for at := range one {
		from, to := one[at], one[(at+1)%len(one)]
		for each := range other {
			if segmentsCross(from, to, other[each],
				other[(each+1)%len(other)]) {
				return true
			}
		}
	}
	return false
}

// segmentsCross is whether two straight sides cross, each end of each on
// the other side of the other's line from its other end.
func segmentsCross(from, to, start, end [2]float64) bool {
	return turnOf(from, to, start)*turnOf(from, to, end) < 0 &&
		turnOf(start, end, from)*turnOf(start, end, to) < 0
}

// turnOf is which way a path from one place through a second turns to
// reach a third: above nought to the left, below it to the right.
func turnOf(one, two, three [2]float64) float64 {
	return (two[0]-one[0])*(three[1]-one[1]) -
		(two[1]-one[1])*(three[0]-one[0])
}
