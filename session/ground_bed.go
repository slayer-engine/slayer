package session

// A surface model holds the sea as a flat face at its nought, with no bed
// under it. A set that says the terrain's `bed` has every height at or
// below the terrain's sea laid on a shelf, falling at the bed's slope from
// the nearest land to its depth, in the window and in a near window,
// before the ground is drawn and the sea is put over it.
//
// The scene's lowest height is found before the bed is laid, so the sky,
// the places and the floor stand where the model puts them, and the bed
// lies under that floor.

import (
	"fmt"

	"github.com/slayer-engine/slayer/set"
)

// bedded lays the shelf the terrain says under its sea and says in the
// draw's notes how many heights it laid. A terrain that says no bed is
// left as it is; the set refuses a bed with no sea.
func (stage *staging) bedded(ground set.Terrain) {
	depth, slope, said := ground.Bed()
	if !said {
		return
	}
	level, _ := ground.Sea()
	var laid, finer int
	stage.ground, laid = stage.ground.Bedded(level, depth, slope)
	if stage.near != nil {
		stage.near.window, finer = stage.near.window.Bedded(level, depth,
			slope)
	}
	stage.given.cached = append(stage.given.cached, cacheNote{told: true,
		what: fmt.Sprintf("the bed: %d heights at or below the sea's %g m "+
			"laid on a shelf falling at %g from the shore to %g m under "+
			"it, where the model holds no bed", laid+finer, level, slope,
			depth)})
}
