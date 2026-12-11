//go:build draw && darwin

package gpu

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/scene/thing"
	slayer "github.com/slayer-engine/slayer/trace"
)

// many is forty point lamps in a ring over the world, each of its own
// strength, all one colour when grey, so a point asks eight picks among
// them by worth
func many(world *thing.World, grey bool) {
	for k := range 40 {
		turn := 2 * math.Pi * float64(k) / 40
		strength := 0.4 + 0.6*float64(k%7)/6
		light := maths.RGB(strength, strength, strength)
		if !grey {
			light = maths.RGB(strength, 0.3+0.7*float64(k%3)/2,
				0.2+0.8*float64(k%5)/4)
		}
		world.Lamp(emit.Lit{At: maths.V(7*math.Cos(turn), 3+float64(k%4),
			7*math.Sin(turn)), Strength: light})
	}
}

// with nothing in the way and lamps of one colour, a point's picks are
// the only difference between the gpu and the tracer. Before the lamp tree
// (trace 3c1013bf3, gpu eb9145013) whichever lamps a point priced and
// picked brought it every lamp's light exactly, and the two drew one
// floor. A point now walks the tree and weighs each lamp by one over its
// walk's chance, which is the same on average as every lamp's and not
// exactly: the commit says so, "their noise, not their mean". So the two
// are held to the same mean, and a bias is told from noise as the test
// below does, by what halving the noise does to the gap.
//
// measured on 2026-12-07 at 48 by 32: the mean gap is 0.068 at one ray a
// side, 0.034 at two, 0.018 at four, 0.0085 at eight and 0.0043 at
// sixteen, halving as noise does and a bias, which would stop falling,
// does not. noise at sixteen rays a side should be an eighth of noise at
// two, 0.127 measured; held to a quarter, and to about twice the measured gap
// at sixteen.
func TestPicksAmongLampsOfOneColourAgreeInTheMean(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: floor(t, 12), Material: &thing.Material{
		Name: "floor", Colour: maths.Grey(0.6)}, Motion: at(0, -1.5, 0)})
	many(world, true)
	from := maths.V(0, 4, 10)
	eye := maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(0, -1, 0))}
	lens := film.Pinhole{Wide: 50 * maths.Degree}
	gap := func(side int) float64 {
		drawn, err := Sampled(world, eye, lens, 0, 48, 32, side)
		if errors.Is(err, metal.ErrNoDevice) {
			t.Skip("no gpu here")
		}
		if err != nil {
			t.Fatal(err)
		}
		truth, err := slayer.Sampled(world, eye, lens, 0, 48, 32, side)
		if err != nil {
			t.Fatal(err)
		}
		return compare(truth, drawn, 48, 32).mean
	}
	few, fine := gap(2), gap(16)
	t.Logf("the mean gap is %.4f at two rays a side and %.4f at sixteen", few, fine)
	if fine > 8.5e-3 {
		t.Errorf("at sixteen rays a side the gpu is %.4f from the tracer, over 0.0085", fine)
	}
	if fine > few/4 {
		t.Errorf("the gap fell from %.4f to %.4f over eight times the rays: "+
			"noise falls to an eighth, a bias does not, and a quarter is allowed", few, fine)
	}
}

// with things in the way, the picks decide which shadows a point asks, and the
// gpu's and the tracer's pick differently, so the two pictures agree on average
// and not pixel for pixel.
//
// measured on 2026-10-18 at 96 by 64: 1.1 hundredths apart on average at four
// rays per pixel and 0.55 at sixteen, halving as noise does and a bias would
// not. held to about twice that, at a quarter of the size.
func TestPicksAmongManyLampsAgreeOnAverage(t *testing.T) {
	world, eye := hall(t)
	world.Lamps = nil
	many(world, false)
	noisy := tolerance{mean: 2.5e-2, largest: 1e-2}
	within(t, world, eye, 48, 32, 2, noisy)
}
