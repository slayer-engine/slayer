package hand

import (
	"errors"
	"image"
	"path/filepath"
	"strings"
	"testing"
)

// TestWritePlanWritesTheReferenceThenOneLineAStroke proves the first line
// is the reference's size and each stroke follows in draw order, with its
// layer's radius and its path in reference pixels, start first.
func TestWritePlanWritesTheReferenceThenOneLineAStroke(t *testing.T) {
	strokes := []stroke{
		{pixels: []image.Point{{3, 4}, {5, 6}, {7, 9}}, drawn: 16},
		{pixels: []image.Point{{10, 2}}, drawn: 4},
	}
	var text strings.Builder
	if err := writePlan(&text, image.Pt(640, 569), strokes); err != nil {
		t.Fatal(err)
	}
	want := "reference 640 569\n" +
		"1 radius=16 path=3,4;5,6;7,9\n" +
		"2 radius=4 path=10,2\n"
	if text.String() != want {
		t.Errorf("got\n%s\nwant\n%s", text.String(), want)
	}
}

// TestWritePlanOfNoneWritesTheReferenceAlone proves an empty plan still
// says the reference's size, so a sheet can scale nothing onto a picture.
func TestWritePlanOfNoneWritesTheReferenceAlone(t *testing.T) {
	var text strings.Builder
	if err := writePlan(&text, image.Pt(2, 3), nil); err != nil {
		t.Fatal(err)
	}
	if text.String() != "reference 2 3\n" {
		t.Errorf("got %q", text.String())
	}
}

// TestWritePlanGivesTheWritersError proves a write that fails is reported.
func TestWritePlanGivesTheWritersError(t *testing.T) {
	err := writePlan(brokenWriter{}, image.Pt(1, 1), nil)
	if !errors.Is(err, errBroken) {
		t.Errorf("got %v, want the writer's error", err)
	}
}

// TestPlanToRefusesAFileItCannotMake proves a plan file in a folder that
// is not there is an error, and not a plan silently lost.
func TestPlanToRefusesAFileItCannotMake(t *testing.T) {
	name := filepath.Join(t.TempDir(), "absent", "plan.txt")
	if err := planTo(name, image.Pt(1, 1), nil); err == nil {
		t.Fatal("wrote a plan into a folder that is not there")
	}
}
