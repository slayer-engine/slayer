package stage

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

func TestReliefRefusesFarCentreAnchorLoss(t *testing.T) {
	centre := maths.V(0, 1<<48, 0)
	const radius = 100000.02
	basis := maths.Orientation{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}
	// Integral local offsets round-trip exactly even though adding the
	// radius to the centre has already lost two centimetres.
	rounded := maths.Subspace{Origin: centre.Add(maths.V(0, radius, 0)), Orientation: basis, Scale: 1}
	if err := representableRelief(rounded, []maths.Vec{maths.V(20, 16, -15)}); err != nil {
		t.Fatalf("fixture fails the separate local vertex check: %v", err)
	}
	if _, err := reliefFrame(centre, basis, radius, 1); err == nil || !strings.Contains(err.Error(), "anchor loses") {
		t.Fatalf("far anchor returned %v", err)
	}
	if _, err := reliefFrame(maths.V(0, 100, 0), basis, radius, 1); err != nil {
		t.Fatalf("near anchor returned %v", err)
	}
}
