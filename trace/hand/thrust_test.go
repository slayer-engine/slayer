package hand

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// thrustUp is the facing of the test paths, which lie in the xz plane.
var thrustUp = maths.V(0, 1, 0)

// straightPath is a path of so many radii, one point a radius.
func straightPath(radii int) []maths.Vec {
	path := make([]maths.Vec, radii+1)
	for i := range path {
		path[i] = maths.V(float64(i), 0, 0)
	}
	return path
}

// circlePath is a path round a circle of a radius, in so many steps.
func circlePath(around float64, steps int) []maths.Vec {
	path := make([]maths.Vec, steps+1)
	for i := range path {
		a := 2 * math.Pi * float64(i) / float64(steps)
		path[i] = maths.V(around*math.Cos(a), 0, around*math.Sin(a))
	}
	return path
}

// TestStraightThrustLaysLongSplabs proves a straight path is cut only by
// length: its splabs are thrustLongest long, unturned, and it has no pivot.
func TestStraightThrustLaysLongSplabs(t *testing.T) {
	shape := shapeOf(straightPath(12), thrustUp, 1, 1)
	if shape.length != 12 || len(shape.pivots) != 0 {
		t.Fatalf("length %v, pivots %v", shape.length, shape.pivots)
	}
	for k, splab := range shape.splabs {
		if splab.turn != 0 || splab.rate != 0 {
			t.Errorf("splab %d turned %v", k, splab.turn)
		}
	}
	if len(shape.splabs) != 3 || shape.splabs[0].end != thrustLongest {
		t.Errorf("splabs %+v, want three of %v", shape.splabs, thrustLongest)
	}
}

// TestCurvedThrustLaysShortSplabs is its anti-test: a tight circle cuts
// into short splabs, each turning the same way, by at least thrustBend.
func TestCurvedThrustLaysShortSplabs(t *testing.T) {
	shape := shapeOf(circlePath(2, 48), thrustUp, 1, 1)
	if len(shape.splabs) < 8 {
		t.Fatalf("%d splabs round a circle, want at least eight", len(shape.splabs))
	}
	sign := math.Signbit(shape.splabs[0].turn)
	for k, splab := range shape.splabs[:len(shape.splabs)-1] {
		if math.Signbit(splab.turn) != sign || math.Abs(splab.turn) < thrustBend {
			t.Errorf("splab %d turned %v", k, splab.turn)
		}
	}
}

// TestSharpCornerIsAPivot proves a path that turns a right angle in one
// step pivots once, at the corner, and a straight one never does.
func TestSharpCornerIsAPivot(t *testing.T) {
	path := append(straightPath(6), maths.V(6, 0, 1), maths.V(6, 0, 2),
		maths.V(6, 0, 3), maths.V(6, 0, 4), maths.V(6, 0, 5))
	shape := shapeOf(path, thrustUp, 1, 1)
	if len(shape.pivots) != 1 || math.Abs(shape.pivots[0]-6) > thrustPivotSpan {
		t.Fatalf("pivots %v, want one near 6", shape.pivots)
	}
}

// TestLongThrustLiftsAndTouchesDown proves a path of many loads is cut
// into loads about thrustLoad apart, and a short one is one load.
func TestLongThrustLiftsAndTouchesDown(t *testing.T) {
	long := shapeOf(straightPath(40), thrustUp, 1, 1)
	if n := len(long.loads) - 1; n < 3 || n > 5 {
		t.Fatalf("%d loads over 40 radii: %v", n, long.loads)
	}
	for i := 1; i < len(long.loads); i++ {
		if span := long.loads[i] - long.loads[i-1]; span < thrustLoad/2 {
			t.Errorf("load %d is %v radii", i, span)
		}
	}
	short := shapeOf(straightPath(6), thrustUp, 1, 1)
	if len(short.loads) != 2 {
		t.Errorf("a short path has loads %v", short.loads)
	}
}

// TestADabIsOneSplab proves a path of one point is one splab and one load.
func TestADabIsOneSplab(t *testing.T) {
	shape := shapeOf([]maths.Vec{maths.V(1, 2, 3)}, thrustUp, 0.5, 1)
	if len(shape.splabs) != 1 || len(shape.loads) != 2 || shape.length != 1 {
		t.Errorf("a dab's shape is %+v", shape)
	}
}

// TestShapeIsInRadii proves the same path at twice the radius is half as
// many radii long.
func TestShapeIsInRadii(t *testing.T) {
	if a, b := shapeOf(straightPath(8), thrustUp, 1, 1), shapeOf(straightPath(8), thrustUp, 2, 1); a.length != 2*b.length {
		t.Errorf("lengths %v and %v", a.length, b.length)
	}
}

// TestModulationHasNoSteps proves the width eases between splabs: along a
// path from straight into a circle, the width never jumps between two
// places a hundredth of a radius apart.
func TestModulationHasNoSteps(t *testing.T) {
	path := append(straightPath(8), circlePath(2, 24)[1:]...)
	for i := 9; i < len(path); i++ {
		path[i] = path[i].Add(maths.V(6, 0, 0))
	}
	shape := shapeOf(path, thrustUp, 1, 1)
	for _, side := range []float64{-1, 1} {
		last := shape.width(0, side)
		for s := 0.01; s < shape.length; s += 0.01 {
			now := shape.width(s, side)
			if math.Abs(now-last) > 0.02 {
				t.Fatalf("side %v: width jumps from %v to %v at %v", side, last, now, s)
			}
			last = now
		}
	}
}

// TestTurnsNarrowTheInsideMore proves a turning splab is narrower than a
// straight one, and narrower on the inside of its turn than the outside.
func TestTurnsNarrowTheInsideMore(t *testing.T) {
	straight, turning := thrustSplab{}, thrustSplab{turn: 1, rate: 0.5}
	inside, outside := math.Copysign(1, turning.turn), -math.Copysign(1, turning.turn)
	if !(turning.narrow(outside) < straight.narrow(outside)) ||
		!(turning.narrow(inside) < turning.narrow(outside)) {
		t.Errorf("straight %v, outside %v, inside %v", straight.narrow(1),
			turning.narrow(outside), turning.narrow(inside))
	}
}

// TestPivotPresses proves the brush is wider at a pivot, and not away
// from one.
func TestPivotPresses(t *testing.T) {
	shape := &thrustShape{pivots: []float64{5}}
	away := 5 + oilPivotReach*1.01
	if !(shape.press(5) > 1) || shape.press(away) != 1 {
		t.Errorf("at the pivot %v, past its reach %v", shape.press(5), shape.press(away))
	}
}
