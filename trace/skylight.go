package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// skyLooks is how many ways round a point of a surface the sky's light
// is gathered from: picked for time. the gpu's kernel gathers from the
// same ways, still, where the tracer turns them for each ray (skyTurn).
const skyLooks = 16

// goldenTurn is the golden angle, the turn between one look and the next:
// a full turn times the golden ratio less one, so no two looks line up.
var goldenTurn = math.Pi * (3 - math.Sqrt(5))

// fullTurn is a whole turn, in radians.
const fullTurn = 2 * math.Pi

// skyTurn is how far a point's looks at the sky are moved from their
// still places: along is where in its own ring of the disc each look
// stands, as a share of the ring from its inner edge, and round is the
// share of a whole turn they are all turned by.
//
// each look stays in its own ring, so the looks still share the disc
// evenly, and over many turns every way is taken as often as the cosine
// says: the mean is kept, and a window's sixteen hard copies on a floor
// blur into one soft patch as pixels, each turned its own way, sit side
// by side and as a pixel's rays take their parts of each look.
type skyTurn struct{ along, round float64 }

// stillTurn is the looks in their old places, each in the middle of its
// ring and none turned: what every point took before 2026-12-02, what
// the gpu takes, and what a look with no pixel of its own takes.
var stillTurn = skyTurn{along: 0.5}

// turnOf is the turn of a seed: two shares from nought up to under one,
// each a PCG hash of the seed cut to its top bits, as MarchShift makes
// its share. A seed gives the same turn every time, so a picture is
// drawn the same every time.
func turnOf(seed uint32) skyTurn {
	along := pcgHash(seed)
	round := pcgHash(along ^ seed)
	return skyTurn{along: hashShare(along), round: hashShare(round)}
}

// hashShare is a hash's top bits as a share from nought up to under one.
func hashShare(word uint32) float64 {
	return float64(word>>shiftTop) / shiftScale
}

// gathering is how a point gathers the sky's light: how its looks are
// turned, how many it takes, and which part of every look, of parts.
//
// the rays of one pixel of the finished picture share a turn and each
// takes its own part: together they take looks times parts looks, each
// in its own ring, along one golden spiral turned by the pixel's seed.
// so open ground, whose sky changes smoothly, is as even from pixel to
// pixel as so many looks make it, and is not left as noisy as one ray's
// sixteen would leave it.
//
// from is the look whose point gathers, where light off the surfaces
// round the point is gathered too (bounce.go): nil gathers the sky alone.
type gathering struct {
	turn        skyTurn
	looks       int
	part, parts int
	from        *look
}

// stillGathering is the sixteen still looks, for a point with no look of
// its own, which a subsurface's vertices are.
var stillGathering = gathering{turn: stillTurn, looks: skyLooks,
	parts: wholeLook}

// wholeLook is the parts of a look taken by one ray alone: one, defined.
const wholeLook = 1

// gatheringOf is how the point a look lands on gathers its light: turned
// by its pixel's seed, by its own part, where it has a pixel of its own,
// and the still looks where it has none; and off the surfaces round it
// too while the look has a bounce left (bouncing).
func (scene *staged) gatheringOf(seen look) gathering {
	how := stillGathering
	if seen.shifted && seen.parts >= wholeLook {
		how = gathering{turn: turnOf(seen.seed), looks: skyLooks,
			part: seen.part, parts: seen.parts}
	}
	return scene.bouncing(how, seen)
}

// place is where the gathering's look of an index stands in the spiral
// of looks times parts its pixel's rays take together.
func (how gathering) place(look int) int {
	return look*how.parts + how.part
}

// way is the gathering's look of an index, in a surface's own frame, z
// out along its normal: the look's part is one look of a spiral of
// looks times parts, on the disc under the half of the sky the surface
// sees, in its own ring of an equal share of the disc, turned golden
// from the one before, then lifted onto the half sphere above.
//
// lifted so, the looks fall as the cosine to the normal falls, which is
// how a matte surface weighs the light landing on it (malley's method).
func (how gathering) way(look int) maths.Vec {
	place := how.place(look)
	share := (float64(place) + how.turn.along) /
		float64(how.looks*how.parts)
	out := math.Sqrt(share)
	// the way round from the one before, a golden turn on
	angle := goldenTurn*float64(place) + fullTurn*how.turn.round
	return maths.V(out*math.Cos(angle), out*math.Sin(angle),
		math.Sqrt(1-share))
}

// skyWays is the still looks, as every point took them before they
// were turned, and as thin tissue still takes them.
var skyWays = func() [skyLooks]maths.Vec {
	var ways [skyLooks]maths.Vec
	for look := range skyLooks {
		ways[look] = stillGathering.way(look)
	}
	return ways
}()

// across is two ways at right angles to a normal and to each other, so a
// surface's own frame can be built round it without a division by zero
// anywhere: duff and others' basis (journal of computer graphics techniques,
// 2017).
func across(normal maths.Vec) (first, second maths.Vec) {
	sign := math.Copysign(1, normal.Z)
	a := -1 / (sign + normal.Z)
	b := normal.X * normal.Y * a
	first = maths.V(1+sign*normal.X*normal.X*a, sign*b, -sign*normal.X)
	second = maths.V(b, sign+normal.Y*normal.Y*a, -normal.Y)
	return first, second
}

// skylight is skylightBy the sixteen still looks.
func (scene *staged) skylight(point, normal maths.Vec,
	colour maths.Light) maths.Light {
	return scene.skylightBy(point, normal, colour, stillGathering)
}

// skylightBy is what the sky lights a matte point of a surface with: its
// colour times the mean of the light arriving along each look, gathered
// as how says: the sky's, dimmed by whatever stands in the way, and
// where how bounces, the light of the surface that stands there.
//
// the looks fall as the cosine to the normal, so their mean is the
// irradiance over pi, the radiance a matte surface of that colour sends
// back. a white surface under a sky of one radiance everywhere is that
// radiance.
func (scene *staged) skylightBy(point, normal maths.Vec,
	colour maths.Light, how gathering) maths.Light {
	if colour == (maths.Light{}) || scene.lighting == nil && how.from == nil {
		return maths.Light{}
	}
	first, second := across(normal)
	from := scene.lifted(point, normal)
	var sum maths.Light
	for look := range how.looks {
		way := how.way(look)
		way = first.Scale(way.X).Add(second.Scale(way.Y)).
			Add(normal.Scale(way.Z))
		sum = sum.Add(scene.arriving(from, way, how, look))
	}
	return colour.Times(sum.Scale(1.0 / float64(how.looks)))
}

// arriving is the light that comes to a point from along way: where the
// gathering bounces and a surface stands in the way, the light that
// surface sends back (bouncedOff); otherwise the sky's, dimmed by
// whatever stands in the way.
func (scene *staged) arriving(from, way maths.Vec, how gathering,
	look int) maths.Light {
	if how.from == nil {
		return scene.skyAlong(from, way)
	}
	met, found := scene.crowd.blocker(maths.Ray{At: from, Dir: way})
	if found {
		return scene.bouncedOff(from, way, met, how, look)
	}
	if scene.lighting == nil {
		return maths.Light{}
	}
	// nothing that casts a shadow is in the way, so with no pane only
	// the volumes can dim it
	reached := scene.volumeTransmission(from, way, math.Inf(1))
	if scene.crowd.panes {
		reached = scene.transmit(from, way, math.Inf(1))
	}
	return scene.lighting.Light(way).Times(reached)
}

// skyAlong is the sky's light from along way, dimmed by whatever stands
// in the way from a point.
func (scene *staged) skyAlong(from, way maths.Vec) maths.Light {
	reached := scene.transmit(from, way, math.Inf(1))
	return scene.lighting.Light(way).Times(reached)
}
