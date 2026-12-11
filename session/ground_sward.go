package session

// A surface of a terrain's cover may grow a sward: blades stood on the
// drawn ground within the sward's reach of the set's camera, where the
// camera may see them or their shadows, thinning where the surface does.
// Past the reach the cover's own colour, mottle and relief carry it.

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/plants/grasses"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

// the numbers a sward is stood by
const (
	// swardShade is how far, metres, outside the camera's view a tuft is
	// still stood whatever the sun, for a lamp's or the sky's shadows.
	// Picked: a tall tussock's height and more.
	swardShade = 1
	// swardAbove is how far above the ground's highest point a ray is
	// dropped from to find the ground under a place, metres. Defined: any
	// height above the ground finds it.
	swardAbove = 1
	// swardLevel is the least a camera's way may run level, as a share of
	// it, for its view to have a bearing; a camera looking nearer straight
	// up or down sees about it all round. Picked.
	swardLevel = 1e-6
)

// swardDrop is the way a ray is dropped onto the ground: straight down.
var swardDrop = maths.V(0, -1, 0)

// swardGround is the drawn ground a sward stands on: the ground's meshes,
// the cover that says how much of it is the sward's surface, which
// surface that is, what the camera sees, and a height over all of it.
type swardGround struct {
	surfaces []*mesh.Mesh
	cover    texture.Cover
	surface  int
	seen     swardSight
	top      float64
}

// swardSight is the camera's view as a sward is culled by it, by bearing
// alone: where the camera stands, its level way ahead and to the side,
// the tangent of the widest level half-angle its view's corners make,
// whether its view reaches all round, the reach of a tuft's shadow, and
// how many places along it are asked.
type swardSight struct {
	eye, ahead, side maths.Vec
	spread           float64
	everywhere       bool
	shadow           maths.Vec
	steps            int
}

// compile-time check that a sward stands on the drawn ground.
var _ grasses.Ground = swardGround{}

// Under is the drawn ground under a place: the highest point a ray
// dropped there meets, and the ground's normal there, turned up.
func (ground swardGround) Under(x, z float64) (maths.Vec, maths.Vec,
	bool) {
	ray := maths.NewRay(maths.V(x, ground.top, z), swardDrop)
	nearest, normal, found := math.Inf(1), maths.Vec{}, false
	for _, surface := range ground.surfaces {
		if met, hit := surface.Meet(ray, 0, nearest); hit {
			nearest, normal, found = met.Along(), surface.NormalAt(met), true
		}
	}
	if normal.Y < 0 {
		normal = normal.Scale(-1)
	}
	return ray.Point(nearest), normal.Unit(), found
}

// Share is how much of the ground at a point is the sward's surface.
func (ground swardGround) Share(point, normal maths.Vec) float64 {
	return ground.cover.Share(ground.surface, point, normal)
}

// Seen is whether the camera may see a place, or a place along the
// shadow a tuft standing there casts.
func (ground swardGround) Seen(x, z float64) bool {
	return ground.seen.sees(x, z)
}

// sees is whether the view takes in a place by its bearing, or a place
// along the shadow a tuft standing there casts.
func (sight swardSight) sees(x, z float64) bool {
	if sight.everywhere || sight.wedge(x, z) {
		return true
	}
	for step := 1; step <= sight.steps; step++ {
		along := sight.shadow.Scale(float64(step) / float64(sight.steps))
		if sight.wedge(x+along.X, z+along.Z) {
			return true
		}
	}
	return false
}

// wedge is whether a place lies in the view's level wedge, widened by
// swardShade on every side.
func (sight swardSight) wedge(x, z float64) bool {
	way := maths.V(x-sight.eye.X, 0, z-sight.eye.Z)
	ahead := way.Dot(sight.ahead)
	return ahead >= -swardShade &&
		math.Abs(way.Dot(sight.side)) <= max(ahead, 0)*sight.spread+swardShade
}

// swardSightOf is an eye's view as a sward is culled by it, with the
// level reach of a tuft's shadow.
func swardSightOf(eye strategies.Eye, shadow maths.Vec) swardSight {
	axes := eye.Place.Orientation
	forward := axes.Z.Neg()
	made := swardSight{eye: eye.Place.Origin, shadow: shadow}
	level := maths.V(forward.X, 0, forward.Z)
	if level.Len() < swardLevel {
		made.everywhere = true
		return made
	}
	made.ahead = level.Unit()
	made.side = maths.YAxis.Cross(made.ahead)
	across := math.Tan(eye.Wide / 2)
	down := across * float64(eye.Down) / float64(eye.Across)
	for _, corner := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		way := forward.Add(axes.X.Scale(corner[0] * across)).
			Add(axes.Y.Scale(corner[1] * down))
		along := way.Dot(made.ahead)
		if along <= 0 {
			made.everywhere = true
			return made
		}
		made.spread = max(made.spread, math.Abs(way.Dot(made.side))/along)
	}
	made.steps = shadowSteps(shadow.Len(), made.spread)
	return made
}

// shadowSteps is how many places along a shadow of a length are asked, so
// a shadow that crosses the view itself cannot pass between two of them:
// half a step round any place of the view lies inside the wedge widened
// by swardShade, when a step is swardShade over one and the spread.
func shadowSteps(length, spread float64) int {
	return int(math.Ceil(length * (1 + spread) / swardShade))
}

// swardShadow is the level reach of the shadow the sward's tallest blade
// casts under the set's sun: away from the sun, as long as the blade's
// height over the tangent of the sun's altitude, and no longer than the
// sward's reach. A set with no sun up casts none.
func swardShadow(read set.Set, sward grasses.Sward) maths.Vec {
	return shadowOf(read, sward.Tallest(), sward.Near)
}

// shadowOf is the level reach of the shadow a thing of a height casts
// under the set's sun: away from the sun, as long as the height over the
// tangent of the sun's altitude, and no longer than a reach. A set with
// no sun up casts none.
func shadowOf(read set.Set, tall, reach float64) maths.Vec {
	sun, lit := read.Sunlit()
	azimuth, altitude := sun.Where()
	if !lit || altitude <= 0 {
		return maths.Vec{}
	}
	toward := skyward(azimuth, altitude)
	away := maths.V(-toward.X, 0, -toward.Z)
	if away.Len() < swardLevel {
		return maths.Vec{}
	}
	length := min(tall/math.Tan(altitude*maths.Degree), reach)
	return away.Unit().Scale(length)
}

// swards stands the sward of each surface of the terrain's cover that
// says one, about the set's camera. A cover with none asks nothing.
func (stage *staging) swards(ground set.Terrain) error {
	level, layers, covered := ground.Cover()
	if !covered || !slices.ContainsFunc(layers, swardSaid) {
		return nil
	}
	eye, err := stage.seen()
	if err != nil {
		return fmt.Errorf("a sward: %w", err)
	}
	west, north, _, _, _ := ground.Window()
	under := swardGround{surfaces: stage.grounds,
		cover: coveredGround(level, stage.lowest, layers,
			maths.V(west, 0, -north)),
		top: stage.groundExtent.Max.Y + swardAbove}
	for index, layer := range layers {
		if said, grows := layer.Sward(); grows {
			sward := swardOf(said)
			under.surface = index
			under.seen = swardSightOf(eye,
				swardShadow(stage.recipes, sward))
			err := stage.sward(layer, sward, under, eye.Place.Origin)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// handedLook is what the ground is made of, as groundLook says, with each
// surface that grows a sward handing its grass from blades to its mottle
// across the band where the sward thins about the set's camera.
func (stage *staging) handedLook(ground set.Terrain) (*thing.Material,
	error) {
	look := groundLook(ground, stage.lowest)
	_, layers, _ := ground.Cover()
	if !slices.ContainsFunc(layers, swardSaid) {
		return look, nil
	}
	eye, err := stage.seen()
	if err != nil {
		return nil, fmt.Errorf("a sward: %w", err)
	}
	cover := look.Texture.(texture.Cover)
	for index, layer := range layers {
		if said, grows := layer.Sward(); grows {
			from, until := swardOf(said).Thinning()
			cover = cover.WithHandOff(index, eye.Place.Origin, from, until)
		}
	}
	look.Texture = cover
	if look.Finish != nil {
		look.Finish = cover
	}
	return look, nil
}

// swardSaid is whether a surface says a sward.
func swardSaid(layer set.CoverLayer) bool {
	_, said := layer.Sward()
	return said
}

// sward stands one surface's sward and adds its blades to the world, a
// thing of each colour, and says in the draw's notes what stood.
func (stage *staging) sward(layer set.CoverLayer, sward grasses.Sward,
	under swardGround, eye maths.Vec) error {
	laid, err := grasses.Lay(sward, under, eye)
	if err != nil {
		return fmt.Errorf("the sward on %s: %w", layer.Name(), err)
	}
	colours := append(slices.Clone(sward.Colours), sward.Straw)
	for slot, group := range laid.Groups {
		if group == nil {
			continue
		}
		name := fmt.Sprintf("%s sward, blades of colour %d", layer.Name(),
			slot+1)
		stage.world.Add(thing.Thing{Shape: group, Material: &thing.Material{
			Name: name, Source: layer.Source(), Colour: colours[slot]}})
	}
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: fmt.Sprintf("the sward on the %s: %d tufts of %d blades "+
			"within %g m of the camera", layer.Name(), laid.Tufts(),
			laid.Blades(), sward.Near)})
	return nil
}

// swardOf is a set's sward as the grasses make it.
func swardOf(said set.CoverSward) grasses.Sward {
	colours := make([]maths.Light, 0, len(said.Colours))
	for _, colour := range said.Colours {
		colours = append(colours, maths.RGB(colour[0], colour[1], colour[2]))
	}
	return grasses.Sward{Height: said.Height, Spread: said.Spread,
		Width: said.Width, Density: said.Density, Bend: said.Bend,
		Colours: colours, Dry: said.Dry,
		Straw:    maths.RGB(said.Straw[0], said.Straw[1], said.Straw[2]),
		Tussocks: said.Tussocks, TussockHeight: said.TussockHeight,
		Near: said.Near, Seed: said.Seed}
}
