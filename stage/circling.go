package stage

import (
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	scenebodies "github.com/slayer-engine/slayer/scene/bodies"
	"github.com/slayer-engine/slayer/scene/generate"
	"github.com/slayer-engine/slayer/set"
)

// A body that circles a pair's lava drop is the drop's planet: the drop is
// its sun, so its sun's mass and light are the drop's, worked from the
// drop and not said twice; it stands on a circle round the drop at its
// orbit's distance, a year of Kepler's for the two masses; and it is
// locked, turning once a circuit, so the same face looks at the drop, and
// its clouds are laid about that face (see bodies.Body.Locking).

// dressed is a body as the set says it beyond its numbers, and the scale
// that turns its kilometres into the world's unit: its axis tilted, its
// aurora kept or taken off, and its radius where the set says one.
func dressed(each set.Body, body scenebodies.Body,
	said set.World) (scenebodies.Body, float64) {
	if tilt, tilted := each.Tilt(); tilted {
		body = body.Tilting(measure.Degrees(tilt))
	}
	if shown, says := each.Aurora(); says && !shown {
		body = body.WithoutAurora()
	}
	scale := metresPerKilometre / said.Unit()
	if radius, sized := each.Radius(); sized {
		scale = radius / body.Radius()
	}
	return body, scale
}

// circled puts a body that goes round a pair's lava drop into the world,
// on its circle, locked to the drop, shifted as the world is. It refuses a
// pair that is not there or has no drop, and what the generator refuses.
func circled(world *thing.World, said set.World, each set.Body,
	shift maths.Vec) error {
	planet, orbit, err := said.DropOrbit(each, shift)
	if err != nil {
		return err
	}
	made, err := generate.Make(planet)
	if err != nil {
		return err
	}
	body, scale := dressed(each, made, said)
	orbit.Facing = bodyFacing(body)
	away := orbit.Centre.Sub(orbit.At(0).Origin)
	body = body.Locking(orbit.At(0).Orientation.In(away))
	return body.WithShiftedTailSources(shift).PlaceOn(world, orbit, scale, each.Detail())
}

// EpochBodyOrientation is the same authored body-space orientation used to
// stage a rock at frame zero. Its vectors do not carry scale or translation.
func EpochBodyOrientation(said set.World, authored set.Body, model scenebodies.Body) (maths.Orientation, error) {
	body, _ := dressed(authored, model, said)
	facing := bodyFacing(body)
	if authored.Circles() == "" {
		return facing, nil
	}
	_, orbit, err := said.DropOrbit(authored, maths.Vec{})
	if err != nil {
		return maths.Orientation{}, err
	}
	orbit.Facing = facing
	return orbit.At(0).Orientation, nil
}

// bodyFacing converts the body’s axial tilt to its scene orientation.
func bodyFacing(body scenebodies.Body) maths.Orientation {
	return maths.Rotation(maths.XAxis, body.Tilt())
}
