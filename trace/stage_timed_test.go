package trace

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// growing is a ball of radius one that is two from a second on.
type growing struct{ shape.Sphere }

func (growing) Tick(at time.Duration) shape.Shape {
	if at >= time.Second {
		return shape.Sphere{Radius: 2}
	}
	return shape.Sphere{Radius: 1}
}

// TestStagingTicksATimedShape holds that a timed shape is staged as it is
// at the picture's moment: a ray meets the ball's surface where the ball
// is at that time, while the thing itself is untouched.
func TestStagingTicksATimedShape(t *testing.T) {
	ball := &thing.Thing{Shape: growing{shape.Sphere{Radius: 1}}, Material: &thing.Material{Colour: maths.Grey(.5)}}
	world := thing.NewWorld()
	world.Add(*ball)
	ray := maths.Ray{At: maths.V(0, -5, 0), Dir: maths.YAxis}
	for at, want := range map[time.Duration]float64{0: 4, 2 * time.Second: 3} {
		met, ok := stage(world, at).crowd.first(ray, 0)
		if !ok || math.Abs(met.dist-want) > 1e-6 {
			t.Errorf("at %v the ray met %v, %t; want %v", at, met.dist, ok, want)
		}
	}
	if _, timed := world.Things[0].Shape.(growing); !timed {
		t.Error("staging changed the thing's own shape")
	}
}
