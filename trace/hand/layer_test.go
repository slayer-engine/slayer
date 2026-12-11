package hand

import (
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

const (
	// chartName is the watercolor chart the layer tests draw from.
	chartName = "wn-professional-water-colour"
	// yellowName and blueName are two of its washes.
	yellowName = "2/left/1/1/wash"
	blueName   = "2/left/3/9/wash"
	// thinBlue is the thickness of the blue glaze over yellow.
	thinBlue = 0.3
	// body is the thickness of a full stroke in these tests.
	body = 1.0
)

// property is one rule of a composer. It returns what it saw wrong.
type property func(compose composer) error

// planted is a wrong composer that one property must refuse.
type planted struct {
	name    string
	compose composer
}

// wash resolves one wash of the chart as a layer.
func wash(t testing.TB, name string) layer {
	t.Helper()
	l, err := layerOf(pigment.Mix{Palette: chartName,
		Parts: []pigment.Part{{Name: name, Concentration: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// stackColour lays a deposit over a background as the paint stack does,
// through pigment.Layer.
func stackColour(d trace.Deposit, background maths.Light) maths.Light {
	film := d.Reflectance
	if d.Thickness > 0 {
		film = pigment.Layer(d.Absorption, d.Scatter, d.Thickness, background)
	}
	return background.Scale(1 - d.Cover).Add(film.Scale(d.Cover))
}

// check runs a property against glaze, which must pass, and against each
// planted wrong composer, each of which must fail it.
func check(t *testing.T, rule property, wrong ...planted) {
	t.Helper()
	if err := rule(glaze); err != nil {
		t.Errorf("glaze: %v", err)
	}
	for _, bad := range wrong {
		if rule(bad.compose) == nil {
			t.Errorf("planted %q was not caught", bad.name)
		}
	}
}

// replaces is a wrong composer: the later stroke wipes what was beneath.
func replaces(_ trace.Deposit, paint layer, m mark) trace.Deposit {
	return trace.Deposit{Reflectance: paint.reflectance, Cover: m.cover,
		Absorption: paint.absorption, Scatter: paint.scatter,
		Thickness: m.thickness}
}

// ignoresCover is a wrong composer: it adds thickness whatever the cover.
func ignoresCover(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
	beneath.Thickness += m.thickness
	return beneath
}

// TestGlazeZeroCoverLeavesBeneathBitForBit proves a mark with no cover
// changes nothing beneath it.
func TestGlazeZeroCoverLeavesBeneathBitForBit(t *testing.T) {
	blue := wash(t, blueName)
	beneath := trace.Deposit{Reflectance: maths.RGB(0.1, 0.2, 0.3), Cover: 0.7,
		Absorption: maths.RGB(1, 2, 3), Scatter: maths.Grey(1), Thickness: 0.6,
		Height: 0.01}
	rule := func(compose composer) error {
		got := compose(beneath, blue, mark{cover: 0, thickness: body})
		if got != beneath {
			return fmt.Errorf("got %+v, want %+v", got, beneath)
		}
		return nil
	}
	check(t, rule, planted{"ignores cover", ignoresCover},
		planted{"replaces", replaces})
}

// TestGlazeLeavesReliefToTheIndex proves glaze passes the beneath's height
// and normal through, whatever height and slope the mark carries.
func TestGlazeLeavesReliefToTheIndex(t *testing.T) {
	blue := wash(t, blueName)
	beneath := trace.Deposit{Cover: 1, Height: 0.02, Normal: maths.Vec{Z: 1}}
	rule := func(compose composer) error {
		got := compose(beneath, blue,
			mark{cover: 1, thickness: body, height: 3, slope: 2})
		if got.Height != beneath.Height || got.Normal != beneath.Normal {
			return fmt.Errorf("relief changed: %+v", got)
		}
		return nil
	}
	lifts := func(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
		out := glaze(beneath, paint, m)
		out.Height += m.height
		return out
	}
	check(t, rule, planted{"lifts", lifts})
}

// TestGlazeTwoEqualStrokesDoubleTheThicknessAndDarken proves overlaps add
// thickness, and a thicker glaze of the same paint is darker.
func TestGlazeTwoEqualStrokesDoubleTheThicknessAndDarken(t *testing.T) {
	blue := wash(t, blueName)
	stroke := mark{cover: 1, thickness: body}
	white := maths.Grey(1)
	rule := func(compose composer) error {
		one := compose(trace.Deposit{}, blue, stroke)
		two := compose(one, blue, stroke)
		if two.Thickness != 2*one.Thickness {
			return fmt.Errorf("thickness %v, want %v", two.Thickness,
				2*one.Thickness)
		}
		darker := stackColour(two, white).Luminance() <
			stackColour(one, white).Luminance()
		if !darker {
			return fmt.Errorf("two strokes are not darker than one")
		}
		return nil
	}
	check(t, rule, planted{"replaces", replaces})
}

// TestGlazePartialCoverConservesPaint proves two half-covering strokes
// share their paint over the joined cover instead of adding it twice.
func TestGlazePartialCoverConservesPaint(t *testing.T) {
	blue := wash(t, blueName)
	half := mark{cover: 0.5, thickness: body}
	rule := func(compose composer) error {
		two := compose(compose(trace.Deposit{}, blue, half), blue, half)
		if math.Abs(two.Cover-0.75) > 1e-15 {
			return fmt.Errorf("cover %v, want 0.75", two.Cover)
		}
		if want := 1 / 0.75; math.Abs(two.Thickness-want) > 1e-12 {
			return fmt.Errorf("thickness %v, want %v", two.Thickness, want)
		}
		return nil
	}
	check(t, rule, planted{"ignores cover", ignoresCover},
		planted{"replaces", replaces})
}

// TestGlazeThinBlueOverYellowTurnsGreen proves a thin glaze of blue over
// yellow gives green through the stack's own pigment.Layer, where blue
// alone gives blue.
func TestGlazeThinBlueOverYellowTurnsGreen(t *testing.T) {
	yellow, blue := wash(t, yellowName), wash(t, blueName)
	rule := func(compose composer) error {
		stack := compose(trace.Deposit{}, yellow, mark{cover: 1, thickness: body})
		stack = compose(stack, blue, mark{cover: 1, thickness: thinBlue})
		got := stackColour(stack, maths.Grey(1))
		if got.G <= got.R || got.G <= got.B {
			return fmt.Errorf("not green: %+v", got)
		}
		return nil
	}
	check(t, rule, planted{"replaces", replaces})
}

// TestGlazeZeroThicknessLaysReflectance proves a mark of no thickness
// lays the layer's reflectance by cover, and not black.
func TestGlazeZeroThicknessLaysReflectance(t *testing.T) {
	yellow := wash(t, yellowName)
	black := func(_ trace.Deposit, _ layer, m mark) trace.Deposit {
		return trace.Deposit{Cover: m.cover}
	}
	rule := func(compose composer) error {
		got := compose(trace.Deposit{}, yellow, mark{cover: 0.4})
		if got.Reflectance != yellow.reflectance || got.Cover != 0.4 ||
			got.Thickness != 0 {
			return fmt.Errorf("got %+v", got)
		}
		return nil
	}
	check(t, rule, planted{"black", black})
}

// TestGlazeFlatBeneathUnderThickMark proves a thick mark over a flat
// colour carries the mark's own optics, the flat colour having no
// thickness to weigh, and the thickness shared over the joined cover.
func TestGlazeFlatBeneathUnderThickMark(t *testing.T) {
	yellow, blue := wash(t, yellowName), wash(t, blueName)
	flat := trace.Deposit{Reflectance: yellow.reflectance, Cover: 1}
	keeps := func(beneath trace.Deposit, _ layer, _ mark) trace.Deposit {
		return beneath
	}
	rule := func(compose composer) error {
		got := compose(flat, blue, mark{cover: 0.5, thickness: body})
		if got.Absorption != blue.absorption || got.Scatter != blue.scatter {
			return fmt.Errorf("optics are not the mark's: %+v", got)
		}
		if got.Thickness != 0.5 || got.Cover != 1 {
			return fmt.Errorf("thickness %v cover %v", got.Thickness, got.Cover)
		}
		return nil
	}
	check(t, rule, planted{"keeps the flat", keeps})
}

// TestGlazeThickBeneathUnderFlatMark proves a flat mark over a thick film
// lays its reflectance and drops the film, one deposit holding one kind.
func TestGlazeThickBeneathUnderFlatMark(t *testing.T) {
	yellow, blue := wash(t, yellowName), wash(t, blueName)
	thick := glaze(trace.Deposit{}, blue, mark{cover: 1, thickness: body})
	keeps := func(beneath trace.Deposit, _ layer, _ mark) trace.Deposit {
		return beneath
	}
	rule := func(compose composer) error {
		got := compose(thick, yellow, mark{cover: 1})
		if got.Thickness != 0 || got.Reflectance != yellow.reflectance ||
			got.Cover != 1 {
			return fmt.Errorf("got %+v", got)
		}
		return nil
	}
	check(t, rule, planted{"keeps the film", keeps})
}

// TestGlazeFlatOverFlatComposesByCover proves two flat marks compose as
// the stack would lay them one after the other over any background.
func TestGlazeFlatOverFlatComposesByCover(t *testing.T) {
	yellow, blue := wash(t, yellowName), wash(t, blueName)
	background := maths.RGB(0.5, 0.4, 0.3)
	first, second := mark{cover: 0.6}, mark{cover: 0.5}
	wrongOrder := func(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
		out := glaze(beneath, paint, m)
		out.Reflectance = paint.reflectance
		return out
	}
	rule := func(compose composer) error {
		got := stackColour(compose(compose(trace.Deposit{}, yellow, first),
			blue, second), background)
		one := stackColour(trace.Deposit{Reflectance: yellow.reflectance,
			Cover: first.cover}, background)
		want := stackColour(trace.Deposit{Reflectance: blue.reflectance,
			Cover: second.cover}, one)
		if gap := got.Add(want.Scale(-1)); math.Abs(gap.R)+math.Abs(gap.G)+
			math.Abs(gap.B) > 1e-12 {
			return fmt.Errorf("got %+v, want %+v", got, want)
		}
		return nil
	}
	check(t, rule, planted{"top only", wrongOrder})
}

// intensity is a wrong or right intensified, as a function.
type intensity func(l layer, by float64) layer

// drifting is a wrong intensity: close to right, but it drifts at one.
func drifting(l layer, by float64) layer {
	l.absorption = l.absorption.Scale(1 + 1e-12)
	return l
}

// scalesAll is a wrong intensity: it scales every channel and so moves
// the mean as well as the spread.
func scalesAll(l layer, by float64) layer {
	l.absorption = l.absorption.Scale(by)
	return l
}

// checkIntensity runs a rule against the method and each wrong version.
func checkIntensity(t *testing.T, rule func(intensity) error,
	wrong ...intensity) {
	t.Helper()
	method := func(l layer, by float64) layer { return l.intensified(by) }
	if err := rule(method); err != nil {
		t.Errorf("intensified: %v", err)
	}
	for index, bad := range wrong {
		if rule(bad) == nil {
			t.Errorf("planted intensity %d was not caught", index)
		}
	}
}

// TestIntensifiedOneChangesNothing proves intensity one is the identity,
// bit for bit.
func TestIntensifiedOneChangesNothing(t *testing.T) {
	l := wash(t, blueName)
	checkIntensity(t, func(f intensity) error {
		if got := f(l, 1); got != l {
			return fmt.Errorf("got %+v, want %+v", got, l)
		}
		return nil
	}, drifting)
}

// TestIntensifiedSpreadsAbsorptionFromTheMean proves intensity above one
// moves each channel away from the mean and keeps the mean.
func TestIntensifiedSpreadsAbsorptionFromTheMean(t *testing.T) {
	l := layer{absorption: maths.RGB(0.5, 1, 1.5), scatter: maths.Grey(1),
		reflectance: maths.Grey(0.5)}
	checkIntensity(t, func(f intensity) error {
		got := f(l, 2).absorption
		want := maths.RGB(0, 1, 2)
		if gap := got.Add(want.Scale(-1)); math.Abs(gap.R)+math.Abs(gap.G)+
			math.Abs(gap.B) > 1e-12 {
			return fmt.Errorf("got %+v, want %+v", got, want)
		}
		if f(l, 2).scatter != l.scatter || f(l, 2).reflectance != l.reflectance {
			return fmt.Errorf("scatter or reflectance moved")
		}
		return nil
	}, scalesAll)
}

// TestIntensifiedHoldsAbsorptionAtZero proves a strong intensity never
// gives a channel negative absorption.
func TestIntensifiedHoldsAbsorptionAtZero(t *testing.T) {
	l := layer{absorption: maths.RGB(0.1, 1, 1.9)}
	unclamped := func(l layer, by float64) layer {
		mean := (l.absorption.R + l.absorption.G + l.absorption.B) / channels
		spread := func(a float64) float64 { return mean + by*(a-mean) }
		l.absorption = maths.RGB(spread(l.absorption.R), spread(l.absorption.G),
			spread(l.absorption.B))
		return l
	}
	checkIntensity(t, func(f intensity) error {
		got := f(l, 10).absorption
		if got.R != 0 || got.G != 1 || got.B < 0 {
			return fmt.Errorf("got %+v", got)
		}
		return nil
	}, unclamped)
}

// TestLayerOfResolvesAMix proves a layer holds the mix's optics and
// reflectance, and a pure pigment's reflectance is its own colour.
func TestLayerOfResolvesAMix(t *testing.T) {
	mix := pigment.Mix{Palette: chartName, Parts: []pigment.Part{
		{Name: yellowName, Concentration: 1}, {Name: blueName, Concentration: 2}}}
	got, err := layerOf(mix)
	if err != nil {
		t.Fatal(err)
	}
	absorption, scatter, _ := mix.Optics()
	reflectance, _ := mix.Reflectance()
	if got.absorption != absorption || got.scatter != scatter ||
		got.reflectance != reflectance {
		t.Errorf("got %+v", got)
	}
	palette, _ := pigment.Lookup(chartName)
	pure := wash(t, blueName)
	if pure.reflectance != palette.NearestLight(pure.reflectance) {
		t.Errorf("a pure pigment's reflectance is not a swatch's colour")
	}
}

// TestLayerOfRefuses proves the refusals Optics and Reflectance give.
func TestLayerOfRefuses(t *testing.T) {
	part := func(name string, amount float64) []pigment.Part {
		return []pigment.Part{{Name: name, Concentration: amount}}
	}
	cases := map[string]pigment.Mix{
		"unknown palette":  {Palette: "nowhere", Parts: part(blueName, 1)},
		"unknown pigment":  {Palette: chartName, Parts: part("none", 1)},
		"negative":         {Palette: chartName, Parts: part(blueName, -1)},
		"not a number":     {Palette: chartName, Parts: part(blueName, math.NaN())},
		"total of zero":    {Palette: chartName, Parts: part(blueName, 0)},
		"no parts at all":  {Palette: chartName},
		"infinite amounts": {Palette: chartName, Parts: part(blueName, math.Inf(1))},
	}
	swallows := func(mix pigment.Mix) (layer, error) {
		absorption, scatter, _ := mix.Optics()
		reflectance, _ := mix.Reflectance()
		return layer{absorption, scatter, reflectance}, nil
	}
	refusesAll := func(resolve func(pigment.Mix) (layer, error)) error {
		for name, mix := range cases {
			if _, err := resolve(mix); err == nil {
				return fmt.Errorf("%s: no refusal", name)
			}
		}
		return nil
	}
	if err := refusesAll(layerOf); err != nil {
		t.Error(err)
	}
	if refusesAll(swallows) == nil {
		t.Error("planted swallowing version was not caught")
	}
}

// BenchmarkGlaze measures one glaze of a thick mark over a thick film,
// the common hit. It must not allocate.
func BenchmarkGlaze(b *testing.B) {
	blue, yellow := wash(b, blueName), wash(b, yellowName)
	beneath := glaze(trace.Deposit{}, yellow, mark{cover: 1, thickness: body})
	stroke := mark{cover: 0.8, thickness: thinBlue}
	b.ReportAllocs()
	var out trace.Deposit
	for b.Loop() {
		out = glaze(beneath, blue, stroke)
	}
	if out.Cover == 0 {
		b.Fatal("nothing laid")
	}
}
