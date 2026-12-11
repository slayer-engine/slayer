package named

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

type rapReviewRock struct {
	x, z, length, lift, bearing float64
	form                        int
}

// The chase leaves the sand between Z=256 and Z=260 open. Bank edges
// move through the wide shot at different speeds as the camera advances.
var rapReviewChaseRocks = []rapReviewRock{
	{190.9, 263.9, 6.1, -.08, .43, 0}, {190.5, 264.2, 4.6, .57, .26, 1},
	{194.1, 264.75, 2.7, -.03, .60, 1}, {195.0, 265.15, 1.05, .10, -.36, 2},
	{198.1, 268.3, 3.0, -.10, -.20, 0}, {199.0, 268.8, 1.70, .18, .40, 2},
	{207.0, 263.6, 4.6, -.12, -.16, 0}, {208.9, 263.9, 4.4, .49, -.22, 1},
	{211.85, 265.0, 6.1, -.20, -.55, 0}, {212.7, 264.8, 4.65, .57, -.42, 1},
	{214.4, 266.0, 2.8, .14, .35, 2}, {206.4, 264.85, 1.20, .03, .32, 2},
}

var rapReviewChasePlants = []shelfGrowth{
	{shelfSite{190.9, 265.2, .45}, "moderate"},
	{shelfSite{195.85, 267.1, .50}, "moderate"},
	{shelfSite{201.5, 269.1, .33}, "surge"},
	{shelfSite{208.75, 266.0, .43}, "moderate"},
	{shelfSite{213.9, 266.7, .54}, "moderate"},
}

// The reverse sees the pale sand between two submerged shelves. Short
// plants on the rock toes keep the water above them clear for the arms.
var rapReviewChorusRocks = []rapReviewRock{
	{194.65, 240.2, 5.1, -.16, -.36, 0}, {193.9, 241.05, 4.05, .41, -.31, 1},
	{192.75, 241.45, 2.75, .82, -.31, 0}, {195.8, 241.0, 1.28, .03, -.20, 2},
	{206.65, 240.3, 5.4, -.10, .56, 0}, {207.65, 241.0, 4.7, .49, .49, 1},
	{208.7, 241.9, 2.70, .93, .42, 0}, {204.95, 241.25, 1.04, .04, .66, 2},
	{191.65, 247.75, 3.65, .04, -.21, 1}, {210.15, 249.2, 4.85, -.12, .53, 0},
	{196.35, 238.75, 1.05, .01, .15, 2}, {205.35, 238.55, .77, .05, -.52, 2},
}

var rapReviewChorusPlants = []shelfGrowth{
	{shelfSite{193.9, 240.35, .15}, "moderate"},
	{shelfSite{207.6, 240.65, .14}, "moderate"},
	{shelfSite{192.25, 247.85, .22}, "moderate"},
	{shelfSite{210.05, 248.1, .20}, "surge"},
}

// stageRapReviewSet adds two low-cost banks of native rock geometry and
// returns the shelf's normal animated kelp mover for the requested view.
func stageRapReviewSet(world *thing.World, bed thing.Thing, view string) (shelfMover, error) {
	var rocks []rapReviewRock
	var plants []shelfGrowth
	switch view {
	case "chase":
		rocks, plants = rapReviewChaseRocks, rapReviewChasePlants
	case "chorus":
		rocks, plants = rapReviewChorusRocks, rapReviewChorusPlants
	default:
		return nil, fmt.Errorf("rap review set: unknown view %q", view)
	}
	stand, err := shelfPlantSites(bed, plants)
	if err != nil {
		return nil, err
	}
	forms := [...]struct{ breadth, height, worn float64 }{
		{.70, .31, .34}, {.77, .45, .50}, {.64, .69, .62},
	}
	materials := [...]*thing.Material{
		{Name: "wet basalt shelf", Colour: maths.RGB(.135, .145, .135), Satin: .25},
		{Name: "weathered basalt face", Colour: maths.RGB(.19, .183, .154), Satin: .20},
		{Name: "basalt rubble", Colour: maths.RGB(.23, .20, .157), Satin: .17},
	}
	staging := make([]thing.Thing, 0, len(rocks))
	for index, form := range forms {
		mesh, err := manufacture.Stone(form.breadth, form.height, form.worn, 7420+uint64(index)*47, 12)
		if err != nil {
			return nil, err
		}
		for _, rock := range rocks {
			if rock.form != index {
				continue
			}
			root, err := shelfRoot(bed, shelfSite{x: rock.x, z: rock.z})
			if err != nil {
				return nil, err
			}
			root.Y += rock.lift
			pose := maths.NewSubspace(root, maths.About(maths.Up, rock.bearing), rock.length)
			staging = append(staging, thing.Thing{Shape: mesh, Material: materials[index], Motion: thing.Still(pose)})
		}
	}
	for _, rock := range staging {
		world.Add(rock)
	}
	return stand, nil
}
