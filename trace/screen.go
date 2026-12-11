package trace

import (
	"github.com/slayer-engine/ninjafilm/crystal"
	"github.com/slayer-engine/scrith/trace/extant"
)

// GrainSpec develops a screen's light with ninjafilm's crystal model.
type GrainSpec struct {
	Crystal crystal.Crystal
	Seed    uint64
}

// ScreenSpec is the work a screen does over its own area, in order.
type ScreenSpec struct {
	// View is a view extant such as Sextants; Ray3D for none.
	View extant.Kind
	// Cell is the cell size in scene metres on a portal; the lens
	// ignores it.
	Cell  float64
	Grain *GrainSpec
}
