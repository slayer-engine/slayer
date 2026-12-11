package trace

import (
	"context"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
	"time"
)

type Deposit struct {
	Reflectance         maths.Light
	Cover               float64
	Absorption, Scatter maths.Light
	Thickness, Height   float64
	Normal              maths.Vec
	Glow                Ink
}

// HandQuery is what a hand is asked at one hit. Reflectance is the
// colour the surface has there, before any hand paints it: the material's
// colour, or its texture sampled where shading would sample it. It is
// what the surface is, never how brightly it is lit.
type HandQuery struct {
	UV          UV
	Ray         maths.Ray
	Hit         SurfaceSample
	Reflectance maths.Light
}
type HandSampler func(HandQuery) Deposit
type Hand interface {
	Capture(PaintView) (CaptureSpec, error)
	PrepareHand(context.Context, PaintInput) (HandSampler, error)
}
type HandSpec struct {
	Name    string
	Hand    Hand
	AllRays bool
}
type Paint struct {
	MomentWorld func(context.Context, time.Duration) (*thing.World, error)
	VoxelCell   float64 // the cast's cell in world lengths; nought is DefaultVoxelsAcross
	VoxelCut    bool    // the cast chooses a cut kind for each cell the surface crosses
	Hands       []HandSpec
	Stack       []HandID
	Regions     []LensRegion
	Pass        PaintPass
	Portals     []Portal
	Extant      extant.Kind
	Screen      *ScreenSpec
	// lampEveryLeg makes lampAt run on every leg, the way the render
	// drew before the skip. Unexported, so only tests and the
	// benchmark can set it; no render outside the package does.
	lampEveryLeg bool
}

// asksNothing is whether the paint asks for nothing at all in world: no
// field is set, the extant is the ray's own, and no lamp of the world
// carries state. Such a paint renders through the ordinary path. A typed
// nil pass or hand is set, so it still reaches validation and its error.
func (p Paint) asksNothing(world *thing.World) bool {
	for _, lamp := range world.Lamps {
		if _, _, carries := film.Carried(lamp); carries {
			return false
		}
	}
	return p.MomentWorld == nil && p.VoxelCell == 0 && !p.VoxelCut && len(p.Hands) == 0 &&
		len(p.Stack) == 0 && len(p.Regions) == 0 && p.Pass == nil &&
		len(p.Portals) == 0 && p.Extant == extant.Ray3D && p.Screen == nil
}

type LensRegion struct {
	Min, Max UV
	Start    Crossing
}
