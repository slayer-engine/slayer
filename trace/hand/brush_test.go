package hand

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"pgregory.net/rapid"

	"github.com/slayer-engine/scrith/maths"
)

const (
	// softWash and firmEdge are the study's two settings of each control.
	softHardness, firmHardness = 0.17, 0.78
	softSplay, firmSplay       = 0.68, 0.21
	softDensity, firmDensity   = 0.55, 0.82
	softRim, firmRim           = 0.23, 0.64
	softWobble                 = 0.20

	// scanStep is how finely a test walks across a stroke.
	scanStep = 0.002
	// scanReach is how far across, in radii, a test walks.
	scanReach = 2.5
	// middle is the mid-stroke, along the path.
	middle = 0.5
	// rimAcross is where, at mid-stroke with no splay, the rim is thickest.
	rimAcross = 1 - rimCentre
	// maxThicknessBound is the most thickness a mark of density one can
	// have: one, plus a full rim, times the grain's most settling.
	maxThicknessBound = 2 * 1.11
	// differenceStep is the step of the finite difference of height.
	differenceStep = 1e-5
	// differenceTolerance is how near slope must be to the difference.
	differenceTolerance = 1e-4
	// planted samples is how many footprints a planted brush is tried on.
	plantedSamples = 4000
	// reach bounds the random footprint's local point, and across.
	localReach, acrossReach, lengthReach = 1e4, 5.0, 50.0
)

// controls are a brush's six settings.
type controls struct {
	hardness, splay, density, rim, tooth, wobble float64
}

// maker builds a brush from controls. The real one is watercolorBrush;
// a planted one is wrong on purpose.
type maker func(controls) brush

// genuine is watercolorBrush, as a maker.
func genuine(c controls) brush {
	return watercolorBrush(c.hardness, c.splay, c.density, c.rim, c.tooth,
		c.wobble)
}

// brushRule is one rule of a brush. It returns what it saw wrong.
type brushRule func(build maker) error

// plantedBrush is a wrong maker that one rule must refuse.
type plantedBrush struct {
	name  string
	build maker
}

// holds runs a rule against the real brush, which must pass, and against
// each planted wrong one, each of which must fail it.
func holds(t *testing.T, rule brushRule, wrong ...plantedBrush) {
	t.Helper()
	if err := rule(genuine); err != nil {
		t.Errorf("watercolorBrush: %v", err)
	}
	for _, bad := range wrong {
		if rule(bad.build) == nil {
			t.Errorf("planted %q was not caught", bad.name)
		}
	}
}

// wrapped plants a wrong brush: the real one, with its footprint or its
// mark meddled with.
func wrapped(name string, meddle func(c controls, f footprint, m mark,
	inner brush) mark) plantedBrush {
	return plantedBrush{name, func(c controls) brush {
		inner := genuine(c)
		return func(f footprint) mark { return meddle(c, f, inner(f), inner) }
	}}
}

// ignoring plants a wrong maker that replaces one control.
func ignoring(name string, change func(*controls)) plantedBrush {
	return plantedBrush{name, func(c controls) brush {
		change(&c)
		return genuine(c)
	}}
}

// plain is a footprint at mid-stroke, the given distance across, over a
// local point of no consequence.
func plain(across float64) footprint {
	f := footprint{along: middle, across: across, length: 4,
		local: maths.Vec{X: 0.31, Y: 0.77, Z: 0.13}, seed: 7}
	f.tooth = toothAt(f.local)
	return f
}

// bare is a set of controls with only the named ones set: none of tooth,
// wobble, rim or splay unless the test says.
func bare(hardness, density float64) controls {
	return controls{hardness: hardness, density: density}
}

// fall is the steepest drop in cover between two steps across.
func fall(b brush) float64 {
	steepest := 0.0
	for a := 0.0; a < scanReach; a += scanStep {
		drop := b(plain(a)).cover - b(plain(a+scanStep)).cover
		steepest = max(steepest, drop)
	}
	return steepest
}

// extent is the farthest across at which a stroke still covers.
func extent(b brush) float64 {
	far := 0.0
	for a := 0.0; a < scanReach; a += scanStep {
		if b(plain(a)).cover > 0 {
			far = a
		}
	}
	return far
}

// TestHarderIsASharperFallAtTheEdge proves a harder brush's cover falls
// more steeply at the edge.
func TestHarderIsASharperFallAtTheEdge(t *testing.T) {
	rule := func(build maker) error {
		soft, firm := fall(build(bare(softHardness, 1))),
			fall(build(bare(firmHardness, 1)))
		if firm <= soft {
			return fmt.Errorf("hardness %v falls %v, %v falls %v",
				firmHardness, firm, softHardness, soft)
		}
		return nil
	}
	holds(t, rule, ignoring("ignores hardness", func(c *controls) {
		c.hardness = middle
	}), ignoring("harder is softer", func(c *controls) {
		c.hardness = 1 - c.hardness
	}))
}

// TestMoreSplayIsWiderAtMidStroke proves a brush with more splay covers
// farther across at the middle of a stroke.
func TestMoreSplayIsWiderAtMidStroke(t *testing.T) {
	rule := func(build maker) error {
		narrow := extent(build(controls{splay: firmSplay, density: 1}))
		wide := extent(build(controls{splay: softSplay, density: 1}))
		if wide <= narrow {
			return fmt.Errorf("splay %v reaches %v, %v reaches %v",
				softSplay, wide, firmSplay, narrow)
		}
		return nil
	}
	holds(t, rule, ignoring("ignores splay", func(c *controls) {
		c.splay = middle
	}), ignoring("more splay narrows", func(c *controls) {
		c.splay = 1 - c.splay
	}))
}

// TestMoreDensityIsMoreThicknessPerCover proves density scales the
// thickness each unit of cover carries, and leaves cover alone.
func TestMoreDensityIsMoreThicknessPerCover(t *testing.T) {
	rule := func(build maker) error {
		thin := build(bare(middle, softDensity))(plain(middle))
		thick := build(bare(middle, firmDensity))(plain(middle))
		if thin.cover != thick.cover || thin.cover == 0 {
			return fmt.Errorf("cover %v and %v", thin.cover, thick.cover)
		}
		if thick.thickness/thick.cover <= thin.thickness/thin.cover {
			return fmt.Errorf("per cover %v at %v, %v at %v",
				thick.thickness/thick.cover, firmDensity,
				thin.thickness/thin.cover, softDensity)
		}
		return nil
	}
	holds(t, rule, ignoring("ignores density", func(c *controls) {
		c.density = middle
	}), wrapped("density thins cover", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.cover *= c.density
		return m
	}))
}

// TestMoreRimIsMoreThicknessNearTheEdge proves a rim thickens the brush
// near its edge, with cover unchanged.
func TestMoreRimIsMoreThicknessNearTheEdge(t *testing.T) {
	rule := func(build maker) error {
		faint := build(controls{rim: softRim, density: 1})(plain(rimAcross))
		strong := build(controls{rim: firmRim, density: 1})(plain(rimAcross))
		if faint.cover != strong.cover || faint.cover == 0 {
			return fmt.Errorf("cover %v and %v", faint.cover, strong.cover)
		}
		if strong.thickness <= faint.thickness {
			return fmt.Errorf("thickness %v at rim %v, %v at %v",
				strong.thickness, firmRim, faint.thickness, softRim)
		}
		return nil
	}
	holds(t, rule, ignoring("ignores rim", func(c *controls) {
		c.rim = middle
	}), wrapped("rim moves cover", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.cover = min(1, m.cover*(1+c.rim))
		return m
	}))
}

// TestToothIsFixedToTheSurface proves tooth is the surface's grain at a
// point, through toothAt, and nothing of the stroke: the same point gets
// the same mark from any stroke, another point another mark, and with no
// tooth no point matters.
func TestToothIsFixedToTheSurface(t *testing.T) {
	here := plain(middle)
	elsewhere := here
	elsewhere.local = maths.Vec{X: 5.2, Y: -1.4, Z: 2.9}
	elsewhere.tooth = toothAt(elsewhere.local)
	otherStroke := here
	otherStroke.seed, otherStroke.along, otherStroke.length = 99, middle, 9
	rule := func(build maker) error {
		toothy := build(controls{tooth: 1, density: 1})
		if toothy(here) != toothy(otherStroke) {
			return fmt.Errorf("the same point differs between strokes")
		}
		if toothy(here) == toothy(elsewhere) {
			return fmt.Errorf("two points have the same tooth")
		}
		smooth := build(controls{density: 1})
		if smooth(here) != smooth(elsewhere) {
			return fmt.Errorf("with no tooth, the point matters")
		}
		return nil
	}
	holds(t, rule, wrapped("tooth by stroke", func(c controls, f footprint,
		m mark, inner brush) mark {
		f.tooth = toothAt(maths.Vec{X: float64(f.seed), Y: 1, Z: 1})
		return inner(f)
	}), wrapped("tooth ignores place", func(c controls, f footprint, m mark,
		inner brush) mark {
		f.tooth = toothAt(maths.Vec{})
		return inner(f)
	}), ignoring("tooth always on", func(c *controls) { c.tooth = 1 }))
}

// grainAt is a function from a point to a grain, as toothAt is.
type grainAt func(maths.Vec) float64

// grainSteps is how many points a test of toothAt tries along a line.
const grainSteps = 2000

// TestToothAtIsTheSurfacesGrain proves toothAt is in [0, 1] at every point
// tried, is the same each time, and is not one value everywhere.
func TestToothAtIsTheSurfacesGrain(t *testing.T) {
	rule := func(grain grainAt) error {
		low, high := math.Inf(1), math.Inf(-1)
		for i := range grainSteps {
			point := maths.Vec{X: float64(i) * 0.0137, Y: -1.3, Z: 0.4}
			value := grain(point)
			if !(value >= 0 && value <= 1) {
				return fmt.Errorf("grain %v at %v is out of range", value, point)
			}
			if value != grain(point) {
				return fmt.Errorf("grain at %v is not the same twice", point)
			}
			low, high = min(low, value), max(high, value)
		}
		if high-low < 0.1 {
			return fmt.Errorf("grain only spans %v to %v", low, high)
		}
		return nil
	}
	if err := rule(toothAt); err != nil {
		t.Errorf("toothAt: %v", err)
	}
	flat := func(maths.Vec) float64 { return grainMiddle }
	loose := func(point maths.Vec) float64 { return 2 * toothAt(point) }
	for name, wrong := range map[string]grainAt{"flat": flat,
		"unbounded": loose} {
		if rule(wrong) == nil {
			t.Errorf("planted %q was not caught", name)
		}
	}
}

// TestWobbleIsSeeded proves the same seed gives the same edge and another
// seed another, and that with no wobble the seed does not matter.
func TestWobbleIsSeeded(t *testing.T) {
	one, same, other := plain(rimAcross), plain(rimAcross), plain(rimAcross)
	one.along, same.along, other.along = 0.37, 0.37, 0.37
	other.seed = 1234
	rule := func(build maker) error {
		wobbly := build(controls{wobble: softWobble, density: 1})
		if wobbly(one) != wobbly(same) {
			return fmt.Errorf("the same seed gave two edges")
		}
		if wobbly(one) == wobbly(other) {
			return fmt.Errorf("two seeds gave one edge")
		}
		still := build(controls{density: 1})
		if still(one) != still(other) {
			return fmt.Errorf("with no wobble, the seed matters")
		}
		return nil
	}
	holds(t, rule, wrapped("unseeded", func(c controls, f footprint, m mark,
		inner brush) mark {
		f.seed = 0
		return inner(f)
	}), ignoring("ignores wobble", func(c *controls) { c.wobble = 0 }),
		ignoring("wobble always on", func(c *controls) { c.wobble = softWobble }))
}

// dice draws numbers for a property, from rapid or from a plain stream.
type dice interface {
	number(low, high float64) float64
	word() uint64
}

// rapidDice draws from rapid, which shrinks a failure.
type rapidDice struct{ test *rapid.T }

func (d rapidDice) number(low, high float64) float64 {
	return rapid.Float64Range(low, high).Draw(d.test, "number")
}

func (d rapidDice) word() uint64 { return rapid.Uint64().Draw(d.test, "word") }

// streamDice draws from a seeded stream, to try a planted brush.
type streamDice struct{ stream *rand.Rand }

func (d streamDice) number(low, high float64) float64 {
	return low + (high-low)*d.stream.Float64()
}

func (d streamDice) word() uint64 { return d.stream.Uint64() }

// drawn is a set of controls and a footprint, drawn. Density is zero one
// time in four, since zero is the case that changes the rule.
func drawn(d dice) (controls, footprint) {
	c := controls{hardness: d.number(0, 1), splay: d.number(0, 1),
		density: d.number(0, 1), rim: d.number(0, 1), tooth: d.number(0, 1),
		wobble: d.number(0, 1)}
	if d.number(0, 1) < 0.25 {
		c.density = 0
	}
	f := footprint{along: d.number(-0.5, 1.5),
		across: d.number(-acrossReach, acrossReach),
		length: d.number(0, lengthReach),
		local: maths.Vec{X: d.number(-localReach, localReach),
			Y: d.number(-localReach, localReach),
			Z: d.number(-localReach, localReach)}, seed: d.word()}
	f.tooth = toothAt(f.local)
	return c, f
}

// law is a rule about one footprint of one brush.
type law func(c controls, f footprint, b brush) error

// lawful runs a law over rapid's footprints against the real brush, and
// over a fixed stream of footprints against each planted brush, which must
// each fail it at least once.
func lawful(t *testing.T, rule law, wrong ...plantedBrush) {
	t.Helper()
	rapid.Check(t, func(test *rapid.T) {
		c, f := drawn(rapidDice{test})
		if err := rule(c, f, genuine(c)); err != nil {
			test.Fatalf("%+v at %+v: %v", c, f, err)
		}
	})
	for _, bad := range wrong {
		stream := streamDice{rand.New(rand.NewPCG(1, 2))}
		caught := false
		for range plantedSamples {
			c, f := drawn(stream)
			caught = caught || rule(c, f, bad.build(c)) != nil
		}
		if !caught {
			t.Errorf("planted %q was not caught", bad.name)
		}
	}
}

// sane returns what is wrong with a mark that must be finite and in range.
func sane(m mark) error {
	for _, n := range []float64{m.cover, m.thickness, m.height, m.slope} {
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return fmt.Errorf("not finite: %+v", m)
		}
	}
	if m.cover < 0 || m.cover > 1 || m.thickness < 0 ||
		m.thickness > maxThicknessBound || m.height < 0 {
		return fmt.Errorf("out of range: %+v", m)
	}
	return nil
}

// TestEveryMarkIsFiniteInRangeAndPure proves, for any footprint, even
// ones that are no number, a mark is finite and in range, and the same
// footprint always gives the same mark.
func TestEveryMarkIsFiniteInRangeAndPure(t *testing.T) {
	rule := func(c controls, f footprint, b brush) error {
		if err := sane(b(f)); err != nil {
			return err
		}
		if b(f) != b(f) {
			return fmt.Errorf("two calls differ")
		}
		return nil
	}
	lawful(t, rule, wrapped("cover past one", func(c controls, f footprint,
		m mark, _ brush) mark {
		m.cover *= 2
		return m
	}), wrapped("negative thickness", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.thickness = -m.thickness
		return m
	}), wrapped("not a number", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.height = m.height / (m.cover - m.cover)
		return m
	}))
	notNumbers := []footprint{
		{along: math.NaN()}, {across: math.NaN()}, {across: math.Inf(1)},
		{local: maths.Vec{X: math.NaN()}}, {local: maths.Vec{Y: math.Inf(-1)}},
		{length: math.NaN()}, {along: math.Inf(1), across: 0.2},
		{tooth: math.NaN()}, {tooth: math.Inf(1)},
	}
	b := watercolorBrush(middle, middle, 1, middle, 1, middle)
	for _, f := range notNumbers {
		if err := sane(b(f)); err != nil {
			t.Errorf("%+v: %v", f, err)
		}
	}
}

// TestSlopeIsHeightsDerivativeAcross proves slope is the derivative of
// height across the stroke, checked by a central difference.
func TestSlopeIsHeightsDerivativeAcross(t *testing.T) {
	rule := func(c controls, f footprint, b brush) error {
		f.along = min(1, max(0, f.along))
		f.across = math.Mod(f.across, 1.5)
		up, down := f, f
		up.across += differenceStep
		down.across -= differenceStep
		want := (b(up).height - b(down).height) / (2 * differenceStep)
		got := b(f).slope
		if math.Abs(got-want) > differenceTolerance*(1+math.Abs(want)) {
			return fmt.Errorf("slope %v, difference %v", got, want)
		}
		return nil
	}
	lawful(t, rule, wrapped("slope flipped", func(c controls, f footprint,
		m mark, _ brush) mark {
		m.slope = -m.slope
		return m
	}), wrapped("slope doubled", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.slope *= 2
		return m
	}), wrapped("no slope", func(c controls, f footprint, m mark,
		_ brush) mark {
		m.slope = 0
		return m
	}))
}

// TestAGlazingBrushNeverMixesKinds proves any mark with cover has
// thickness, unless density is zero, when every mark is flat.
func TestAGlazingBrushNeverMixesKinds(t *testing.T) {
	rule := func(c controls, f footprint, b brush) error {
		m := b(f)
		if c.density == 0 && m.thickness != 0 {
			return fmt.Errorf("density zero, thickness %v", m.thickness)
		}
		if c.density > 0 && m.cover > 0 && m.thickness <= 0 {
			return fmt.Errorf("cover %v with no thickness", m.cover)
		}
		return nil
	}
	lawful(t, rule, wrapped("thin edge goes flat", func(c controls, f footprint,
		m mark, _ brush) mark {
		if m.cover < 0.1 {
			m.thickness = 0
		}
		return m
	}), wrapped("density zero still thick", func(c controls, f footprint,
		m mark, _ brush) mark {
		if c.density == 0 && m.cover > 0 {
			m.thickness = 1
		}
		return m
	}))
}

// TestTheBrushAllocatesNothing proves a call allocates nothing.
func TestTheBrushAllocatesNothing(t *testing.T) {
	b := watercolorBrush(middle, middle, 1, middle, 1, middle)
	f := plain(middle)
	if got := testing.AllocsPerRun(100, func() { b(f) }); got != 0 {
		t.Errorf("%v allocations per call", got)
	}
}

// markSink keeps a benchmark's marks from being optimised away.
var markSink mark

// BenchmarkWatercolorBrush is one brush call, at the study's soft values,
// over footprints that move so the noise is not a constant.
func BenchmarkWatercolorBrush(b *testing.B) {
	brushed := watercolorBrush(softHardness, softSplay, softDensity, softRim,
		1, softWobble)
	f := plain(middle)
	b.ReportAllocs()
	for i := range b.N {
		f.across = float64(i&255) / 128
		f.along = float64(i&63) / 64
		f.tooth = float64(i&1023) / 1024
		markSink = brushed(f)
	}
}
