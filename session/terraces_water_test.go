package session

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// the numbers a set's own water is tested with
const (
	// seaIndex is the set's water's refractive index: water's, the
	// channels' own. Defined.
	seaIndex = 1.333
	// seaMetres is how many metres one of the world's units is. Defined.
	seaMetres = 1
)

// seaExtinction is the set's water's extinction, red, green and blue, per
// metre: picked, a sea's, unlike the channels' clear water.
var seaExtinction = maths.RGB(0.35, 0.07, 0.05)

// A flight's channel water and a set's own sea, both water at one index
// and the sea at the rank every clear thing has until a set says one, are
// told apart by the tracer: the world draws, and the sea is no longer
// asked to take another rank.
func TestChannelWaterSharesNoMediumWithASetsSea(t *testing.T) {
	channel, err := channelWaterLook()
	if err != nil {
		t.Fatal(err)
	}
	medium, err := thing.NewClearMedium("seawater", seaExtinction,
		seaMetres)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{Material: channel})
	world.Add(thing.Thing{Material: &thing.Material{Name: "seawater",
		Through: channelThrough, Gloss: channelGloss, Index: seaIndex,
		ClearMedium: medium}})
	if err := trace.ValidateClearState(world, nil); err != nil {
		t.Fatalf("the channels' water and a sea at rank nought: %v", err)
	}
}
