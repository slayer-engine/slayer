package trace

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// SurfaceSight prepares a straight-ray geometric visibility test at moment.
// Supply the rendered world and the exact target surface in world.Things.
// Every staged surface, including the target itself, can block the ray.
// All surfaces are treated as opaque here. Volumes, lighting, camera optics
// and subpixel coverage are outside this test.
func SurfaceSight(world *thing.World, target *thing.Thing, moment time.Duration) (func(eye, sample maths.Vec) bool, error) {
	if world == nil || target == nil || !slices.Contains(world.Things, target) ||
		target.Hidden() || target.Shape == nil {
		return nil, fmt.Errorf("trace: surface sight needs a visible target in the world")
	}
	if world.OceanSurface != nil || len(world.Fields) > 0 {
		return nil, fmt.Errorf("trace: surface sight does not support ocean surfaces or ray fields")
	}
	surfaces := gathered(place(world, moment))
	return func(eye, sample maths.Vec) bool {
		offset := sample.Sub(eye)
		distance := offset.Len()
		// Use a small roundoff allowance for world-space subtraction,
		// normalization and the object's inverse transform. A miss or
		// hit on another object never counts as a confirmed sample.
		scale := max(eye.Len(), sample.Len(), distance)
		tolerance := 64 * (math.Nextafter(1, 2) - 1) * scale
		if !(distance > tolerance) {
			return false
		}
		ray := maths.NewRay(eye, offset.Scale(1/distance))
		hit, ok := surfaces.first(ray, 0)
		return ok && hit.thing.thing == target && math.Abs(hit.dist-distance) <= tolerance
	}, nil
}
