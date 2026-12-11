package trace_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/framing"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
)

// TestHumanFeatureVisibility frames a posed human's face from the front
// and asks the tracer what of each feature the eye sees: none until the
// scene's surface is given, every feature seen once it is, a ray from
// behind meeting the head before the nose, and a prop between the eye
// and the face refused. Moved up from the primates' tests with the
// tracer it needs.
func TestHumanFeatureVisibility(t *testing.T) {
	body, err := primates.NewHuman(primates.AdultHuman())
	if err != nil {
		t.Fatal(err)
	}
	pose, err := body.Pose(skeleton.Pose{}.With("head",
		skeleton.NewTurn(maths.YAxis, .35)))
	if err != nil {
		t.Fatal(err)
	}
	root := maths.NewSubspace(maths.V(3, 2, -1),
		maths.Rotation(maths.YAxis, .31), 2)
	sample, err := pose.FeaturePose(root)
	if err != nil {
		t.Fatal(err)
	}
	skin, err := pose.Surface(nil)
	if err != nil {
		t.Fatal(err)
	}
	skin.Motion = thing.Still(root)
	world := &thing.World{Things: []*thing.Thing{&skin}}
	request := framing.Request{
		Source: func(time.Duration) (framing.Pose, error) {
			return sample, nil
		},
		View: framing.Front,
		Settings: framing.Settings{Aspect: 1.5,
			Features: framing.FeatureSettings{
				Width: 600, Height: 400, MinSpan: 12, MaxAngle: math.Pi / 6,
				MinVisibleFraction: .1,
			}},
	}
	track, err := framing.New(request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := track.At(0); err == nil {
		t.Fatal("visibility passed without a scene surface test")
	}
	sample.SurfaceSight, err = trace.SurfaceSight(world, &skin, 0)
	if err != nil {
		t.Fatal(err)
	}
	shot, err := track.At(0)
	if err != nil {
		t.Fatal(err)
	}
	results := shot.FeatureVisibility()
	if len(results) != 4 {
		t.Fatalf("measured features = %v", results)
	}
	for _, result := range results {
		if result.Visible < 2 || result.Visible > result.Samples {
			t.Fatalf("invalid feature sample counts: %v", result)
		}
	}
	behind := shot.Target().Scale(2).Sub(shot.Eye().Origin)
	for _, point := range sample.Features[2].Points {
		if sample.SurfaceSight(behind, sample.Root.Out(point)) {
			t.Fatal("a rear ray must meet the posed head before " +
				"reaching a nose sample")
		}
	}

	midpoint := shot.Eye().Origin.Add(shot.Target()).Scale(.5)
	prop := &thing.Thing{Shape: shape.Sphere{Radius: .4},
		Motion: thing.Still(maths.NewSubspace(midpoint, maths.Identity, 1))}
	world.Things = append(world.Things, prop)
	sample.SurfaceSight, err = trace.SurfaceSight(world, &skin, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := track.At(0); err == nil {
		t.Fatal("visibility passed with a scene prop occluding the face")
	}
}
