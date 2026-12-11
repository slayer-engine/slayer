package session

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

func TestPreviewOrbitKeepsTheAimAndDistance(t *testing.T) {
	focus := maths.V(3, 2, 6)
	origin := maths.V(3, 2, 10)
	eye := maths.NewSubspace(origin, maths.LookAt(origin, focus), 1)
	given := asked{eye: &eye, shotFocus: &focus}
	if err := (previewOrbit{yaw: 90, pitch: 30}).apply(&given, sequencePlan{}); err != nil {
		t.Fatal(err)
	}
	delta := given.eye.Origin.Sub(focus)
	if math.Abs(delta.Len()-4) > 1e-9 || math.Abs(delta.Dot(maths.Up)-2) > 1e-9 ||
		given.eye.Forward().Sub(delta.Unit().Neg()).Len() > 1e-9 || eye.Origin != origin {
		t.Fatalf("moved eye %v did not orbit focus %v", given.eye, focus)
	}
}
