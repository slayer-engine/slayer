//go:build draw

package session

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// A near animal-size shadow and a far planetary-scale shadow should
// both survive when present in one camera-relative world.
func TestBodyActorReferenceKeepsNearAndRemoteOcclusion(t *testing.T) {
	world := thing.NewWorld()
	place := func(origin maths.Vec, radius float64, material *thing.Material) {
		world.Add(thing.Thing{Shape: shape.Sphere{Radius: radius}, Material: material,
			Motion: thing.Still(maths.Subspace{Origin: origin})})
	}
	white := &thing.Material{Colour: maths.Grey(1)}
	black := &thing.Material{}
	near := maths.V(0, 0, -.0001)
	far := maths.V(2e6, 0, -2e6)
	const nearRadius, farRadius = 2e-6, 50
	place(near, nearRadius, white)
	place(far, farRadius, white)
	sun := maths.V(0, 1, 1).Unit()
	world.Lamp(thing.Sun(sun, maths.Grey(1)))

	ray := func(target maths.Vec) float64 {
		t.Helper()
		eye := maths.Subspace{Orientation: maths.LookAt(maths.Vec{}, target)}
		result, err := trace.Render(world, eye, film.Pinhole{}, 0, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		return float64(result.Pix[0].R)
	}
	nearLit, farLit := ray(near), ray(far)
	if nearLit <= 0 || farLit <= 0 {
		t.Fatalf("unshadowed receivers: near %g, far %g", nearLit, farLit)
	}

	nearFront := near.Add(near.Neg().Unit().Scale(nearRadius))
	farFront := far.Add(far.Neg().Unit().Scale(farRadius))
	place(nearFront.Add(sun.Scale(7e-6)), 3e-6, black)
	place(farFront.Add(sun.Scale(30)), 8, black)
	if old := ray(near); math.Abs(old-nearLit) > 1e-8 {
		t.Fatalf("control should show the system spread skipping the near shadow: %g, want %g", old, nearLit)
	}

	reference, err := bodyActorRayReference(1e-6)
	if err != nil {
		t.Fatal(err)
	}
	world.RayOriginReference = reference
	if nearDark, farDark := ray(near), ray(far); nearDark != 0 || farDark != 0 {
		t.Fatalf("occluded receivers: near %g, far %g", nearDark, farDark)
	}
}
