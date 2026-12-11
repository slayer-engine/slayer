package hand

import (
	"context"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// Sizes and radii the canvas tests share.
const (
	canvasSide      = 32  // pixels across the canvas tests' pictures
	stampRadius     = 3.0 // pixels
	errorRadius     = 2   // pixels
	farFromTheStamp = 6.0 // pixels: stamp and error radius, and one more
	pathFirst       = 8   // first pixel of the stamped path in x
	pathLast        = 14  // last pixel of the stamped path in x
	pathRow         = 8   // the row of the stamped path
	nearlyZero      = 1e-9
	edgeProbeX      = 14 // a pixel of the left thing, beside the edge
	edgeProbeY      = 8
	edgeSide        = 16   // where the left thing ends
	hugeRadius      = 50.0 // reaches every pixel from a corner
)

// flatTarget is a blurred picture of one flat colour.
func flatTarget(t *testing.T, colour maths.Light) *blurred {
	t.Helper()
	source := imageReference{image.Pt(canvasSide, canvasSide),
		func(x, y int) trace.ReferenceSample {
			return imageSurface(stepRegion, stepDepth, colour, colour)
		}}
	b, err := blur(context.Background(), source, 1)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// nearestPath is how far a pixel is from the nearest pixel of a path.
func nearestPath(x, y int, path []image.Point) float64 {
	nearest := math.Inf(1)
	for _, p := range path {
		nearest = min(nearest, math.Hypot(float64(x-p.X), float64(y-p.Y)))
	}
	return nearest
}

// stampProblem lays a stamp on a fresh canvas and says what is wrong with
// the errors it leaves, or an empty string. The error must fall on the
// path and be the same, exactly, far from it.
func stampProblem(target *blurred, path []image.Point,
	lay func(*canvas)) string {
	before := newCanvas(target.size)
	after := newCanvas(target.size)
	lay(after)
	for y := range canvasSide {
		for x := range canvasSide {
			was := before.error(target, x, y, errorRadius)
			now := after.error(target, x, y, errorRadius)
			far := nearestPath(x, y, path)
			if far == 0 && !(now < was) {
				return "the error did not fall on the path"
			}
			if far >= farFromTheStamp && now != was {
				return "the error changed far from the stamp"
			}
		}
	}
	return ""
}

func TestStampLowersTheErrorWhereItLiesAndNowhereElse(t *testing.T) {
	colour := maths.RGB(0.8, 0.2, 0.2)
	target := flatTarget(t, colour)
	lab := pigment.Lab(colour)
	var path []image.Point
	for x := pathFirst; x <= pathLast; x++ {
		path = append(path, image.Pt(x, pathRow))
	}
	right := func(c *canvas) { c.stamp(target, path, stampRadius, lab) }
	if problem := stampProblem(target, path, right); problem != "" {
		t.Error(problem)
	}
	wrong := func(c *canvas) { c.stamp(target, path, 2*stampRadius, lab) }
	if stampProblem(target, path, wrong) == "" {
		t.Error("the planted stamp that is too wide was not told apart")
	}
	sparse := []image.Point{path[0], path[len(path)-1]}
	joined := func(c *canvas) { c.stamp(target, sparse, stampRadius, lab) }
	if problem := stampProblem(target, path, joined); problem != "" {
		t.Errorf("a stamp of two far points does not fill the run: %s", problem)
	}
}

// errorAcrossThings is the planted wrong error: the same mean, with every
// pixel of the disc counted, whatever it is.
func errorAcrossThings(c *canvas, target *blurred, x, y, radius int) float64 {
	var total float64
	var count int
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if _, lab, found := target.colour(x+dx, y+dy); found &&
				dx*dx+dy*dy <= radius*radius {
				total += ok.Distance(lab, c.at(x+dx, y+dy))
				count++
			}
		}
	}
	return total / float64(count)
}

func TestErrorKeepsToTheThingItIsAskedAbout(t *testing.T) {
	left, right := maths.RGB(0.8, 0.2, 0.2), maths.RGB(0.1, 0.3, 0.9)
	source := imageReference{image.Pt(canvasSide, canvasSide),
		func(x, y int) trace.ReferenceSample {
			if x < edgeSide {
				return imageSurface(splitRegionTwo, splitDepth, left, left)
			}
			return imageSurface(splitRegionNext, splitDepth, right, right)
		}}
	target, err := blur(context.Background(), source, 1)
	if err != nil {
		t.Fatal(err)
	}
	laid := newCanvas(target.size)
	laid.stamp(target, []image.Point{image.Pt(0, 0)}, hugeRadius,
		pigment.Lab(left))
	owned := func(f func(*canvas, *blurred, int, int, int) float64) bool {
		return f(laid, target, edgeProbeX, edgeProbeY, errorRadius) < nearlyZero
	}
	if !owned((*canvas).error) {
		t.Error("the error counted a pixel of another thing")
	}
	if owned(errorAcrossThings) {
		t.Error("the planted error across things was not told apart")
	}
	if got := laid.error(target, edgeSide+errorRadius, edgeProbeY, errorRadius); got < nearlyZero {
		t.Error("the right thing, painted the wrong colour, shows no error")
	}
}

func TestAnUnpaintedCanvasIsPaperAndStampsAreClipped(t *testing.T) {
	grey := maths.Grey(0.5)
	target := flatTarget(t, grey)
	fresh := newCanvas(target.size)
	want := ok.Distance(pigment.Lab(grey), paper)
	if got := fresh.error(target, pathFirst, pathRow, errorRadius); math.Abs(got-want) > nearlyZero {
		t.Errorf("unpainted error is %v, paper distance is %v", got, want)
	}
	fresh.stamp(target, []image.Point{image.Pt(2, 2), image.Pt(-5, -5)},
		stampRadius, pigment.Lab(grey))
	none := newCanvas(target.size)
	none.stamp(target, []image.Point{image.Pt(-5, -5), image.Pt(2, 2)},
		stampRadius, pigment.Lab(grey))
	if slices.Contains(none.set, true) {
		t.Error("a stamp whose seed is off the picture laid paint")
	}
	if !fresh.set[0] {
		t.Error("a stamp running in from off the canvas missed its corner")
	}
	if other := newCanvas(image.Pt(canvasSide+1, canvasSide)); other.error(target, 1, 1, 1) != 0 {
		t.Error("the error of a target of another size is not zero")
	}
	var _ painting.Reference = target
}
