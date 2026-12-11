package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// paneCrossings is the most faces of one pane a shadow ray is followed
// through: a sheet is crossed twice, in and out. Picked, with room for a
// pane bent or folded a few times; a ray that meets more faces of one
// pane than this goes on with what it carried to the last of them.
const paneCrossings = 8

// paneStep is how far past a face a shadow ray starts again to find the
// next, in world units: picked, a micron in a set's metres, far under a
// pane's few millimetres and far over a double's rounding across a room.
const paneStep = 1e-6

// whole is all of the light, in every colour.
var whole = maths.Grey(1)

// paned is whether a thing is a pane a shadow ray goes on through: a
// sheet that lets light through and is no metal, glass or paper. A pane
// that lets none through, or one of metal, shadows as any surface does.
func paned(placed *placedThing) bool {
	material := placed.thing.Material
	return material != nil && material.Pane && material.Through > 0 &&
		material.Metal == nil || material.Sheeted()
}

// passing is how much of each colour of a lamp's light reaches the start
// of a ray from far along it: none past a thing that casts a shadow, and
// through each pane the share that pane lets by. It walks the tree as
// blockedExcept does, and stops once nothing is left to pass.
func (seen *crowd) passing(ray maths.Ray, far float64) maths.Light {
	return seen.passingWithout(ray, far, nil)
}

// passingWithout is passing with one thing left out, as though it were
// not there: a sheet lit from behind asks its lamps past all but itself.
func (seen *crowd) passingWithout(ray maths.Ray, far float64,
	skip *thing.Thing) maths.Light {
	far = math.Min(far, nowhere)
	passed := whole
	for _, index := range seen.everywhere {
		passed = seen.dimmed(passed, index, ray, far, skip)
	}
	var stack [deepest]int
	top := seen.rooted(&stack)
	inverse := ray.Dir.Inverse()
	for top > 0 && passed != (maths.Light{}) {
		top--
		node := &seen.nodes[stack[top]]
		if !node.shadows || !node.box.Meets(ray, inverse, 0, far) {
			continue
		}
		if node.left == 0 {
			for _, index := range seen.order[node.from:node.to] {
				passed = seen.dimmed(passed, index, ray, far, skip)
			}
			continue
		}
		stack[top], stack[top+1] = node.right, node.left
		top += 2
	}
	return passed
}

// dimmed is what one thing lets by of what came to it: all of it past
// the thing left out, a clear thing or one the ray misses, a sheet's or a
// pane's share past it, and none past anything else the ray meets.
// Nothing comes past nothing.
func (seen *crowd) dimmed(passed maths.Light, index int, ray maths.Ray,
	far float64, skip *thing.Thing) maths.Light {
	placed := &seen.things[index]
	switch {
	case passed == (maths.Light{}) || placed.thing.Clear() ||
		placed.thing == skip:
		return passed
	case placed.thing.Material.Sheeted():
		return passed.Times(placed.sheetLets(ray, far))
	case paned(placed):
		return passed.Times(placed.lets(ray, far))
	case placed.touches(ray, 0, far):
		return maths.Light{}
	}
	return passed
}

// lets is the share of each colour a pane lets along a ray before far: at
// each face the ray crosses, faceLets; and from a face it goes in by to
// the next, what the pane's clear medium keeps of the light over the way
// it bends inside.
//
// The ray itself is not bent: a sheet's faces are parallel, so light
// leaves it as it came in, a little to one side. Light mirrored to and
// fro inside the sheet is not counted, a few thousandths of it in glass.
func (placed *placedThing) lets(ray maths.Ray, far float64) maths.Light {
	material := placed.thing.Material
	passed, near, entered, bent, inside := whole, 0.0, 0.0, 1.0, false
	for range paneCrossings {
		along, on, met := placed.reach(ray, near, far)
		if !met {
			return passed
		}
		if inside {
			passed = passed.Times(kept(material.ClearMedium,
				(along-entered)*bent))
		}
		cosine := placed.cosineAt(ray, along, on)
		passed = passed.Scale(faceLets(material, cosine))
		inside, entered, bent = !inside, along, slanted(cosine,
			material.Dense())
		near = along + paneStep
	}
	return passed
}

// cosineAt is the cosine between a ray and the normal of the face it
// meets along it, the normal turned against the ray as every hit's is.
func (placed *placedThing) cosineAt(ray maths.Ray, along float64,
	on landing) float64 {
	met := hit{thing: *placed, dist: along, on: on}
	point := ray.At.Add(ray.Dir.Scale(along))
	cosine := -met.normal(point, ray.Dir).Dot(ray.Dir)
	return math.Min(1, math.Max(0, cosine))
}

// faceLets is the share of light one face of a pane lets through at a
// cosine to its normal: what Fresnel does not mirror, for the pane's
// index against the air, times Through. A face light leaves by lets as
// much as the face it came in by: a sheet's two faces are reciprocal.
func faceLets(material *thing.Material, cosine float64) float64 {
	mirrored := material.SplitsBetween(cosine, material.Dense())
	return (1 - mirrored) * math.Min(material.Through, 1)
}

// slanted is the length of the way light takes through a sheet over that
// of a straight line through it at the same cosine to its faces: light
// bent toward the normal by Snell's law crosses nearer square, so less.
// inner is the cosine inside; light square to the faces, or a sheet of
// an index not over the air's, is not shortened.
func slanted(cosine, index float64) float64 {
	inner := math.Sqrt(math.Max(0, 1-(1-cosine*cosine)/(index*index)))
	if !(inner > cosine) {
		return 1
	}
	return cosine / inner
}

// kept is what a clear medium lets by of each colour over a length of
// world units in it, by Beer and Lambert's law. A pane with no medium
// keeps all of it.
func kept(medium *thing.ClearMedium, length float64) maths.Light {
	if !medium.Defined() {
		return whole
	}
	metres := length * medium.MetresPerUnit()
	extinction := medium.Extinction()
	return maths.RGB(beerClear(extinction.R, metres),
		beerClear(extinction.G, metres), beerClear(extinction.B, metres))
}
