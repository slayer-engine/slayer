package session

import (
	"testing"

	"github.com/slayer-engine/scrith/scene/thing"
)

// Placing gives a world the bounces its film asked for, and none where
// nothing asked, as a draw with no set has.
func TestPlacingGivesTheWorldItsFilmsBounces(t *testing.T) {
	world := thing.NewWorld()
	asked{bounces: 1}.placing(world)
	if world.Bounces != 1 {
		t.Errorf("a film of one bounce placed %d", world.Bounces)
	}
	asked{}.placing(world)
	if world.Bounces != 0 {
		t.Errorf("a draw with no film placed %d bounces", world.Bounces)
	}
}
