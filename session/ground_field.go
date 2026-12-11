package session

// A set may sow fields on its terrain: a crop in rows, each plant founded
// on the drawn ground under it and drawn as finely as its distance from
// the set's camera asks, at the stage the scene's date puts the crop in.

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// fields lays each field the set sows on the drawn ground about the set's
// camera. A set that sows none asks nothing.
func (stage *staging) fields(read set.Set) error {
	sown := read.Fields()
	if len(sown) == 0 {
		return nil
	}
	eye, err := stage.seen()
	if err != nil {
		return fmt.Errorf("a field: %w", err)
	}
	under := swardGround{surfaces: stage.grounds,
		top: stage.groundExtent.Max.Y + swardAbove}
	for _, each := range sown {
		if err := stage.field(each, under, eye.Place.Origin); err != nil {
			return err
		}
	}
	return nil
}

// field lays one field and adds its plants to the world, a thing of each
// colour, and says in the draw's notes what stood and at which levels.
func (stage *staging) field(said set.Field, under swardGround,
	eye maths.Vec) error {
	sown := fieldOf(said, stage.west, stage.north)
	sown.Lines = stage.terraceRows(sown)
	laid, err := cereals.Lay(sown, under, eye)
	if err != nil {
		return fmt.Errorf("the field %s: %w", said.Name(), err)
	}
	start := len(stage.world.Things)
	colours := said.Profile().Colours.List()
	for slot, group := range laid.Groups {
		if group == nil {
			continue
		}
		colour := colours[slot]
		stage.world.Add(thing.Thing{Shape: group, Material: &thing.Material{
			Name:   fmt.Sprintf("%s, %s", said.Name(), cereals.SlotNames[slot]),
			Source: said.Profile().Source,
			Colour: maths.RGB(colour[0], colour[1], colour[2])}})
	}
	stage.recordAuthor(start, "scene.set.fields", said.Name())
	levels := laid.Levels()
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: fmt.Sprintf("the field %s, %s, %s: %d plants, %d at demo "+
			"within %g m of the camera, %d at quick within %g m, %d at hull",
			said.Name(), said.Species(), said.Growth().Stage, laid.Plants(),
			levels[cereals.Demo], said.Near(), levels[cereals.Quick],
			said.Far(), levels[cereals.Hull])})
	return nil
}

// fieldOf is a set's field as the cereals lay it, in the scene's metres:
// x east of the terrain's west edge and z south of its north edge, its
// rows running the way the set's heading, clockwise from north, says.
func fieldOf(said set.Field, west, north float64) cereals.Field {
	corners := said.Corners()
	scene := make([][2]float64, len(corners))
	for at, corner := range corners {
		scene[at] = [2]float64{corner[0] - west, north - corner[1]}
	}
	heading := said.Heading() * maths.Degree
	return cereals.Field{Profile: said.Profile(), Growth: said.Growth(),
		Corners: scene, Along: [2]float64{math.Sin(heading),
			-math.Cos(heading)}, Rows: said.Rows(), Spacing: said.Spacing(),
		Near: said.Near(), Far: said.Far(), Seed: said.Seed()}
}
