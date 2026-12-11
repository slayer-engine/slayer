package hand

import (
	"image"
	"math"
	"testing"
)

// hatchedWalker is a walker at a start, hatched at sixty degrees, turned by
// up to spread degrees for each patch of six steps.
func hatchedWalker(start image.Point, spread float64) *walker {
	return &walker{p: plan{hatched: true, hatch: 60, hatchSpread: spread, hatchPatch: 6, seed: 7},
		step: 1, path: []image.Point{start}}
}

// angleOf is the stroke angle of a direction, in degrees from level,
// rising to the right; image rows run down, so up is negative y.
func angleOf(way [2]float64) float64 {
	return math.Atan2(-way[1], way[0]) * 180 / math.Pi
}

// TestHatchWithNoSpreadIsTheStrokeAngle holds that with no spread every
// stroke lies at the hatch angle, rising to the right.
func TestHatchWithNoSpreadIsTheStrokeAngle(t *testing.T) {
	for _, start := range []image.Point{{0, 0}, {40, 13}, {200, 90}} {
		if got := angleOf(hatchedWalker(start, 0).hatchAt()); math.Abs(got-60) > 1e-9 {
			t.Errorf("stroke at %v lies at %.3f degrees, want 60", start, got)
		}
	}
}

// TestHatchTurnsByPatchWithinItsSpread holds that strokes starting in one
// patch share a stroke angle, and that every angle is within the spread.
func TestHatchTurnsByPatchWithinItsSpread(t *testing.T) {
	first, second := hatchedWalker(image.Point{1, 1}, 15).hatchAt(), hatchedWalker(image.Point{4, 5}, 15).hatchAt()
	if first != second {
		t.Errorf("one patch gave %v and %v", first, second)
	}
	turned := false
	for x := range 20 {
		got := angleOf(hatchedWalker(image.Point{x * 6, 0}, 15).hatchAt())
		if math.Abs(got-60) > 15 {
			t.Errorf("patch %d lies at %.2f degrees, beyond 60 and 15 either way", x, got)
		}
		turned = turned || math.Abs(got-60) > 1e-9
	}
	if !turned {
		t.Error("no patch was turned by its spread")
	}
}

// TestFlowIsTheHatchWhenHatched holds that a hatched walker's flow is its
// stroke angle, whatever the picture.
func TestFlowIsTheHatchWhenHatched(t *testing.T) {
	w := hatchedWalker(image.Point{3, 3}, 0)
	way, ok := w.flowAt(image.Point{3, 3})
	if !ok || way != w.hatchAt() {
		t.Errorf("flow %v, %v; want the hatch %v", way, ok, w.hatchAt())
	}
}

// TestCountedIsTheWholeRadiusUnlessSet holds that a plan with no count
// counts the whole radius as painted, and one with a count that share.
func TestCountedIsTheWholeRadiusUnlessSet(t *testing.T) {
	if got := (plan{}).counted(); got != 1 {
		t.Errorf("no count counts %v of the radius, want 1", got)
	}
	if got := (plan{count: .4}).counted(); got != .4 {
		t.Errorf("count .4 counts %v of the radius, want .4", got)
	}
}
