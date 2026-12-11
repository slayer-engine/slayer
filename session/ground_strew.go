package session

// A terrain may strew stones over its ground: stones of many sizes laid
// on the drawn ground about the set's camera, each as far off as its size
// is seen, more where the ground is steep or under a face, none in the
// set's clearings, and its walls stacked whole.

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/elements/earth/strew"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// the numbers a strew's stones are made by
const (
	// stoneShapes is how many stones are made to be laid, each a shared
	// mesh. Picked: enough that no repeat reads across a slope.
	stoneShapes = 16
	// stoneAround is how finely each is cut round. Picked: as manufacture
	// cuts a cobble or a boulder.
	stoneAround = 12
	// the spans a stone's middle axis, as a share of its long, its short,
	// as a share of its middle, and its wear are drawn from: manufacture's
	// stone rows' middle and short, and its boulder's wear.
	middleLeast, middleMost = 0.6, 0.95
	shortLeast, shortMost   = 0.5, 0.9
	wornLeast, wornMost     = 0, 0.5
)

// which draw of a made stone a number is for
const (
	drawMiddle = iota // its middle axis
	drawShort         // its short axis
	drawWorn          // its wear
)

// strewStones lays the terrain's strew about the set's camera and adds
// its stones to the world, a thing of each colour. A terrain that strews
// none asks nothing.
func (stage *staging) strewStones(ground set.Terrain) error {
	said, strews := ground.Strew()
	if !strews {
		return nil
	}
	eye, err := stage.seen()
	if err != nil {
		return fmt.Errorf("a strew: %w", err)
	}
	shapes, err := stoneShapesOf(said.Seed)
	if err != nil {
		return fmt.Errorf("the strew's stones: %w", err)
	}
	laying := said.Laying(stage.west, stage.north)
	laying.Walls = append(laying.Walls, stage.terraceWalls()...)
	under := swardGround{surfaces: stage.grounds,
		top: stage.groundExtent.Max.Y + swardAbove,
		seen: swardSightOf(eye, shadowOf(stage.recipes, said.Largest,
			laying.Reach*said.Largest))}
	laid, err := strew.Lay(laying, shapes, under, eye.Place.Origin)
	if err != nil {
		return fmt.Errorf("the strew: %w", err)
	}
	stage.strewThings(said, laid)
	return nil
}

// strewThings adds a strew's stones to the world, a thing of each colour,
// and says in the draw's notes how many lie.
func (stage *staging) strewThings(said set.Strew, laid strew.Laid) {
	for slot, group := range laid.Groups {
		if group == nil {
			continue
		}
		colour := said.Colours[slot]
		stage.world.Add(thing.Thing{Shape: group, Material: &thing.Material{
			Name:   fmt.Sprintf("strewn stones of colour %d", slot+1),
			Source: said.Source,
			Colour: maths.RGB(colour[0], colour[1], colour[2])}})
	}
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: fmt.Sprintf("the strew: %d stones about the camera, %d of "+
			"them in walls", laid.Count(), laid.Walled())})
}

// stoneShapesOf is the stones a strew lays, made once from its seed: each
// its own middle, short and wear, drawn from the spans above.
func stoneShapesOf(seed uint64) ([]*mesh.Mesh, error) {
	made := make([]*mesh.Mesh, 0, stoneShapes)
	for kind := range stoneShapes {
		draw := func(which int) float64 {
			return noise.Hash3(seed, int64(kind), 0, int64(which))
		}
		stone, err := manufacture.Stone(
			stoneSpan(middleLeast, middleMost, draw(drawMiddle)),
			stoneSpan(shortLeast, shortMost, draw(drawShort)),
			stoneSpan(wornLeast, wornMost, draw(drawWorn)),
			seed+uint64(kind), stoneAround)
		if err != nil {
			return nil, err
		}
		made = append(made, stone)
	}
	return made, nil
}

// stoneSpan is a number a share of the way across a span.
func stoneSpan(least, most, share float64) float64 {
	return least + (most-least)*share
}
