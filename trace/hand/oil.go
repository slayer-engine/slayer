package hand

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// Oil is a medium, as watercolor is, with the stroke planner watercolor
// uses and three things of its own, from what was measured of paintings
// on 2026-12-07 (doc/painting-review/value-and-hue.md):
//
//   - a gamut: a few pigments chosen for the picture by its own colours,
//     one clean pigment for each hue family that holds the most area,
//     each stroke one of them alone or with white or the dark;
//   - a ground under everything the hand paints, whose value is a choice:
//     a slate for Rembrandt, pale for Monet;
//   - opaque paint, laid by cover, standing up by its lightness: thick
//     lights and thin darks, impasto.
//
// Key, grey width, how light becomes paint and where the extremes go are
// not in this first cut.

const (
	// kindOil is the kind of the oil hand.
	kindOil = "oil"
	// oilPalette is the chart oil chooses its gamut from when none is
	// named.
	oilPalette = "wn-artists-oil-colour"
	// mostFamilies is the most hue families a gamut may have: twelve of
	// thirty degrees go round the circle.
	mostFamilies = 12
	// fullTurn is the top of the ground's hue, in degrees.
	fullTurn = 360
	// impastoSpan doubles impasto at the lightest paint, so a paint of
	// middle lightness stands at impasto times the brush's height.
	impastoSpan = 2
	// flattest is the least a stroke stands, so impasto nought is flat
	// and not watercolor's default of one.
	flattest = 1e-9
)

// oilDefaults are the oil hand's profile keys and their defaults: a
// Rembrandt on a slate ground, two families, lights thick.
//
// For the oil brush (oilbrush.go), splay is how much the brush swells as
// it presses in and wobble how far each splab's edge tears; their
// defaults are the splab charts' of 7 December.
var oilDefaults = map[string]float64{
	"hardness":       0.6,
	"splay":          0.45,
	"density":        0.8,
	"tooth":          0.3,
	"wobble":         0.22,
	"cover":          1,
	"families":       2,
	"ground":         0.40,
	"ground-chroma":  0.02,
	"ground-hue":     250,
	"impasto":        0.7,
	"attention":      0,
	"separation":     60,
	"broken":         0.2,
	"stratification": 0,
}

// oilFollows is oil's curvature: one, so at attention 0 a stroke steps
// along the flow exactly, and attention alone turns it away.
const oilFollows = 1.0

// oilPlan is the plan oil draws its strokes with: watercolor's, following
// the flow exactly and turned by the hand's attention.
func oilPlan(attention float64) plan {
	p := watercolorPlan()
	p.curvature, p.attention = oilFollows, attention
	return p
}

// newOil makes the oil hand from a palette name, empty for the oil chart,
// and a profile over oilDefaults. It refuses an unknown palette, an
// unknown key, and a value outside its range, naming the key.
//
// The ranges: families a whole number from one to twelve, the ground's
// hue from nought to 360,
// impasto from nought to two, attention and stratification from -1 to 1,
// separation from nought to 180 degrees of hue, and the rest from nought
// to one.
func newOil(name string, profile map[string]float64) (*medium, error) {
	if name == "" {
		name = oilPalette
	}
	palette, err := pigment.Lookup(name)
	if err != nil {
		return nil, fmt.Errorf("hand: unknown palette %q", name)
	}
	values, err := readProfile(profile, oilDefaults)
	if err != nil {
		return nil, err
	}
	if err := checkOil(values); err != nil {
		return nil, err
	}
	ground := pigment.LightOf(values["ground"], values["ground-chroma"],
		values["ground-hue"])
	return &medium{
		palette: palette,
		plan:    oilPlan(values["attention"]),
		brush: oilBrush(values["hardness"], values["splay"],
			values["density"], values["tooth"], values["wobble"]),
		shaped:         true,
		compose:        opaque,
		facing:         facingLimit,
		cover:          values["cover"],
		intensity:      1,
		longest:        longestSide,
		families:       int(values["families"]),
		ground:         &ground,
		impasto:        values["impasto"],
		separation:     values["separation"],
		broken:         values["broken"],
		stratification: values["stratification"],
		stratified:     true,
	}, nil
}

// checkOil refuses an oil profile value outside its range, naming the key.
func checkOil(values map[string]float64) error {
	for key, value := range values {
		low, high := 0.0, highestControl
		switch key {
		case "families":
			low, high = 1, mostFamilies
			if value != float64(int(value)) {
				return fmt.Errorf("hand: families %v must be a whole number", value)
			}
		case "ground-hue":
			high = fullTurn
		case "impasto":
			high = highestIntensity
		case "attention", "stratification":
			low = -highestControl
		case "separation":
			high = fullTurn / 2
		}
		if value < low || value > high {
			return fmt.Errorf("hand: %s %v must be from %v to %v", key, value,
				low, high)
		}
	}
	return nil
}

// opaque is oil's composer: a stroke covers what is beneath by its cover
// and shows none of it through its paint, which is the flat reflectance
// of its mix. Over a film of thickness it replaces the film, as a flat
// glaze does.
func opaque(beneath trace.Deposit, paint layer, m mark) trace.Deposit {
	m.thickness = 0
	return glaze(beneath, paint, m)
}

// onGround lays a sampler's film over a ground: where the film covers, its
// own colour, and the ground through what it leaves, so every point the
// hand paints is covered, by the ground at least. The height is the
// film's own, as much as it covered.
func onGround(ground maths.Light, sample trace.HandSampler) trace.HandSampler {
	return func(q trace.HandQuery) trace.Deposit {
		film := sample(q)
		covered := film.Cover
		film.Reflectance = ground.Scale(1 - covered).Add(film.Reflectance.Scale(covered))
		film.Height *= covered
		film.Cover = 1
		return film
	}
}

// standing is how much a stroke of a paint stands up for an impasto: the
// paint's OKLab lightness times impastoSpan times impasto, and never less
// than flattest.
func standing(paint maths.Light, impasto float64) float64 {
	return max(flattest, impasto*impastoSpan*pigment.Lab(paint).L)
}

// gamutPaints is a gamut as the planner's mixer, breaking each stroke's
// colour by broken.
type gamutPaints struct {
	gamut  *pigment.Gamut
	broken float64
}

// Where a stroke's two draws for broken colour come from in its seed.
const (
	brokenValueDraw int64 = 1
	brokenHueDraw   int64 = 2
)

// mix is the gamut's paint for target, broken by the stroke's own draws.
func (g gamutPaints) mix(target maths.Light, seed uint64) pigment.Mix {
	return g.gamut.Broken(target, g.broken,
		[2]float64{noise.Hash(seed, brokenValueDraw), noise.Hash(seed, brokenHueDraw)})
}

// reflectancesOf is the reflectance at every texel of a reference that met
// a surface and has one: the picture's colours, for choosing a gamut.
func reflectancesOf(ref *trace.Reference) []maths.Light {
	size := ref.Size()
	out := make([]maths.Light, 0, size.X*size.Y)
	for y := range size.Y {
		for x := range size.X {
			sample, found := ref.At(x, y)
			if found && sample.Hit.Kind == trace.HitSurface &&
				sample.Hit.Available&trace.PaintReflectance != 0 {
				out = append(out, sample.Reflectance)
			}
		}
	}
	return out
}
