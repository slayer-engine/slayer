package trace

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// turnsMany is how many turns a mean over turns is taken across: picked,
// so the mean of a sixteen-look gather settles within a few thousandths.
const turnsMany = 1024

// referenceLooks is how many still looks a reference gather takes:
// picked, so a window two metres off is sampled to about a thousandth.
const referenceLooks = 4096

// turnedMean is the mean of a point's sky over turnsMany turns of the
// sixteen looks, each turn from its own seed.
func turnedMean(scene *staged, point, normal maths.Vec) maths.Light {
	var sum maths.Light
	for seed := range turnsMany {
		how := gathering{turn: turnOf(uint32(seed)), looks: skyLooks,
			parts: wholeLook}
		sum = sum.Add(scene.skylightBy(point, normal, maths.Grey(1), how))
	}
	return sum.Scale(1.0 / turnsMany)
}

// Turned looks keep the sky's mean: under a rising sky a floor's light,
// averaged over many turns, is the 0.5 (1 + pi/8) the still looks give
// exactly (TestTheSkyIsGatheredByTheCosineToTheNormal). The sky's table
// is a straight line in elevation only below its top row, which a
// turned look can reach, so the mean is held to two thousandths.
func TestTurnedLooksKeepTheSkysMeanOnAFloor(t *testing.T) {
	scene := skyOver(rising{floor: 1, slope: 0.5})
	got := turnedMean(scene, maths.Vec{}, maths.Up).Scale(0.5)
	lightIs(t, "a floor under a rising sky, turned", got,
		maths.Grey(0.5*(1+math.Pi/8)), 2e-3)
}

// openingSteps is how many floor points either side of the middle of a
// roofed floor the opening tests read, and openingStep how far apart
// they are, in metres: picked, from under the opening to three metres
// out, where its copies fall.
const (
	openingSteps = 30
	openingStep  = 0.1
)

// openingError is the most a gather's sky may be off the reference at a
// floor point under the opening, in the sky's own radiance: picked, over
// three and a half spreads of a mean of turnsMany turned gathers.
const openingError = 0.012

// worstUnderTheOpening is the largest amount a gather of the roofed
// floor's sky is off the reference, over the floor points along x.
func worstUnderTheOpening(t *testing.T,
	gather func(*staged, maths.Vec) maths.Light) float64 {
	t.Helper()
	scene := stage(roofed(t, nil), 0)
	reference := gathering{turn: stillTurn, looks: referenceLooks,
		parts: wholeLook}
	worst := 0.0
	for step := -openingSteps; step <= openingSteps; step++ {
		point := maths.V(float64(step)*openingStep, 0, 0)
		want := scene.skylightBy(point, overhead, maths.Grey(1), reference)
		worst = max(worst, math.Abs(gather(scene, point).G-want.G))
	}
	return worst
}

// Under an opening in a roof, the turned looks, averaged over many
// turns, give each floor point the sky a gather of thousands of looks
// gives: the opening's sixteen hard copies blur into one soft patch.
func TestTurnedLooksSoftenAnOpeningsCopies(t *testing.T) {
	worst := worstUnderTheOpening(t, func(scene *staged,
		point maths.Vec) maths.Light {
		return turnedMean(scene, point, overhead)
	})
	if worst > openingError {
		t.Errorf("turned looks are off the reference by %v, more than %v",
			worst, openingError)
	}
}

// Anti: the still looks throw the opening's copies onto the floor, and
// somewhere along it they are off the reference by more than twice the
// bound, which the same reading reports.
func TestStillLooksThrowAnOpeningsCopies(t *testing.T) {
	worst := worstUnderTheOpening(t, func(scene *staged,
		point maths.Vec) maths.Light {
		return scene.skylight(point, overhead, maths.Grey(1))
	})
	if worst <= 2*openingError {
		t.Errorf("still looks are off the reference by %v, under %v",
			worst, 2*openingError)
	}
}

// floorSide is the pixels along a side of the roofed floor's picture:
// picked, enough pixels for the picture's mean to settle.
const floorSide = 64

// floorMean is the mean green of a picture of the roofed floor from
// under its roof: each pixel's look with a pixel of its own, its looks
// turned, or with none, its looks still.
func floorMean(t *testing.T, turned bool) float64 {
	t.Helper()
	scene := stage(roofed(t, nil), 0)
	eye := lookingAt(maths.V(0, 1.8, 1.5), maths.V(0, 0, -0.5))
	lens := film.Pinhole{Wide: 90 * maths.Degree}
	sum := 0.0
	for y := range floorSide {
		for x := range floorSide {
			ray := film.Look(eye, lens, x, y, floorSide, floorSide,
				maths.Band{})
			seen := look{ray: ray, shifted: turned, across: uint32(x),
				down: uint32(y)}
			seen.seed, seen.part, seen.parts = view{side: 1}.parted(x, y)
			sum += float64(shade(scene, seen).G)
		}
	}
	return sum / (floorSide * floorSide)
}

// A floor lit through an opening, drawn with its looks still, as before,
// and turned, as now, keeps its mean brightness to a hundredth.
func TestAFloorDrawnTurnedKeepsItsMean(t *testing.T) {
	still, turned := floorMean(t, false), floorMean(t, true)
	if !(still > 0) || math.Abs(turned-still) > 0.01*still {
		t.Errorf("the floor's mean is %v turned and %v still", turned,
			still)
	}
}

// A picture is drawn the same every time: each ray's turn comes from its
// own pixel, and the same pixel gives the same turn.
func TestATurnedPictureIsDrawnTheSameTwice(t *testing.T) {
	world := roofed(t, nil)
	eye := lookingAt(maths.V(0, 1.8, 1.5), maths.V(0, 0, -0.5))
	lens := film.Pinhole{Wide: 90 * maths.Degree}
	first := sampled(world, eye, lens, 0, 16, 16, 2)
	second := sampled(world, eye, lens, 0, 16, 16, 2)
	if !slices.Equal(first.Pix, second.Pix) {
		t.Error("the same picture drew differently twice")
	}
}

// Anti: two seeds side by side give two turns, so neighbouring pixels
// look at the sky two ways.
func TestNeighbouringSeedsTurnTwoWays(t *testing.T) {
	if turnOf(1) == turnOf(2) {
		t.Errorf("seeds 1 and 2 both turn %v", turnOf(1))
	}
}

// A view of two rays a side gives the four fine pixels of one finished
// pixel one seed and the parts nought to three of four, and the next
// pixel along another seed.
func TestAViewPartsAPixelsRays(t *testing.T) {
	seen := view{side: 2}
	seed, _, _ := seen.parted(0, 0)
	for part, at := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		got, gotPart, parts := seen.parted(at[0], at[1])
		if got != seed || gotPart != part || parts != 4 {
			t.Errorf("fine pixel %v is seed %v part %d of %d, want %v "+
				"part %d of 4", at, got, gotPart, parts, seed, part)
		}
	}
	if next, _, _ := seen.parted(2, 0); next == seed {
		t.Error("the next pixel along has the same seed")
	}
}

// Still, the four parts of a pixel's looks are one spiral of sixty-four:
// their mean is the gather of sixty-four still looks, to rounding.
func TestAPixelsPartsAreOneSpiral(t *testing.T) {
	scene := skyOver(wayLit{})
	normal := maths.V(0.6, 0.8, 0)
	var parted maths.Light
	for part := range 4 {
		how := gathering{turn: stillTurn, looks: skyLooks, part: part,
			parts: 4}
		parted = parted.Add(scene.skylightBy(maths.Vec{}, normal,
			maths.Grey(1), how))
	}
	whole := scene.skylightBy(maths.Vec{}, normal, maths.Grey(1),
		gathering{turn: stillTurn, looks: 4 * skyLooks, parts: wholeLook})
	lightIs(t, "four parts against sixty-four looks", parted.Scale(0.25),
		whole, 1e-12)
}

// spreadSeeds is how many pixels the spread of a gather is read over.
const spreadSeeds = 256

// pixelSpread is the standard deviation of the green of a floor's sky
// under a sky lit by the way it is looked at, over spreadSeeds pixels,
// each pixel's light from gathers.
func pixelSpread(gathers func(seed uint32) maths.Light) float64 {
	sum, squares := 0.0, 0.0
	for seed := range spreadSeeds {
		green := gathers(uint32(seed)).G
		sum += green
		squares += green * green
	}
	mean := sum / spreadSeeds
	return math.Sqrt(squares/spreadSeeds - mean*mean)
}

// pixelOfFour is a floor's sky as a pixel of four rays gathers it: by
// parts of one turn, or, parted false, each ray by its own turn.
func pixelOfFour(scene *staged, seed uint32, parted bool) maths.Light {
	var sum maths.Light
	for ray := range 4 {
		how := gathering{turn: turnOf(seed), looks: skyLooks, part: ray,
			parts: 4}
		if !parted {
			how = gathering{turn: turnOf(seed*4 + uint32(ray)),
				looks: skyLooks, parts: wholeLook}
		}
		sum = sum.Add(scene.skylightBy(maths.Vec{}, maths.Up,
			maths.Grey(1), how))
	}
	return sum.Scale(0.25)
}

// Open ground: a pixel of four rays that take parts of one turn varies
// from pixel to pixel by under a third of what one ray's sixteen looks
// do, where four rays turned each their own way only halve it.
func TestAPixelsPartsAreEvenerThanItsRays(t *testing.T) {
	scene := skyOver(wayLit{})
	one := pixelSpread(func(seed uint32) maths.Light {
		return scene.skylightBy(maths.Vec{}, maths.Up, maths.Grey(1),
			gathering{turn: turnOf(seed), looks: skyLooks,
				parts: wholeLook})
	})
	parted := pixelSpread(func(seed uint32) maths.Light {
		return pixelOfFour(scene, seed, true)
	})
	apart := pixelSpread(func(seed uint32) maths.Light {
		return pixelOfFour(scene, seed, false)
	})
	if !(one > 0) || parted > one/3 {
		t.Errorf("a pixel's parts spread %v, one ray %v", parted, one)
	}
	if apart <= one/3 {
		t.Errorf("four rays apart spread %v, one ray %v", apart, one)
	}
}

// A look with a pixel but no parts takes the still looks, and not a
// share of nought looks.
func TestALookWithNoPartsTakesTheStillLooks(t *testing.T) {
	scene := skyOver(even(skyBlue))
	if got := scene.gatheringOf(look{shifted: true}); got != stillGathering {
		t.Errorf("a look with no parts gathers %+v", got)
	}
}
