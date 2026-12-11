package hand

import (
	"image"
	"math"
	"testing"
)

// attentionSteps is how many steps the attention tests take.
const attentionSteps = 64

// turnsOf is the way each step of a walker at an attention goes, as an
// angle from a steady flow along x, over attentionSteps steps.
func turnsOf(attention float64, turns uint64) []float64 {
	w := &walker{p: plan{attention: attention}, turns: turns}
	angles := make([]float64, attentionSteps)
	for i := range angles {
		way := w.attend([2]float64{1, 0})
		angles[i] = math.Atan2(way[1], way[0])
	}
	return angles
}

// TestAttentionZeroFollowsTheFlow proves a path at attention 0 steps along
// the flow exactly, every step.
func TestAttentionZeroFollowsTheFlow(t *testing.T) {
	for i, angle := range turnsOf(0, growTurns) {
		if angle != 0 {
			t.Fatalf("step %d turned %v from the flow", i, angle)
		}
	}
}

// TestFullAttentionCurlsOneWay proves a path at attention 1 turns the same
// way every step, by mostTurn, so it comes round through a whole circle.
func TestFullAttentionCurlsOneWay(t *testing.T) {
	w := &walker{p: plan{attention: 1}, turns: growTurns}
	side := w.side()
	total := 0.0
	for i := range attentionSteps {
		before := w.turn
		w.attend([2]float64{1, 0})
		step := w.turn - before
		if math.Abs(step-side*mostTurn) > 1e-12 {
			t.Fatalf("step %d turned %v, want %v", i, step, side*mostTurn)
		}
		total += step
	}
	if math.Abs(total) < 2*math.Pi {
		t.Errorf("turned %v in all, less than a circle", total)
	}
}

// TestNegativeAttentionWandersBothWays proves a path at attention -1 turns
// both ways over its steps, never by more than mostTurn at once.
func TestNegativeAttentionWandersBothWays(t *testing.T) {
	w := &walker{p: plan{attention: -1}, turns: growTurns}
	left, right := false, false
	for i := range attentionSteps {
		before := w.turn
		w.attend([2]float64{1, 0})
		step := w.turn - before
		if math.Abs(step) > mostTurn {
			t.Fatalf("step %d turned %v, more than %v", i, step, mostTurn)
		}
		left, right = left || step > 0, right || step < 0
	}
	if !left || !right {
		t.Errorf("turned only one way: left %v, right %v", left, right)
	}
}

// TestAttentionScalesTheTurn proves half attention turns half as far as
// full attention, either way, from the same seed.
func TestAttentionScalesTheTurn(t *testing.T) {
	for _, sign := range []float64{-1, 1} {
		full := &walker{p: plan{attention: sign}, turns: growTurns}
		half := &walker{p: plan{attention: sign / 2}, turns: growTurns}
		for i := range attentionSteps {
			full.attend([2]float64{1, 0})
			half.attend([2]float64{1, 0})
			if math.Abs(half.turn-full.turn/2) > 1e-9 {
				t.Fatalf("attention %v step %d: half %v, full %v", sign, i, half.turn, full.turn)
			}
		}
	}
}

// TestAttentionIsSeeded proves the same seed turns the same way, and
// another seed wanders another way.
func TestAttentionIsSeeded(t *testing.T) {
	a, b := turnsOf(-1, growTurns), turnsOf(-1, growTurns)
	other := turnsOf(-1, growTurns+1)
	same, differs := true, false
	for i := range a {
		same = same && a[i] == b[i]
		differs = differs || a[i] != other[i]
	}
	if !same || !differs {
		t.Errorf("same seed same: %v, other seed differs: %v", same, differs)
	}
}

// TestAttentionBendsAPathOverStripes proves attention reaches a grown
// path: over straight stripes a path at 0 runs straight, and one at full
// attention ends heading far from where it began.
func TestAttentionBendsAPathOverStripes(t *testing.T) {
	ref := stripes(horizontal, oneThing, steadyTone)
	seed := image.Pt(growCentre, growRow)
	p := growPlan()
	p.curvature = 1
	straight := growFrom(t, ref, seed, p, allRules)
	p.attention = 1
	curled := growFrom(t, ref, seed, p, allRules)
	if len(straight) < 3 || len(curled) < 3 {
		t.Fatalf("paths too short: %d and %d", len(straight), len(curled))
	}
	for _, at := range straight {
		if math.Abs(float64(at.Y-seed.Y)) > growStraightSway {
			t.Fatalf("the path at attention 0 strayed to %v", at)
		}
	}
	first := heading(curled[0], curled[1])
	last := heading(curled[len(curled)-2], curled[len(curled)-1])
	if turn := math.Abs(math.Remainder(last-first, 2*math.Pi)); turn < math.Pi/2 {
		t.Errorf("the path at attention 1 turned only %v", turn)
	}
}

// heading is the angle of the way from one pixel to the next.
func heading(from, to image.Point) float64 {
	return math.Atan2(float64(to.Y-from.Y), float64(to.X-from.X))
}

// TestPlanRefusesAttentionOutOfRange proves a plan's check refuses an
// attention past either end, or no number.
func TestPlanRefusesAttentionOutOfRange(t *testing.T) {
	ref := stripes(horizontal, oneThing, steadyTone)
	for _, a := range []float64{-1.01, 1.01, math.NaN()} {
		p := watercolorPlan()
		p.attention = a
		if err := p.check(ref, growWorldAngle, planPaints(t)); err == nil {
			t.Errorf("took attention %v", a)
		}
	}
	p := watercolorPlan()
	p.attention = -1
	if err := p.check(ref, growWorldAngle, planPaints(t)); err != nil {
		t.Errorf("refused attention -1: %v", err)
	}
}
