package trace

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// resolveHands is two named hands for the resolve tests.
func resolveHands() []HandSpec {
	return []HandSpec{
		{Name: "base", Hand: lampProofFilm{maths.RGB(.1, .1, .1), .5}},
		{Name: "top", Hand: lampProofFilm{maths.RGB(.9, .1, .1), .5}},
	}
}

// resolveLamps unwraps one lamp carrying the named hand.
func resolveLamps(name string) *lampStates {
	lamps := []thing.Lamp{
		film.Carry(film.Flood{Strength: maths.Grey(1)}, film.Carries{Hand: &name}),
	}
	return unwrapLamps(lamps)
}

// TestLampResolvesNamedHand checks a carried name becomes that hand's ID.
func TestLampResolvesNamedHand(t *testing.T) {
	state := resolveLamps("top")
	if err := state.resolve(resolveHands(), false); err != nil {
		t.Fatal(err)
	}
	if got := state.sources[0].hand; got != 2 {
		t.Fatal("hand id", got)
	}
}

// TestLampResolveTwice checks a second resolve gives the same ID.
func TestLampResolveTwice(t *testing.T) {
	state := resolveLamps("base")
	hands := resolveHands()
	for range 2 {
		if err := state.resolve(hands, false); err != nil {
			t.Fatal(err)
		}
		if got := state.sources[0].hand; got != 1 {
			t.Fatal("hand id", got)
		}
	}
}

// TestLampUnknownHandRefused checks a name outside the list still fails.
func TestLampUnknownHandRefused(t *testing.T) {
	err := resolveLamps("missing").resolve(resolveHands(), false)
	if err == nil || !strings.Contains(err.Error(), "unknown hand") {
		t.Fatal("expected unknown hand error, got", err)
	}
}

// TestDuplicateHandNameRefused checks validation names a repeated hand.
func TestDuplicateHandNameRefused(t *testing.T) {
	hands := resolveHands()
	hands[1].Name = "base"
	_, err := Paint{Hands: hands}.initial()
	if err == nil || !strings.Contains(err.Error(), `duplicate hand name "base"`) {
		t.Fatal("expected duplicate name error, got", err)
	}
}
