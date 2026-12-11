package session

import (
	"image"
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/trace"
)

// halvesFrame is a frame lit at bright on its left half and dark on its
// right, a cell wide's worth of each.
func halvesFrame(bright, dark float32) *frame.Frame {
	pic := frame.New(2*sextantCellWidth, sextantCellHeight)
	for y := range pic.H {
		for x := range pic.W {
			v := dark
			if x < pic.W/2 {
				v = bright
			}
			pic.Set(x, y, frame.Pixel{R: v, G: v, B: v, Cover: 1})
		}
	}
	return pic
}

// sextantRegion is a lens region over the left half that lays sextants.
func sextantRegion() trace.Paint {
	return trace.Paint{Regions: []trace.LensRegion{{Min: trace.UV{}, Max: trace.UV{U: .5, V: 1},
		Start: trace.Crossing{Screen: &trace.ScreenSpec{View: extant.Sextants}}}}}
}

// TestSextantsDrawARuneInItsCell holds that a cell lit bright on its left
// column and dark on its right is drawn as the left-half rune: each column
// one colour, the light kept, above white included.
func TestSextantsDrawARuneInItsCell(t *testing.T) {
	pic := frame.New(sextantCellWidth, sextantCellHeight)
	for y := range pic.H {
		for x := range pic.W {
			v := float32(.02)
			if x < sextantCellWidth/2 {
				v = 4
			}
			pic.Set(x, y, frame.Pixel{R: v, G: v, B: v, Cover: 1})
		}
	}
	styleSextants(pic, trace.Paint{Screen: &trace.ScreenSpec{View: extant.Sextants}})
	for y := range pic.H {
		if got := pic.At(0, y).R; got != 4 {
			t.Fatalf("left column at row %d is %v, want 4", y, got)
		}
		if got := pic.At(sextantCellWidth-1, y).R; got != .02 {
			t.Fatalf("right column at row %d is %v, want .02", y, got)
		}
	}
}

// TestSextantsMakeACellOfItsSquares holds that a cell's pixels each take a
// square's colour: a cell lit in a gradient comes out in at most two.
func TestSextantsMakeACellOfItsSquares(t *testing.T) {
	pic := frame.New(sextantCellWidth, sextantCellHeight)
	for y := range pic.H {
		for x := range pic.W {
			v := float32(x+y) / 30
			pic.Set(x, y, frame.Pixel{R: v, G: v, B: v, Cover: 1})
		}
	}
	styleSextants(pic, trace.Paint{Screen: &trace.ScreenSpec{View: extant.Sextants}})
	seen := map[float32]bool{}
	for _, p := range pic.Pix {
		seen[p.R] = true
	}
	if len(seen) > 2 {
		t.Errorf("the cell holds %d colours, want at most two", len(seen))
	}
}

// TestSextantsStayInTheirRegion holds that a sextant region leaves the
// rest of the frame as traced.
func TestSextantsStayInTheirRegion(t *testing.T) {
	pic := halvesFrame(1, .1)
	right := pic.At(pic.W-1, 0)
	styleSextants(pic, sextantRegion())
	for y := range pic.H {
		for x := pic.W / 2; x < pic.W; x++ {
			if pic.At(x, y) != right {
				t.Fatalf("pixel %v outside the region changed", image.Pt(x, y))
			}
		}
	}
}

// TestNoSextantsLeaveTheFrameAsTraced holds that a paint with no sextant
// screen changes nothing.
func TestNoSextantsLeaveTheFrameAsTraced(t *testing.T) {
	pic := frame.New(sextantCellWidth, sextantCellHeight)
	for i := range pic.Pix {
		pic.Pix[i] = frame.Pixel{R: float32(i) / 200, Cover: 1}
	}
	before := append([]frame.Pixel(nil), pic.Pix...)
	styleSextants(pic, trace.Paint{Regions: []trace.LensRegion{{Max: trace.UV{U: 1, V: 1}}}})
	for i := range before {
		if pic.Pix[i] != before[i] {
			t.Fatalf("pixel %d changed with no sextant screen", i)
		}
	}
}

// TestSquaresTileTheCell holds that a cell's six squares cover it once.
func TestSquaresTileTheCell(t *testing.T) {
	cell := image.Rect(3, 4, 3+sextantCellWidth, 4+sextantCellHeight)
	area := 0
	for i, square := range squaresOf(cell) {
		if !square.In(cell) {
			t.Errorf("square %d %v leaves the cell", i, square)
		}
		area += square.Dx() * square.Dy()
	}
	if area != sextantCellWidth*sextantCellHeight {
		t.Errorf("squares cover %d pixels, want %d", area, sextantCellWidth*sextantCellHeight)
	}
}
