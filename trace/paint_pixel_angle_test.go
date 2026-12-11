package trace

import (
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// angleTolerance is how far apart two angles of one pixel may be, in
// radians, for the arithmetic of rays.
const angleTolerance = 1e-12

// halvingTolerance is the relative slack of a pixel's angle halving when
// the reference doubles; the arctangent is a little less than linear.
const halvingTolerance = 1e-5

// angleOf is a way to find the angle of a pixel of a reference.
type angleOf func(view PaintView, size image.Point) float64

// angleViewOf is a paint view of an empty world, of a size and a width of
// lens that make its two half-widths differ.
func angleViewOf(t *testing.T, size image.Point) PaintView {
	t.Helper()
	const wide = 75 * maths.Degree
	seen, err := newView(thing.NewWorld(), maths.Local(),
		film.Pinhole{Wide: wide}, 0, size.X, size.Y, 1)
	if err != nil {
		t.Fatal(err)
	}
	view, err := paintViewOf(seen)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// neighbourAngle is the angle between the rays through the middle of a view
// and through the middle of the pixel beside it.
func neighbourAngle(t *testing.T, view PaintView) float64 {
	t.Helper()
	middle, fine := view.RayAt(UV{U: 0.5, V: 0.5})
	beside, other := view.RayAt(UV{U: 0.5 + 1/float64(view.Size().X), V: 0.5})
	if !fine || !other {
		t.Fatal("a ray at the middle of the view was refused")
	}
	return math.Atan2(middle.Dir.Cross(beside.Dir).Len(),
		middle.Dir.Dot(beside.Dir))
}

// angleFault is how an angle function disagrees with the rays of views of
// the size the reference has, or the empty string where it does not.
func angleFault(t *testing.T, angle angleOf) string {
	t.Helper()
	for _, size := range []image.Point{image.Pt(64, 16), image.Pt(200, 100)} {
		view := angleViewOf(t, size)
		if math.Abs(angle(view, size)-neighbourAngle(t, view)) > angleTolerance {
			return "differs from the rays of a view of its own size"
		}
		wider := image.Pt(size.X*2, size.Y)
		if math.Abs(angle(view, wider)-neighbourAngle(t,
			angleViewOf(t, wider))) > angleTolerance {
			return "differs from the rays of a view of another size"
		}
	}
	return ""
}

// TestPixelAngleMatchesNeighbouringRays holds the real angle to the angle
// between the rays of neighbouring pixels, for the view's own size and for
// a reference of another.
func TestPixelAngleMatchesNeighbouringRays(t *testing.T) {
	if fault := angleFault(t, PaintView.PixelAngle); fault != "" {
		t.Fatal(fault)
	}
}

// TestPixelAngleHalvesWhenTheReferenceDoubles compares a large reference
// with one twice as wide.
func TestPixelAngleHalvesWhenTheReferenceDoubles(t *testing.T) {
	const wide = 1000
	view := angleViewOf(t, image.Pt(wide, wide/2))
	one := view.PixelAngle(image.Pt(wide, wide/2))
	two := view.PixelAngle(image.Pt(2*wide, wide))
	if math.Abs(two*2/one-1) > halvingTolerance {
		t.Fatalf("%v and %v are not a half apart", one, two)
	}
}

// TestPixelAngleOfNoWidthIsNought covers a reference with no pixels.
func TestPixelAngleOfNoWidthIsNought(t *testing.T) {
	view := angleViewOf(t, image.Pt(8, 4))
	if got := view.PixelAngle(image.Point{}); got != 0 {
		t.Fatalf("got %v", got)
	}
}

// byHeight is a planted wrong angle that uses the height's half-width.
func byHeight(view PaintView, size image.Point) float64 {
	return math.Atan(2 * view.half.Y / float64(size.X))
}

// byViewSize is a planted wrong angle that ignores the reference given.
func byViewSize(view PaintView, _ image.Point) float64 {
	return math.Atan(2 * view.half.X / float64(view.size.X))
}

// byHalf is a planted wrong angle that forgets the picture is two
// half-widths across.
func byHalf(view PaintView, size image.Point) float64 {
	return math.Atan(view.half.X / float64(size.X))
}

// TestAngleCheckCatchesWrongAngles shows the ray comparison failing against
// each planted wrong angle: the height's half-width, the view's own size
// and a missing factor of two.
func TestAngleCheckCatchesWrongAngles(t *testing.T) {
	for name, angle := range map[string]angleOf{
		"byHeight": byHeight, "byViewSize": byViewSize, "byHalf": byHalf} {
		if angleFault(t, angle) == "" {
			t.Errorf("%s passed the check", name)
		}
	}
}
