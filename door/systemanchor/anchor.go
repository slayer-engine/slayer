// Package systemanchor reports where a set's first binary stands at the
// set's authored still time: the primary, the companion and the drop in
// world coordinates, and any generated bodies that circle the drop in map
// coordinates. It reads a set and prints; it does not advance or alter the
// scene, construct a new orbit or claim that an orbit is stable.
package systemanchor

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/generate"
	"github.com/slayer-engine/slayer/set"
)

// placing turns a position in a binary's own frame into the set's world
// coordinates: the middle the pair is placed about, and the world's unit
// in metres.
type placing struct {
	middle maths.Vec
	unit   float64
}

// world is the position given, in the binary's frame, in world units.
func (made placing) world(at maths.Vec) maths.Vec {
	return made.middle.Add(at.Scale(1 / made.unit))
}

// Locate reads the set file at path and writes to out the first binary's
// primary, companion and drop in world coordinates, and the primary's
// luminosity in suns. It refuses a set with no world, no unit or no binary.
func Locate(path string, out io.Writer) error {
	world, err := binaryWorld(path)
	if err != nil {
		return err
	}
	pair, middle, err := world.Binaries()[0].Placed(world.Unit())
	if err != nil {
		return err
	}
	here := placing{middle: middle, unit: world.Unit()}
	say(out, "primary_world", here.world(pair.Primary.At))
	say(out, "companion_world", here.world(pair.Companion.At))
	if pair.Drop != nil {
		drop := here.world(pair.Drop.At)
		say(out, "drop_world", drop)
		if err := circlingBodies(out, world, pair, drop); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "primary_luminosity_solar=%g\n",
		pair.Primary.Shine.Luminosity.InSolarLuminosities())
	return nil
}

// say writes a named position as three signed numbers, x, y and z.
func say(out io.Writer, name string, at maths.Vec) {
	fmt.Fprintf(out, "%s=%+.12g,%+.12g,%+.12g\n", name, at.X, at.Y, at.Z)
}

// binaryWorld is the world of the set file at path, which must have a
// unit and at least one binary.
func binaryWorld(path string) (*set.World, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	read, err := set.Read(path, source)
	if err != nil {
		return nil, err
	}
	world, has := read.World()
	if !has || world.Unit() <= 0 || len(world.Binaries()) == 0 {
		return nil, errors.New("system-anchor: needs a world with a " +
			"binary")
	}
	return &world, nil
}

// circlingBodies writes each generated body that circles something, at
// its first position on a circle about the drop, in map coordinates: east,
// north, up. The drop is the pair's, in world coordinates.
func circlingBodies(out io.Writer, world *set.World, pair generate.Pair,
	drop maths.Vec) error {
	shine := pair.Drop.Shine
	for _, body := range world.Bodies() {
		planet, ok := body.Generated()
		if body.Circles() == "" || !ok {
			continue
		}
		planet.Sun = generate.Sun{Mass: shine.Mass,
			Luminosity: shine.Luminosity.InSolarLuminosities()}
		distance, err := planet.Distance()
		if err != nil {
			return err
		}
		orbit := thing.Orbit{Centre: drop,
			Radius: distance.InMetres() / world.Unit(),
			Phase:  body.Phase() * maths.Degree}
		at := orbit.At(0).Origin
		fmt.Fprintf(out, "body=%s map_east_north_up=%+.12g,%+.12g,%+.12g\n",
			body.Name(), at.X, -at.Z, at.Y)
	}
	return nil
}
