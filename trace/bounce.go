package trace

// Light off one surface lights another. A matte point gathers, along
// each of its looks, the sky where the look gets out, and where a surface
// stands in the way, the light that surface sends back: its own glow and
// the lamps' and the sky's on it, as a look one bounce on sees it.
//
// A world's Bounces says how many times light may so bounce: nought keeps
// the tracer as it was, the sky alone. CPU only: the gpu draws none.
//
// The looks fall as the cosine to the normal, so the mean of what they
// bring is the irradiance over pi from everything round the point, and a
// surface of colour c sends back c times it. A room lit by nothing stays
// black.
//
// A leg, the look a gathering sends, finds no sun's disc in the sky, as
// the sky's table it reads has none. It mirrors and bends through
// nothing, so a metal or clear surface it meets lights as the matte one
// it is past its last mirror, as one seen in a mirror already does.
//
// It leaves out the lamps' highlights, whose sharp lobes would throw
// single bright pixels a leg cannot smooth. Only a look in the air
// gathers off surfaces: one inside water or glass gathers the sky alone.

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// legLooks is how many looks a leg's surface gathers the sky and its
// next bounce along: one, picked for time. Each leg turns its one look by
// its own seed, and a pixel takes sixteen legs a ray, so the pixel's
// mean takes many.
const legLooks = 1

// spentOcean is the ocean events a leg is given as already spent, so a
// tagged sea it meets mirrors and passes nothing for it either.
const spentOcean = math.MaxInt

// bouncing is a gathering for a look's point, with the light off the
// surfaces round it gathered too while the look has a bounce left and is
// in the air; a leg's own point takes legLooks looks.
func (scene *staged) bouncing(how gathering, seen look) gathering {
	if seen.diffused > 0 {
		how.looks = legLooks
	}
	if seen.diffused < scene.bounces && seen.holding == 0 {
		from := seen
		how.from = &from
	}
	return how
}

// bouncedOff is the light a surface met along a gathering's way sends
// back to the point it was gathered from: the surface as the leg along
// that way sees it, dimmed by the panes and volumes between.
func (scene *staged) bouncedOff(from, way maths.Vec, met hit,
	how gathering, look int) maths.Light {
	ray := maths.Ray{At: from, Dir: way}
	light := surfaceAt(scene, how.from.leg(ray, how.place(look)), met).
		Light()
	if scene.crowd.panes || len(scene.volumes) > 0 {
		// short of the surface by a pane's step, so it does not shade
		// itself
		light = light.Times(scene.transmit(from, way,
			max(met.dist-paneStep, 0)))
	}
	return light
}

// leg is the look a gathering at seen's point sends along ray, at place
// in the spiral of its looks: one bounce on, with a seed of its own, in
// the air, past its last mirror and bend, with its ocean events spent.
func (seen look) leg(ray maths.Ray, place int) look {
	return look{paint: seen.paint, state: seen.state, ray: ray, pixel: seen.pixel, grain: seen.grain,
		shifted: seen.shifted, across: seen.across, down: seen.down,
		seed:  pcgHash(seen.seed ^ pcgHash(uint32(place)+1)),
		parts: wholeLook, bounce: bounces, onward: true,
		oceanEvents: spentOcean, diffused: seen.diffused + 1}
}
