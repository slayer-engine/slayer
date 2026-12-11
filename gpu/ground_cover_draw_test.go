//go:build darwin && draw

package gpu

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

// TestGPUGroundCoverMatchesCPU holds the GPU's slope-aware ground cover
// to the CPU's at every texel. A sphere shows every slope at once, level
// at its top and steep at its sides, so a cover of pale level ground and
// dark steep ground paints each sphere in both.
func TestGPUGroundCoverMatchesCPU(t *testing.T) {
	level, steep := maths.Grey(.7), maths.Grey(.1)
	cover := texture.NewCover(level, 0).Over(steep,
		texture.NewRange(math.Inf(-1), math.Inf(1), 0),
		texture.NewRange(.6, math.Inf(1), .1)) // steep from a slope of .6, eased over .1; chosen
	world := paintSpheres()
	for i := range world.Things {
		world.Things[i].Material.Texture = cover
	}
	visibleCaptureMatches(t, world)
}
