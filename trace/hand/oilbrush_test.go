package hand

import (
	"math"
	"testing"
)

// oilAt is the oil brush's mark at defaults at a place along a straight
// thrust of a length, in radii, across in radii.
func oilAt(b brush, shape *thrustShape, s, across float64, seed uint64) mark {
	return b(footprint{along: s / shape.length, across: across,
		length: shape.length, tooth: grainMiddle, seed: seed, shape: shape})
}

// defaultOil is the oil brush at oil's defaults.
func defaultOil() brush {
	return oilBrush(oilDefaults["hardness"], oilDefaults["splay"],
		oilDefaults["density"], oilDefaults["tooth"], oilDefaults["wobble"])
}

// TestOilCoversTheMiddleOfAThrust proves the brush covers the middle of a
// straight thrust soon after it touches down, and stands paint up there.
func TestOilCoversTheMiddleOfAThrust(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	m := oilAt(defaultOil(), shape, 2, 0, 1)
	if !(m.cover > 0.9) || !(m.height > 0) || m.thickness != 0 {
		t.Errorf("mark %+v, want full cover, some height, no thickness", m)
	}
}

// TestOilLaysNothingPastItsWidth is its anti-test: two radii across, past
// any width the brush reaches, it lays nothing.
func TestOilLaysNothingPastItsWidth(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	for s := 0.0; s <= 8; s += 0.25 {
		if m := oilAt(defaultOil(), shape, s, 2, 1); m.cover != 0 {
			t.Fatalf("at %v, two radii across: %+v", s, m)
		}
	}
}

// TestOilRunsDryTowardTheLift proves kasure: across the brush, more places
// are bare near a load's lift than just after its touch-down.
func TestOilRunsDryTowardTheLift(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	bare := func(s float64) int {
		n := 0
		for across := -0.5; across <= 0.5; across += 0.01 {
			if oilAt(defaultOil(), shape, s, across, 3).cover == 0 {
				n++
			}
		}
		return n
	}
	if early, late := bare(1.5), bare(7.2); !(late > early) {
		t.Errorf("bare places: %d after touch-down, %d before the lift", early, late)
	}
}

// TestOilNarrowsAsItLifts proves the brush's pressure eases as a load
// ends: narrower at the lift than in the middle.
func TestOilNarrowsAsItLifts(t *testing.T) {
	o := oil{splay: oilDefaults["splay"]}
	if !(o.pressure(1) < o.pressure(0.5)) || !(o.pressure(0) < o.pressure(0.5)) {
		t.Errorf("pressure at touch-down %v, middle %v, lift %v",
			o.pressure(0), o.pressure(0.5), o.pressure(1))
	}
}

// TestOilTearsEachSplabItsOwnWay proves the edge's tear is the splab's:
// the same footprint gives the same mark, and wobble nought gives an edge
// that a torn one differs from.
func TestOilTearsEachSplabItsOwnWay(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	torn := defaultOil()
	smooth := oilBrush(oilDefaults["hardness"], oilDefaults["splay"],
		oilDefaults["density"], oilDefaults["tooth"], 0)
	differs := false
	for s := 0.5; s < 4; s += 0.05 {
		for across := 0.3; across < 1.2; across += 0.05 {
			a, b := oilAt(torn, shape, s, across, 9), oilAt(torn, shape, s, across, 9)
			if a != b {
				t.Fatalf("the same footprint gave %+v and %+v", a, b)
			}
			differs = differs || a.cover != oilAt(smooth, shape, s, across, 9).cover
		}
	}
	if !differs {
		t.Error("tearing changed no edge")
	}
}

// TestOilSlopesTowardItsEdge proves the paint's slope across points down
// toward each side's edge, and is nought in the full body.
func TestOilSlopesTowardItsEdge(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	b := oilBrush(1, oilDefaults["splay"], 1, 0, 0)
	if m := oilAt(b, shape, 2, 0, 1); m.slope != 0 {
		t.Errorf("the body slopes %v", m.slope)
	}
	o := oil{feather: oilFeatherMost, splay: oilDefaults["splay"], density: 1}
	left, right := o.load(0.1, 1, 1, 0.2), o.load(0.1, 1, -1, 0.2)
	if !(left.slope < 0) || !(right.slope > 0) {
		t.Errorf("slopes at the edges: %v and %v", left.slope, right.slope)
	}
}

// TestOilWithNoShapeLaysNothing proves a footprint of a stroke that was
// never shaped, or no number, lays nothing.
func TestOilWithNoShapeLaysNothing(t *testing.T) {
	shape := shapeOf(straightPath(8), thrustUp, 1, 1)
	for _, f := range []footprint{
		{along: 0.5, length: 8},
		{along: math.NaN(), length: 8, shape: shape},
		{along: 0.5, across: math.Inf(1), length: 8, shape: shape},
	} {
		if m := defaultOil()(f); m != (mark{}) {
			t.Errorf("%+v laid %+v", f, m)
		}
	}
}
