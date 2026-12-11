package named

import (
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The nearer stand fans out along the left border of the wide view. Its
// taller crowns lie beyond the animal's far-side clearance at Z=263 m.
var shoulderPlants = []shelfGrowth{
	{shelfSite{205.5, 264.8, .46}, "surge"}, {shelfSite{204.7, 265.1, .35}, "moderate"},
	{shelfSite{204.2, 266.1, .42}, "surge"}, {shelfSite{203.4, 265.1, .24}, "moderate"},
	{shelfSite{202.7, 264.8, .32}, "moderate"}, {shelfSite{202.3, 266.4, .27}, "surge"},
	{shelfSite{201.7, 265.5, .17}, "moderate"}, {shelfSite{201.2, 266.1, .12}, "surge"},
	{shelfSite{203.9, 268.3, .30}, "moderate"}, {shelfSite{203.0, 269.3, .17}, "surge"},
	{shelfSite{201.0, 268.8, .13}, "moderate"}, {shelfSite{199.7, 268.7, .09}, "moderate"},
}

// stageReefShoulder places the foreground lava slabs and shoulder kelp stand onto world.
func stageReefShoulder(world *thing.World, bed thing.Thing, existing shelfMover) (shelfMover, error) {
	// Stagger broad, flattened lava shelves, with small broken blocks at
	// the toe. Elevations are measured from the local surveyed floor.
	type slab struct{ x, z, length, lift, bearing float64 }
	layers := []slab{
		{185.4, 254.2, 5.6, -.18, .40}, {185.1, 254.4, 4.5, .40, .34},
		{184.6, 254.6, 3.4, .84, .29}, {184.3, 254.5, 2.45, 1.14, .35},
		{188.1, 255.1, 3.4, -.14, .47}, {187.9, 255.3, 2.5, .26, .43},
		{189.8, 256.0, 1.24, -.10, .62}, {190.6, 255.3, .63, -.06, .20},
		{185.6, 251.5, 2.5, -.16, .37}, {185.4, 251.6, 1.7, .20, .31},
	}
	for i, s := range layers {
		solid, err := manufacture.Stone(.68, .30, .41, uint64(841+i), 16)
		if err != nil {
			return nil, err
		}
		root, err := shelfRoot(bed, shelfSite{x: s.x, z: s.z})
		if err != nil {
			return nil, err
		}
		root.Y += s.lift
		pose := maths.NewSubspace(root, maths.About(maths.Up, s.bearing), s.length)
		tint := float64(i%3) * .025
		world.Add(thing.Thing{Shape: solid, Motion: thing.Still(pose), Material: &thing.Material{
			Name: "authored basalt ledge", Colour: maths.RGB(.19+tint, .17+tint, .13+tint),
		}})
	}
	stand, err := shelfPlantSites(bed, shoulderPlants)
	if err != nil {
		return nil, err
	}
	return func(at time.Duration) ([]thing.Thing, error) {
		first, err := existing(at)
		if err != nil {
			return nil, err
		}
		front, err := stand(at)
		if err != nil {
			return nil, err
		}
		return append(first, front...), nil
	}, nil
}
