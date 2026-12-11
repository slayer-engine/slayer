package hand_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

// TestOilPaintsTheScene holds that the oil hand, at its defaults, draws
// the small scene and changes it.
func TestOilPaintsTheScene(t *testing.T) {
	oil, err := hand.New("oil", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := trace.RenderPaint(t.Context(), request(), trace.Paint{})
	if err != nil {
		t.Fatal(err)
	}
	painted := paintWith(t, oil)
	if !differs(plain, painted) {
		t.Fatal("the oil hand changed nothing")
	}
}

// TestOilWritesItsPlanWhenAsked holds that a hand prepared with
// SLAYER_PAINT_PLAN set writes the plan there: the reference's size, then
// a line for each stroke.
func TestOilWritesItsPlanWhenAsked(t *testing.T) {
	name := filepath.Join(t.TempDir(), "plan.txt")
	t.Setenv("SLAYER_PAINT_PLAN", name)
	oil, err := hand.New("oil", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	paintWith(t, oil)
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	if !strings.HasPrefix(lines[0], "reference ") || len(lines) < 2 ||
		!strings.Contains(lines[1], " path=") {
		t.Fatalf("not a plan:\n%s", text)
	}
}

// TestOilWritesNoPlanUnasked is its anti-test: with the variable unset,
// preparing the hand writes no file.
func TestOilWritesNoPlanUnasked(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("SLAYER_PAINT_PLAN", "")
	oil, err := hand.New("oil", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(folder)
	paintWith(t, oil)
	if entries, err := os.ReadDir(folder); err != nil || len(entries) != 0 {
		t.Fatalf("wrote %v (%v)", entries, err)
	}
}

// TestOilsBrokenColourShows holds that broken colour reaches the picture:
// the same hand smooth and fully broken draws two pictures.
func TestOilsBrokenColourShows(t *testing.T) {
	smooth, err := hand.New("oil", "", map[string]float64{"broken": 0})
	if err != nil {
		t.Fatal(err)
	}
	broken, err := hand.New("oil", "", map[string]float64{"broken": 1})
	if err != nil {
		t.Fatal(err)
	}
	if !differs(paintWith(t, smooth), paintWith(t, broken)) {
		t.Fatal("broken colour changed nothing")
	}
}

// TestOilRefusesSeparationPastHalfATurn holds that separation is refused
// past 180 degrees, and taken at it.
func TestOilRefusesSeparationPastHalfATurn(t *testing.T) {
	if _, err := hand.New("oil", "", map[string]float64{"separation": 181}); err == nil {
		t.Fatal("took a separation of 181 degrees")
	}
	if _, err := hand.New("oil", "", map[string]float64{"separation": 180}); err != nil {
		t.Fatalf("refused a separation of 180 degrees: %v", err)
	}
}

// TestOilsGroundShows is the anti-test of the ground's wiring: the same
// hand on a pale ground and a dark one draws two pictures.
func TestOilsGroundShows(t *testing.T) {
	pale, err := hand.New("oil", "", map[string]float64{"ground": .9, "cover": .5})
	if err != nil {
		t.Fatal(err)
	}
	dark, err := hand.New("oil", "", map[string]float64{"ground": .1, "cover": .5})
	if err != nil {
		t.Fatal(err)
	}
	if !differs(paintWith(t, pale), paintWith(t, dark)) {
		t.Fatal("the ground changed nothing")
	}
}
