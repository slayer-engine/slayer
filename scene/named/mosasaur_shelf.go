package named

import (
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// These metres describe the shot, including loose rubble and the size of
// the gaps in the growth. The surveyed bed supplies every root elevation.
type shelfSite struct {
	x, z, scale float64
}

var shelfRubble = []shelfSite{
	{184.2, 251.2, 1.15}, {184.8, 252.1, .51}, {185.3, 250.4, .63},
	{187.4, 246.9, .81}, {188.2, 247.4, .42}, {189.5, 246.2, .28},
	{196.1, 247.9, .58}, {197.0, 247.5, .31}, {199.4, 249.6, .74},
	{200.2, 249.9, .39}, {204.3, 248.2, 1.05}, {205.1, 249.0, .46},
	{199.0, 251.6, 1.45}, {199.6, 252.0, .71}, {198.3, 251.9, .38},
	{200.7, 252.4, .54}, {197.1, 253.4, .24}, {196.8, 253.7, .12},
	{207.9, 252.2, 1.48}, {209.0, 251.6, .66}, {209.8, 252.0, .36},
	{205.0, 263.1, 1.02}, {205.7, 262.5, .54}, {207.0, 263.5, .69},
	{195.3, 265.9, .87}, {196.2, 266.1, .28}, {197.3, 267.0, .53},
	{190.0, 265.3, 1.03}, {190.8, 265.8, .40}, {189.2, 266.3, .56},
}

type shelfGrowth struct {
	shelfSite
	condition string
}

var shelfPlants = []shelfGrowth{
	{shelfSite{185.0, 251.3, .28}, "moderate"},
	{shelfSite{185.6, 252.5, .13}, "surge"},
	{shelfSite{186.6, 253.4, .08}, "moderate"},
	{shelfSite{187.5, 246.8, .18}, "surge"},
	{shelfSite{188.3, 247.6, .12}, "moderate"},
	{shelfSite{189.1, 247.1, .07}, "moderate"},
	{shelfSite{198.9, 249.6, .15}, "surge"},
	{shelfSite{200.6, 249.8, .09}, "moderate"},
	{shelfSite{199.2, 251.3, .18}, "moderate"},
	{shelfSite{198.9, 252.0, .09}, "surge"},
	{shelfSite{197.4, 253.1, .065}, "surge"},
	{shelfSite{205.7, 248.6, .18}, "surge"},
	{shelfSite{207.5, 252.0, .26}, "moderate"},
	{shelfSite{209.2, 253.4, .11}, "surge"},
	{shelfSite{207.4, 263.1, .34}, "moderate"},
	{shelfSite{205.5, 263.0, .21}, "surge"},
	{shelfSite{204.3, 263.3, .11}, "moderate"},
	{shelfSite{196.4, 265.5, .18}, "surge"},
	{shelfSite{198.7, 266.4, .09}, "moderate"},
	{shelfSite{190.3, 265.4, .25}, "moderate"},
	{shelfSite{189.6, 266.3, .11}, "surge"},
}

type shelfMover func(time.Duration) ([]thing.Thing, error)

// shelfRoot projects site onto bed vertically and returns the world seabed contact point.
func shelfRoot(bed thing.Thing, site shelfSite) (maths.Vec, error) {
	hitter, ok := bed.Shape.(shape.Hitter)
	if !ok {
		return maths.Vec{}, fmt.Errorf("mosasaur shelf: bed needs exact intersections")
	}
	placed := bed.At(0)
	ray := maths.NewRay(maths.V(site.x, 0, site.z), maths.Up.Neg())
	depth, found := hitter.Hit(placed.RayIn(ray), 0, 50)
	if !found {
		return maths.Vec{}, fmt.Errorf("mosasaur shelf: no surveyed bed at %.2f, %.2f", site.x, site.z)
	}
	return placed.Out(placed.RayIn(ray).Point(depth)), nil
}

type shelfSand struct {
	underlying texture.Texture
	frame      maths.Subspace
}

// At adds authored fine sand and broken ripples to the existing hardbottom
// map. The broad sand-to-pavement divisions remain visible.
func (sand shelfSand) At(local maths.Vec) maths.Light {
	return sand.Within(local, 0)
}

// Within returns the rippled hardbottom sand colour filtered over footprint.
func (sand shelfSand) Within(local maths.Vec, footprint float64) maths.Light {
	ground := texture.Sample(sand.underlying, local, footprint)
	point := sand.frame.Out(local)
	edge := math.Hypot((point.X-196)/25, (point.Z-256)/24)
	coverage := 1 - maths.Smooth(.68, 1, edge)
	if coverage <= 0 {
		return ground
	}
	bend := noise.Gradient(341, point.X/1.25, 0, point.Z/1.25)
	pockets := maths.Smooth(-.18, .30, noise.Gradient(342, point.X/2.8, 0, point.Z/2.8))
	ridge := math.Cos(2*math.Pi*(point.Z+.26*point.X)/.27 + 3.2*bend)
	grain := noise.Gradient(119, point.X/.045, 0, point.Z/.045)
	sandShare := maths.Smooth(.15, .39, ground.R)
	grain *= 1 - maths.Smooth(.02, .065, footprint)
	ridge *= 1 - maths.Smooth(.12, .30, footprint)
	return ground.Scale(1 + coverage*(.09*grain+.055*sandShare*pockets*ridge))
}

// shelfStones places the submerged volcanic rubble stones on bed.
func shelfStones(bed thing.Thing) ([]thing.Thing, error) {
	var stones []thing.Thing
	for variant, middle := range []float64{.66, .79, .88} {
		solid, err := manufacture.Stone(middle, .51, .51, uint64(631+variant), 8)
		if err != nil {
			return nil, err
		}
		look := &thing.Material{Name: "submerged volcanic rubble",
			Colour: maths.RGB(.27+.026*float64(variant), .235, .15)}
		for index := variant; index < len(shelfRubble); index += 3 {
			site := shelfRubble[index]
			root, err := shelfRoot(bed, site)
			if err != nil {
				return nil, err
			}
			root.Y -= .12 * site.scale
			at := maths.NewSubspace(root, maths.About(maths.Up, 2.4*float64(index)), site.scale)
			stones = append(stones, thing.Thing{Shape: solid, Material: look, Motion: thing.Still(at)})
		}
	}
	return stones, nil
}

// shelfKelp stages the default animated kelp stand on bed.
func shelfKelp(bed thing.Thing) (shelfMover, error) {
	return shelfPlantSites(bed, shelfPlants)
}

// shelfPlantSites validates root depths and builds an animated kelp mover for sites.
func shelfPlantSites(bed thing.Thing, sites []shelfGrowth) (shelfMover, error) {
	file, raw, err := manufacture.EmbeddedAlgaBook("kelp")
	if err != nil {
		return nil, err
	}
	book, err := manufacture.ReadKelpProfiles(file, raw)
	if err != nil {
		return nil, err
	}
	type plant struct {
		kind manufacture.Kind
		at   maths.Subspace
	}
	plants := make([]plant, 0, len(sites))
	for index, spot := range sites {
		root, err := shelfRoot(bed, spot.shelfSite)
		if err != nil {
			return nil, err
		}
		kind, err := book.NewGiantKelp(spot.condition, false)
		if err != nil {
			return nil, err
		}
		root.Y -= .025
		scale := min(spot.scale, (-root.Y-.5)/12)
		if scale <= 0 {
			return nil, fmt.Errorf("mosasaur shelf: kelp root is too shallow at %.2f, %.2f", spot.x, spot.z)
		}
		at := maths.NewSubspace(root, maths.About(maths.Up, .35*math.Sin(float64(index))), scale)
		plants = append(plants, plant{kind, at})
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		var stand []thing.Thing
		for index, plant := range plants {
			phase := time.Duration(index%5) * 310 * time.Millisecond
			made, err := manufacture.MakeAtTime(plant.kind, manufacture.Sow(330+uint64(index)), "quick", clock+phase)
			if err != nil {
				return nil, err
			}
			parts, err := made.Things(plant.at)
			if err != nil {
				return nil, err
			}
			stand = append(stand, parts...)
		}
		return stand, nil
	}, nil
}

type shelfShoal struct {
	species       string
	count         int
	seed          uint64
	origin, drift maths.Vec
	scale, phase  float64
}

var shelfSchools = []shelfShoal{
	{"mediterranean-chromis", 20, 410, maths.V(194.2, -6.85, 252.8), maths.V(.82, .08, .16), 1.28, .15},
	{"mediterranean-chromis", 17, 411, maths.V(195.6, -6.40, 253.1), maths.V(.72, -.03, .30), 1.32, .83},
	{"mediterranean-chromis", 18, 412, maths.V(193.2, -6.57, 253.5), maths.V(.66, .02, .18), 1.16, 1.54},
	{"pacific-sardine", 16, 530, maths.V(199.5, -2.75, 253.5), maths.V(-.91, .02, -.31), 1.2, 2.53},
	{"pacific-sardine", 18, 531, maths.V(200.8, -3.02, 253.9), maths.V(-.83, -.04, -.36), 1.11, 3.14},
	{"pacific-sardine", 13, 532, maths.V(202.0, -3.20, 254.7), maths.V(-.88, .04, -.28), 1.07, 3.67},
}

// placement computes the school world subspace and heading at seconds.
func (school shelfShoal) placement(seconds float64) maths.Subspace {
	phase := school.phase + seconds*1.7
	wander := maths.V(.11*math.Sin(phase), .15*math.Sin(phase), .26*math.Cos(phase*.7))
	centre := school.origin.Add(school.drift.Scale(seconds)).Add(wander)
	tangent := school.drift.Add(maths.V(.187*math.Cos(phase), .255*math.Cos(phase), -.3094*math.Sin(phase*.7)))
	return maths.NewSubspace(centre, reefFishFacing(tangent, .17*math.Sin(phase)), school.scale)
}

// makeShelfShoal builds an animated fish school mover for school.
func makeShelfShoal(book *manufacture.FishProfiles, school shelfShoal, voxelFish, chase bool) (shelfMover, error) {
	kind, err := book.NewFish(school.species, manufacture.FishOptions{School: school.count, SchoolMotion: true, VoxelSculpt: voxelFish})
	if err != nil {
		return nil, err
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		made, err := manufacture.MakeAtTime(kind, manufacture.Sow(school.seed), "quick", clock)
		if err != nil {
			return nil, err
		}
		position := school.placement(clock.Seconds())
		if chase && school.seed == 530 {
			position = rapQuarryPlacement(clock.Seconds(), school.scale)
		}
		return made.Things(position)
	}, nil
}

// moveMosasaurShelf combines the kelp growth mover with all shelf fish schools.
func moveMosasaurShelf(book *manufacture.FishProfiles, growth shelfMover, voxelFish, chase bool) ([]shelfMover, error) {
	movers := []shelfMover{growth}
	for _, school := range shelfSchools {
		move, err := makeShelfShoal(book, school, voxelFish, chase)
		if err != nil {
			return nil, err
		}
		movers = append(movers, move)
	}
	return movers, nil
}
