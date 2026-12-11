package named

import (
	"math"
	"time"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

type saltCoralBank struct {
	x, z, across, depth float64
	colonies            int
}

// Low forests straddle the pursuit rather than growing through it. The
// surveyed floor provides each holdfast elevation.
var saltCoralBanks = [...]saltCoralBank{
	{193, 263.8, 9, 3.7, 16},
	{202, 267.0, 8, 3.4, 17},
	{211, 266.1, 8, 4.3, 18},
	{220, 261.4, 7, 4.4, 15},
	{210, 252.8, 8, 3.6, 15},
	{198, 250.3, 9, 3.9, 17},
}

// stageSaltReefFloor populates the Salt reef banks with coral, shell debris, urchins and surge algae.
func stageSaltReefFloor(world *thing.World, bed thing.Thing) (shelfMover, error) {
	var colonies [5]manufacture.Kind
	for i := range colonies {
		spec := manufacture.CoralSpec{
			Height: measure.Metres(.42 + .10*float64(i)),
			Radius: measure.Metres(.045 + .009*float64(i)),
			Levels: 2 + i%2, Corallites: i == 0 || i == 2,
		}
		colony, err := manufacture.Coral(spec)
		if err != nil {
			return nil, err
		}
		colonies[i] = colony
	}
	stocks := make([][]thing.Thing, len(colonies))
	for i, colony := range colonies {
		made, err := manufacture.Make(colony, manufacture.Sow(8961+uint64(i)*31))
		if err != nil {
			return nil, err
		}
		stocks[i], err = made.Things(maths.NewSubspace(maths.Vec{}, maths.Identity, 1))
		if err != nil {
			return nil, err
		}
	}
	urchin, err := reefUrchin()
	if err != nil {
		return nil, err
	}
	shell, err := reefShell(.80)
	if err != nil {
		return nil, err
	}
	debris := &thing.Material{Name: "reef shell fragments", Colour: maths.RGB(.51, .41, .32),
		Satin: .19, Crinkle: &thing.Crinkle{Size: .028, Slope: .16, Seed: 8951}}
	spine := &thing.Material{Name: "long-spined urchin", Colour: maths.RGB(.19, .073, .15), Satin: .32}
	test := &thing.Material{Name: "urchin test", Colour: maths.RGB(.24, .11, .19),
		Crinkle: &thing.Crinkle{Size: .014, Slope: .25, Seed: 8932}}
	sizes := [...]float64{.81, 1.13, 1.29, 1.45, 1.14}
	var algae []shelfGrowth
	var urchins []maths.Subspace
	for i, bank := range saltCoralBanks {
		seed := 3711 + uint64(19*i)
		for j := range bank.colonies {
			x := bank.x + bank.across*(noise.Hash2(seed, int64(j), 1)-.5)
			z := bank.z + bank.depth*(noise.Hash2(seed, int64(j), 2)-.5)
			root, err := shelfRoot(bed, shelfSite{x: x, z: z})
			if err != nil {
				return nil, err
			}
			// Cobbles and close-spaced colonies leave honest gaps for
			// sediment and very short surge algae.
			pick := (j + 2*i) % len(stocks)
			turn := maths.About(maths.Up, 2*math.Pi*noise.Hash2(seed, int64(j), 3))
			size := sizes[pick] * (.64 + .61*noise.Hash2(seed, int64(j), 4))
			root.Y -= .035
			placed := maths.NewSubspace(root, turn, size)
			for _, part := range stocks[pick] {
				part.Motion = thing.Still(part.At(0).Within(placed))
				world.Add(part)
			}
			if j%4 == 1 {
				algae = append(algae, shelfGrowth{shelfSite{x + .36, z - .26, .055 + .058*noise.Hash2(seed, int64(j), 6)}, "surge"})
			}
			if j%3 == 0 {
				urchins = append(urchins, maths.NewSubspace(root.Add(maths.V(.36, .07, .24)), turn,
					.77+.72*noise.Hash2(seed, int64(j), 7)))
			}
			for k := range 3 {
				shellRoot, err := shelfRoot(bed, shelfSite{x: x + .55 + .53*float64(k), z: z - .47})
				if err != nil {
					return nil, err
				}
				scale := .07 + .40*noise.Hash3(seed, int64(j), int64(k), 8)
				pose := maths.NewSubspace(shellRoot, turn, scale)
				world.Add(thing.Thing{Shape: shell, Material: debris, Motion: thing.Still(pose)})
			}
		}
	}
	if err := stageSaltBoneDebris(world, bed); err != nil {
		return nil, err
	}
	fronds, err := shelfPlantSites(bed, algae)
	if err != nil {
		return nil, err
	}
	body := shape.Sphere{Radius: .102}
	return func(at time.Duration) ([]thing.Thing, error) {
		parts, err := fronds(at)
		if err != nil {
			return nil, err
		}
		for i, base := range urchins {
			// Crawling is almost imperceptible, with a small rocking
			// motion as the spines shift weight.
			phase := .84*float64(i) + at.Seconds()*.52
			base.Origin = base.Origin.Add(maths.V(.027*math.Sin(phase), 0, .017*math.Cos(phase)))
			parts = append(parts, thing.Thing{Shape: urchin, Material: spine, Motion: thing.Still(base)})
			placed := maths.NewSubspace(maths.V(0, .083, 0), maths.Identity, 1).Within(base)
			parts = append(parts, thing.Thing{Shape: body, Material: test, Motion: thing.Still(placed)})
		}
		return parts, nil
	}, nil
}

// stageSaltBoneDebris places a weathered mosasaur skeleton remnant on the Salt seabed.
func stageSaltBoneDebris(world *thing.World, bed thing.Thing) error {
	root, err := shelfRoot(bed, shelfSite{x: 201.8, z: 263.35})
	if err != nil {
		return err
	}
	root.Y += .09
	turn := maths.Rotation(maths.Up, -.47).Then(maths.Rotation(maths.XAxis, .82))
	bones, err := manufacture.MosasaurSkin(manufacture.MosasaurSkinPose{Gape: .15},
		manufacture.MosasaurSkinOptions{Part: manufacture.MosasaurSkinBones}, maths.NewSubspace(root, turn, .31))
	if err != nil {
		return err
	}
	weathered := &thing.Material{Name: "storm-worn bone", Colour: maths.RGB(.52, .44, .32),
		Satin: .13, Crinkle: &thing.Crinkle{Size: .025, Slope: .34, Seed: 7128}}
	for _, bone := range bones {
		bone.Material = weathered
		world.Add(bone)
	}
	return nil
}
