package session

// A terrain may grow plants over its ground: kinds of plant laid in the
// cells of an outline on one surface of its cover, each as often as it
// takes to the ground there, and stands of the set's plant recipes along
// hedges and in clumps, each plant a shared mesh, clear of the strew's
// clearings and the terraces as well as the plants' own.

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/cover"
	"github.com/slayer-engine/manufactory/manufacture/plants/grasses"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// the numbers a plant cover's looks are made by
const (
	// kindVariants is how many clumps of each kind are made, near and far.
	// Picked: enough that no repeat reads across a slope.
	kindVariants = 6
	// standVariants is how many plants of each stand's recipe are made.
	// Picked: a hedge of a few plants repeated reads as planted.
	standVariants = 3
	// farThinning is how many times fewer and wider a far clump's blades
	// are. Picked: a clump past the near is a few pixels, and covers as
	// much of them.
	farThinning = 4
	// clumpHeight is how tall a clump is made, metres. Defined: the
	// grasses make a clump a metre tall.
	clumpHeight = 1
	// plantShadow is the longest shadow, metres, a plant outside the view
	// is laid for. Picked: a tussock's at a low sun, cut short.
	plantShadow = 20
	// standDetail is the detail a stand's plant is made at. Picked: the
	// finest, so its stems are cut twelve sides round and do not facet at
	// a hedge's side; each plant's parts are shared, so it costs once.
	standDetail = "demo"
	// notChosen is what plantsChosen says where scrooge made no cut.
	// Defined: no count.
	notChosen = -1
)

// standMade is a stand's recipe as made: its looks, the material of each
// of their colours, and how many parts and faces all its looks place.
type standMade struct {
	looks        []cover.Look
	materials    []*thing.Material
	parts, faces int
}

// plantCover lays the terrain's plants about the set's camera and adds
// them to the world, a thing of each colour of each kind and stand. A
// terrain that grows none asks nothing.
func (stage *staging) plantCover(ground set.Terrain) error {
	said, grows := ground.Plants()
	if !grows {
		return nil
	}
	eye, err := stage.seen()
	if err != nil {
		return fmt.Errorf("the plants: %w", err)
	}
	under, err := stage.plantGround(ground, said, eye)
	if err != nil {
		return err
	}
	looks, stands, err := stage.plantLooks(said)
	if err != nil {
		return fmt.Errorf("the plants: %w", err)
	}
	laying := said.Laying(stage.west, stage.north)
	laying.Clear = append(laying.Clear, stage.groundClearings(ground)...)
	laid, err := cover.Place(laying, looks, under, eye.Place.Origin)
	if err != nil {
		return fmt.Errorf("the plants: %w", err)
	}
	tree := cover.NewHierarchy(&laid, looks)
	opened := plantsChosen(tree, eye, stage.given.scrooge)
	if err := laid.Group(looks); err != nil {
		return fmt.Errorf("the plants: %w", err)
	}
	stage.plantThings(said, stands, laid, opened)
	stage.patchesNoted(tree, ground, said)
	return nil
}

// plantsChosen is, where scrooge is asked for, how many plants its cut
// of the cover's patches opened at a pixel's footprint from the camera,
// each other plant drawn from its far look; the cover's own near
// otherwise, and minus one to say so.
func plantsChosen(tree cover.Hierarchy, eye strategies.Eye, asked bool) int {
	if !asked {
		return notChosen
	}
	from := eye.Place.Origin
	pixel := scrooge.Pixel([3]float64{from.X, from.Y, from.Z}, eye.Wide,
		eye.Across)
	return tree.Choose(pixel)
}

// patchesNoted says in the draw's notes what the cover's leaf patches come
// to as scrooge takes them: how many, the mean share of its ground a patch
// blocks and the fullest's, and the mean colour of what they block,
// beside the painted surface they grow on.
func (stage *staging) patchesNoted(tree cover.Hierarchy, ground set.Terrain,
	said set.Plants) {
	count, mean, colour, fullest := tree.Patches()
	_, layers, _ := ground.Cover()
	painted := maths.Light{}
	for _, layer := range layers {
		if layer.Name() == said.On {
			painted = surfaceLight(layer)
		}
	}
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: fmt.Sprintf("the plants' patches: %d of %g m, blocking %.3f "+
			"of their ground on average and %.3f at the fullest, in %.3f "+
			"%.3f %.3f, over the painted %s's %.3f %.3f %.3f", count,
			float64(cover.PatchWidth), mean, fullest, colour.R, colour.G,
			colour.B, said.On, painted.R, painted.G, painted.B)})
}

// plantGround is the drawn ground the plants grow on: the surface of the
// cover they say, culled by the camera's view and their shadows.
func (stage *staging) plantGround(ground set.Terrain, said set.Plants,
	eye strategies.Eye) (swardGround, error) {
	level, layers, covered := ground.Cover()
	index := slices.IndexFunc(layers, func(layer set.CoverLayer) bool {
		return layer.Name() == said.On
	})
	if !covered || index < 0 {
		return swardGround{}, fmt.Errorf("the plants grow on %q, a "+
			"surface the terrain's cover does not have", said.On)
	}
	tallest := 0.0
	for _, kind := range said.Kinds {
		tallest = max(tallest, kind.Most)
	}
	west, north, _, _, _ := ground.Window()
	return swardGround{surfaces: stage.grounds,
		cover: coveredGround(level, stage.lowest, layers,
			maths.V(west, 0, -north)),
		surface: index, top: stage.groundExtent.Max.Y + swardAbove,
		seen: swardSightOf(eye, shadowOf(stage.recipes, tallest,
			plantShadow))}, nil
}

// groundClearings is the strew's clearings and the terraces' outlines, in
// the scene's metres: no plant stands on a tread, a wall or a walk.
func (stage *staging) groundClearings(ground set.Terrain) [][][2]float64 {
	var made [][][2]float64
	if said, strews := ground.Strew(); strews {
		made = append(made, said.Laying(stage.west, stage.north).Clear...)
	}
	for _, flight := range ground.Terraces() {
		outline := make([][2]float64, len(flight.Outline))
		for at, corner := range flight.Outline {
			outline[at] = [2]float64{corner[0] - stage.west,
				stage.north - corner[1]}
		}
		made = append(made, outline)
	}
	return made
}

// plantLooks is the looks the plants lay: each kind's clumps near and far,
// and each stand's recipe made, once a recipe.
func (stage *staging) plantLooks(said set.Plants) (cover.Looks,
	[]standMade, error) {
	looks := cover.Looks{}
	for index, kind := range said.Kinds {
		near, far, err := kindLooks(kind, said.Seed+uint64(index))
		if err != nil {
			return cover.Looks{}, nil, fmt.Errorf("the kind %s: %w",
				kind.Name, err)
		}
		looks.Near, looks.Far = append(looks.Near, near),
			append(looks.Far, far)
	}
	made := map[string]standMade{}
	stands := make([]standMade, 0, len(said.Stands))
	for _, stand := range said.Stands {
		one, known := made[stand.Recipe]
		if !known {
			var err error
			if one, err = stage.standLooks(stand.Recipe); err != nil {
				return cover.Looks{}, nil, fmt.Errorf("the stand %s: %w",
					stand.Name, err)
			}
			made[stand.Recipe] = one
		}
		looks.Stands = append(looks.Stands, one.looks)
		stands = append(stands, one)
	}
	return looks, stands, nil
}

// kindLooks is a kind's clumps, made a metre tall from a seed: whole for
// near the camera, and thinned for far from it.
func kindLooks(kind set.PlantKind, seed uint64) ([]cover.Look,
	[]cover.Look, error) {
	clump := grasses.Clump{Blades: kind.Blades, Width: kind.Width,
		Foot: kind.Foot, Lean: kind.Lean, Bend: kind.Bend,
		Colours: len(kind.Colours), Dry: kind.DryShare, Seed: seed}
	colours := make([]maths.Light, 0, len(kind.Colours)+1)
	for _, each := range append(slices.Clone(kind.Colours), kind.Straw) {
		colours = append(colours, maths.RGB(each[0], each[1], each[2]))
	}
	var near, far []cover.Look
	for variant := range kindVariants {
		whole, err := clump.Skins(variant, 1)
		if err != nil {
			return nil, nil, err
		}
		thinned, err := clump.Skins(variant, farThinning)
		if err != nil {
			return nil, nil, err
		}
		near = append(near, cover.Whole(whole, colours, clumpHeight,
			kind.Foot))
		far = append(far, cover.Whole(thinned, colours, clumpHeight,
			kind.Foot))
	}
	return near, far, nil
}

// standLooks is a recipe's plants made for a stand, each of its seeds a
// look: its parts as the recipe makes them, each a shared mesh placed in
// the plant and never copied, its colours named by their materials, in
// one order for all of them.
func (stage *staging) standLooks(name string) (standMade, error) {
	recipe, found := stage.recipes.Recipe(name)
	if !found {
		return standMade{}, fmt.Errorf("the set has no recipe %q", name)
	}
	row, err := recipe.Construction()
	if err != nil {
		return standMade{}, err
	}
	var plants []map[string][]shape.MeshMember
	var heights []float64
	materials := map[string]*thing.Material{}
	for variant := range standVariants {
		made, err := manufacture.MakeWithComplexity(*row,
			manufacture.Sow(uint64(variant)+1), standDetail)
		if err != nil {
			return standMade{}, err
		}
		things, err := made.Things(maths.Local())
		if err != nil {
			return standMade{}, err
		}
		parts, err := partsOf(things, materials)
		if err != nil {
			return standMade{}, fmt.Errorf("the recipe %s: %w", name, err)
		}
		plants = append(plants, parts)
		heights = append(heights, made.Bounds().Max.Y)
	}
	return lookedAs(plants, heights, materials), nil
}

// lookedAs is a stand's looks from its plants' parts by material name,
// each colour in the names' order, and their materials so ordered.
func lookedAs(plants []map[string][]shape.MeshMember, heights []float64,
	materials map[string]*thing.Material) standMade {
	names := make([]string, 0, len(materials))
	for name := range materials {
		names = append(names, name)
	}
	slices.Sort(names)
	made := standMade{}
	for _, name := range names {
		made.materials = append(made.materials, materials[name])
	}
	for index, plant := range plants {
		look := cover.Look{Parts: make([][]shape.MeshMember, len(names)),
			Colours: make([]maths.Light, len(names)), Height: heights[index]}
		for slot, name := range names {
			look.Parts[slot] = plant[name]
			look.Colours[slot] = materials[name].Colour
			made.parts += len(plant[name])
			made.faces += partFaces(plant[name])
		}
		made.looks = append(made.looks, look)
	}
	return made
}

// partsOf is a plant's things as their parts by material name: a group's
// members, each placed where the thing stands, and a mesh whole, each its
// own shared mesh; the materials met are kept by name.
func partsOf(things []thing.Thing,
	materials map[string]*thing.Material) (map[string][]shape.MeshMember,
	error) {
	parts := map[string][]shape.MeshMember{}
	for _, each := range things {
		place, name := each.At(0), each.Material.Name
		materials[name] = each.Material
		switch made := each.Shape.(type) {
		case *shape.MeshGroup:
			for index := range made.MemberCount() {
				member := made.Member(index)
				parts[name] = append(parts[name], shape.MeshMember{
					Mesh: member.Mesh, Space: member.Space.Within(place)})
			}
		case *mesh.Mesh, *shape.Mesh:
			parts[name] = append(parts[name],
				shape.MeshMember{Mesh: made, Space: place})
		default:
			return nil, fmt.Errorf("a plant of a stand is made of a %T, "+
				"not of meshes", each.Shape)
		}
	}
	return parts, nil
}

// partFaces is how many faces parts place, every part's mesh's.
func partFaces(parts []shape.MeshMember) int {
	total := 0
	for _, part := range parts {
		switch made := part.Mesh.(type) {
		case *mesh.Mesh:
			total += made.FaceCount()
		case *shape.Mesh:
			total += len(made.Faces)
		}
	}
	return total
}

// plantThings adds the laid plants to the world, a thing of each colour
// of each kind and stand, and says in the draw's notes how many stand.
func (stage *staging) plantThings(said set.Plants, stands []standMade,
	laid cover.Laid, opened int) {
	for index, groups := range laid.Kinds {
		kind := said.Kinds[index]
		colours := append(slices.Clone(kind.Colours), kind.Straw)
		for slot, group := range groups {
			if group != nil {
				colour := colours[slot]
				stage.world.Add(thing.Thing{Shape: group,
					Material: &thing.Material{Name: fmt.Sprintf("%s, blades "+
						"of colour %d", kind.Name, slot+1), Source: kind.Source,
						Colour: maths.RGB(colour[0], colour[1], colour[2])}})
			}
		}
	}
	for index, groups := range laid.Stands {
		for slot, group := range groups {
			if group != nil {
				material := *stands[index].materials[slot]
				material.Name = said.Stands[index].Name + ", " + material.Name
				stage.world.Add(thing.Thing{Shape: group, Material: &material})
			}
		}
	}
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: plantsNote(said, stands, laid, opened)})
}

// plantsNote is what the draw's notes say of the plants: how many stand,
// of each kind and each stand, how many drawn thinned, and the most; and
// for each stand, the parts and faces its looks place, shared.
func plantsNote(said set.Plants, made []standMade, laid cover.Laid,
	opened int) string {
	kinds := make([]int, len(said.Kinds))
	stands := make([]int, len(said.Stands))
	for _, plant := range laid.Plants() {
		if plant.Kind >= 0 {
			kinds[plant.Kind]++
		} else {
			stands[plant.Stand]++
		}
	}
	note := fmt.Sprintf("the plants: %d about the camera, %d of them "+
		"thinned past %g m, under the most, %d, and the set's bound, %.0f;",
		laid.Count(), laid.Far(), said.Near, cover.MostPlants,
		math.Ceil(said.Laying(0, 0).Plants()))
	if opened != notChosen {
		note += fmt.Sprintf(" scrooge opened %d at a pixel's footprint, "+
			"the rest drawn thinned in place of their patches' aggregates;",
			opened)
	}
	for index, kind := range said.Kinds {
		note += fmt.Sprintf(" %s %d,", kind.Name, kinds[index])
	}
	for index, stand := range said.Stands {
		note += fmt.Sprintf(" %s %d (its %d looks place %d parts of %d "+
			"faces),", stand.Name, stands[index], len(made[index].looks),
			made[index].parts, made[index].faces)
	}
	return note
}
