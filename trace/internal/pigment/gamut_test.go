package pigment

import (
	"math"
	"strconv"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
)

// oilChart is the chart the oil hand paints from.
const oilChart = "wn-artists-oil-colour"

// pictureOf is colours, share of them of one colour and the rest another.
func pictureOf(first, second maths.Light, share float64) []maths.Light {
	out := make([]maths.Light, 100)
	for i := range out {
		out[i] = second
		if float64(i) < share*100 {
			out[i] = first
		}
	}
	return out
}

// hueOfPigment is a named pigment's OKLCh hue in the palette.
func hueOfPigment(t *testing.T, p *Palette, name string) float64 {
	t.Helper()
	return p.samples[p.names[name]].lab.Polar().H
}

// TestGamutKeepsTheLargestFamiliesFirst holds that the families holding
// the most colour are chosen, largest first, each a pigment of its hue.
func TestGamutKeepsTheLargestFamiliesFirst(t *testing.T) {
	palette, err := Lookup(oilChart)
	if err != nil {
		t.Fatal(err)
	}
	ochre, blue := LightOf(.7, .1, 75), LightOf(.5, .1, 255)
	gamut, err := palette.GamutOf(pictureOf(ochre, blue, .7), 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := gamut.Families()
	if len(names) != 2 {
		t.Fatalf("got %v, want two families", names)
	}
	for i, want := range []float64{75, 255} {
		if got := hueOfPigment(t, palette, names[i]); hueApart(got, want) > familyWidth {
			t.Errorf("family %d is %s at hue %.0f, want near %.0f", i, names[i], got, want)
		}
	}
}

// TestGamutOfOneKeepsOnlyTheLargest is the anti-test: a gamut of one
// family is the larger family's alone, not the smaller's.
func TestGamutOfOneKeepsOnlyTheLargest(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(pictureOf(LightOf(.7, .1, 75), LightOf(.5, .1, 255), .3), 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := gamut.Families()
	if len(names) != 1 || hueApart(hueOfPigment(t, palette, names[0]), 255) > familyWidth {
		t.Fatalf("got %v, want the blue alone", names)
	}
}

// TestGamutCountsNoGreys holds that greys are in no family, so a grey
// picture has none, and its paint is the earth with the white.
func TestGamutCountsNoGreys(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(pictureOf(maths.Grey(.2), maths.Grey(.6), .5), 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	if names := gamut.Families(); len(names) != 0 {
		t.Fatalf("got families %v of greys", names)
	}
	made := gamut.Mix(maths.Grey(.3))
	if made.Parts[0].Name != gamut.Earth() {
		t.Fatalf("a grey is %v, want the earth first", made)
	}
}

// TestGamutMixMatchesTheTargetsLightness holds the three ways a family's
// paint is mixed: lighter than the pigment, with the white; between the
// earth and the pigment, with the earth; darker than the earth, the earth
// with the dark. Each mix's lightness is near the target's.
func TestGamutMixMatchesTheTargetsLightness(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(pictureOf(LightOf(.6, .12, 40), LightOf(.6, .12, 40), 1), 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	family := palette.samples[gamut.families[0]]
	earth := palette.samples[gamut.earth]
	between := (family.lab.L + earth.lab.L) / 2
	for _, tc := range []struct {
		lightness     float64
		base, partner string
	}{
		{.85, family.name, palette.samples[gamut.white].name},
		{between, family.name, earth.name},
		{earth.lab.L - .08, earth.name, palette.samples[gamut.dark].name},
	} {
		made := gamut.Mix(LightOf(tc.lightness, .08, 40))
		light, err := made.Reflectance()
		if err != nil {
			t.Fatal(err)
		}
		if got := Lab(light).L; math.Abs(got-tc.lightness) > .12 {
			t.Errorf("target lightness %.2f mixed to %.2f by %v", tc.lightness, got, made)
		}
		if made.Parts[0].Name != tc.base && made.Parts[0].Name != tc.partner {
			t.Errorf("target %.2f mixed from %v, want %s with %s", tc.lightness, made, tc.base, tc.partner)
		}
		if len(made.Parts) == 2 && (made.Parts[0].Name != tc.base || made.Parts[1].Name != tc.partner) {
			t.Errorf("target %.2f mixed from %v, want %s with %s", tc.lightness, made, tc.base, tc.partner)
		}
	}
}

// TestGamutRefusesNoFamilies is the gamut's refusal: no families.
func TestGamutRefusesNoFamilies(t *testing.T) {
	palette, _ := Lookup(oilChart)
	if _, err := palette.GamutOf(nil, 0, 0); err == nil {
		t.Fatal("a gamut of no families was made")
	}
	for _, apart := range []float64{-1, 181, math.NaN()} {
		if _, err := palette.GamutOf(nil, 1, apart); err == nil {
			t.Errorf("a gamut of separation %v was made", apart)
		}
	}
}

// coralAndSand is a picture mostly sand, with a coral beside it in hue and
// a little blue far from both.
func coralAndSand() []maths.Light {
	out := pictureOf(LightOf(.7, .1, 75), LightOf(.6, .12, 40), .6)
	for i := range 10 {
		out[i] = LightOf(.5, .1, 255)
	}
	return out
}

// TestSeparationPassesOverANeighbour holds that with a separation wider
// than sand is from coral, the gamut passes the coral over for the blue.
func TestSeparationPassesOverANeighbour(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(coralAndSand(), 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(gamut.hues) != 2 || hueApart(gamut.hues[0], gamut.hues[1]) < 60 {
		t.Fatalf("families at hues %v, want two at least 60 apart", gamut.hues)
	}
}

// TestNoSeparationKeepsTheNeighbour is its anti-test: with no separation
// the coral, which holds more than the blue, is kept beside the sand.
func TestNoSeparationKeepsTheNeighbour(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(coralAndSand(), 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(gamut.hues) != 2 || hueApart(gamut.hues[0], gamut.hues[1]) >= 60 {
		t.Fatalf("families at hues %v, want the sand and the coral", gamut.hues)
	}
}

// TestSeparationCanLeaveFewerFamilies holds that a separation no family
// meets leaves the gamut with only the largest.
func TestSeparationCanLeaveFewerFamilies(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(pictureOf(LightOf(.7, .1, 75), LightOf(.6, .12, 40), .6), 3, 90)
	if err != nil {
		t.Fatal(err)
	}
	if len(gamut.families) != 1 {
		t.Fatalf("families %v, want one", gamut.Families())
	}
}

// TestTheEarthIsDarkAndWarm holds that the oil chart's earth is a warm
// pigment of some chroma, darker than every family the chart offers it.
func TestTheEarthIsDarkAndWarm(t *testing.T) {
	palette, _ := Lookup(oilChart)
	earth := palette.samples[palette.earth()].lab
	polar := earth.Polar()
	if polar.C < greyChroma || polar.H < earthFrom || polar.H > earthTo {
		t.Fatalf("the earth %s is %+v, not warm", palette.samples[palette.earth()].name, polar)
	}
	for _, s := range palette.samples {
		p := s.lab.Polar()
		if p.C >= greyChroma && p.H >= earthFrom && p.H <= earthTo && s.lab.L < earth.L {
			t.Errorf("%s is warmer and darker than the earth", s.name)
		}
	}
}

// TestBrokenAtNoughtIsTheMix holds that broken colour of nought gives the
// smooth mix, whatever the draws.
func TestBrokenAtNoughtIsTheMix(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, _ := palette.GamutOf(coralAndSand(), 3, 0)
	target := LightOf(.55, .1, 70)
	for _, draw := range [][2]float64{{0, 0}, {.9, .1}, {.3, .99}} {
		if got, want := gamut.Broken(target, 0, draw), gamut.Mix(target); mixKeyOf(got) != mixKeyOf(want) {
			t.Errorf("draw %v gave %v, want %v", draw, got, want)
		}
	}
}

// TestBrokenStepsValue holds that full broken colour with the lowest and
// highest draws gives a darker and a lighter paint than the smooth mix.
func TestBrokenStepsValue(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, _ := palette.GamutOf(coralAndSand(), 2, 60)
	target := LightOf(.55, .1, 75)
	lightness := func(m Mix) float64 {
		light, err := m.Reflectance()
		if err != nil {
			t.Fatal(err)
		}
		return Lab(light).L
	}
	smooth := lightness(gamut.Mix(target))
	down, up := lightness(gamut.Broken(target, 1, [2]float64{0, 1})),
		lightness(gamut.Broken(target, 1, [2]float64{1, 1}))
	if !(down < smooth && up > smooth) {
		t.Errorf("down %v, smooth %v, up %v", down, smooth, up)
	}
}

// TestBrokenTakesTheNextFamily holds that a low second draw, under half
// of broken, paints from the family second nearest the target in hue when
// it lies within brokenReach: sand's neighbour coral, 30 degrees away.
func TestBrokenTakesTheNextFamily(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, _ := palette.GamutOf(coralAndSand(), 2, 30)
	target := LightOf(.55, .1, 75)
	near, next := gamut.Broken(target, 1, [2]float64{.5, .9}), gamut.Broken(target, 1, [2]float64{.5, .1})
	if near.Parts[0].Name == next.Parts[0].Name {
		t.Errorf("both draws painted from %s", near.Parts[0].Name)
	}
}

// TestBrokenKeepsItsFamilyWhenTheNextIsFar holds that a stroke whose
// second family lies beyond brokenReach in hue is painted from its own
// family, however its draw falls.
func TestBrokenKeepsItsFamilyWhenTheNextIsFar(t *testing.T) {
	palette, _ := Lookup(oilChart)
	sand, blue := LightOf(.7, .08, 75), LightOf(.6, .12, 250)
	gamut, err := palette.GamutOf(pictureOf(sand, blue, .5), 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	if apart := hueApart(gamut.hues[0], gamut.hues[1]); apart <= brokenReach {
		t.Fatalf("the families are %.0f degrees apart; the test needs them beyond reach", apart)
	}
	near, next := gamut.Broken(sand, 1, [2]float64{.5, .9}), gamut.Broken(sand, 1, [2]float64{.5, .1})
	if near.Parts[0].Name != next.Parts[0].Name {
		t.Errorf("the far draw painted from %s, want %s", next.Parts[0].Name, near.Parts[0].Name)
	}
}

// TestKeepAddsAFamilyTheSeparationPassedOver holds that a kept hue becomes
// a family with its value strings, though the picture holds none of it,
// and that keeping it twice adds it once.
func TestKeepAddsAFamilyTheSeparationPassedOver(t *testing.T) {
	gamut, _ := sandGamut(t)
	if err := gamut.Keep(350); err != nil {
		t.Fatal(err)
	}
	if err := gamut.Keep(350); err != nil {
		t.Fatal(err)
	}
	if len(gamut.families) != 2 {
		t.Fatalf("families %v, want sand's and the kept one", gamut.Families())
	}
	kept := gamut.families[1]
	if kept != gamut.palette.cleanest(350) {
		t.Errorf("kept %s, want the cleanest at 350", gamut.Families()[1])
	}
	if len(gamut.strings[[2]int{kept, gamut.white}]) == 0 {
		t.Error("the kept family has no value string with the white")
	}
}

// TestKeepingAFamilyAlreadyThereAddsNothing holds that a hue whose
// cleanest pigment is already a family leaves the gamut as it was.
func TestKeepingAFamilyAlreadyThereAddsNothing(t *testing.T) {
	gamut, _ := sandGamut(t)
	if err := gamut.Keep(gamut.hues[0]); err != nil {
		t.Fatal(err)
	}
	if len(gamut.families) != 1 {
		t.Errorf("families %v, want sand's alone", gamut.Families())
	}
}

// TestAMutedHueIsJudgedAmongItsOwnFamily holds that in a picture of
// strong blue and muted pink, the pink's middle is the pink's own, so at
// full stratification the muted pink is lifted, not greyed.
func TestAMutedHueIsJudgedAmongItsOwnFamily(t *testing.T) {
	palette, _ := Lookup(oilChart)
	pink, blue := LightOf(.7, .02, 350), LightOf(.6, .12, 250)
	gamut, err := palette.GamutOf(pictureOf(blue, pink, .7), 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	if err := gamut.Stratify(1); err != nil {
		t.Fatal(err)
	}
	lab := Lab(pink)
	seen := lab.Polar().C
	if relativeChroma(lab.L, seen, 350) >= gamut.middle {
		t.Fatalf("the muted pink is above the picture's middle; the test needs it below")
	}
	if got := gamut.stratifiedChroma(lab, .1); got <= seen {
		t.Errorf("stratified chroma %.4f, want above the pink's own %.4f", got, seen)
	}
}

// TestAFamilyThePictureLacksHasThePicturesMiddle holds that a family with
// no colours in the picture is judged against the picture's middle.
func TestAFamilyThePictureLacksHasThePicturesMiddle(t *testing.T) {
	middles := familyMiddles(pictureOf(LightOf(.6, .12, 250), LightOf(.6, .12, 250), 1), .3)
	if got := middles[familyOf(350)]; got != .3 {
		t.Errorf("middle of a family the picture lacks is %v, want the picture's .3", got)
	}
}

// TestMaxChromaIsTheEdgeOfTheDisplay holds that, at the lightnesses and
// hues its table is kept at, a colour at a hue's most chroma is
// displayable and one a hundredth beyond it is not. It reads the light
// unclamped, as LightOf does not.
func TestMaxChromaIsTheEdgeOfTheDisplay(t *testing.T) {
	inside := func(lightness, chroma, hue float64) bool {
		r := hue * math.Pi / 180
		red, green, blue := srgb.Light(ok.OKLab{L: lightness,
			A: chroma * math.Cos(r), B: chroma * math.Sin(r)}.Swatch())
		return min(red, green, blue) >= 0 && max(red, green, blue) <= 1
	}
	for _, cell := range [][2]int{{32, 6}, {44, 28}, {38, 50}, {52, 70}} {
		at := [2]float64{float64(cell[0]) / (chromaRows - 1), float64(cell[1]) * fullCircle / chromaColumns}
		most := maxChroma(at[0], at[1])
		if !inside(at[0], most, at[1]) {
			t.Errorf("lightness %.3f hue %v: chroma %.4f is not displayable", at[0], at[1], most)
		}
		if inside(at[0], most*1.01, at[1]) {
			t.Errorf("lightness %.3f hue %v: chroma %.4f beyond the most is displayable", at[0], at[1], most*1.01)
		}
		if got := relativeChroma(at[0], most, at[1]); math.Abs(got-1) > .02 {
			t.Errorf("lightness %v hue %v: the most chroma is %.3f relative, want 1", at[0], at[1], got)
		}
	}
}

// TestMiddleChromaIsTheMedianAboveNoise holds that the middle is the
// median relative chroma of the colours above noise, greys left out, and
// noiseChroma for a picture of greys.
func TestMiddleChromaIsTheMedianAboveNoise(t *testing.T) {
	grey := LightOf(.5, 0, 0)
	if got := middleChroma([]maths.Light{grey, grey}); got != noiseChroma {
		t.Errorf("a grey picture's middle is %v, want noiseChroma", got)
	}
	low, mid, high := LightOf(.6, .02, 250), LightOf(.6, .05, 250), LightOf(.6, .1, 250)
	want := relativeChroma(.6, .05, 250)
	if got := middleChroma([]maths.Light{high, grey, low, mid, grey}); math.Abs(got-want) > 1e-3 {
		t.Errorf("middle %.4f, want the median's %.4f", got, want)
	}
}

// TestStratifyRefusesOutsideOneEitherWay holds that Stratify takes -1 to 1
// and refuses beyond.
func TestStratifyRefusesOutsideOneEitherWay(t *testing.T) {
	gamut, _ := sandGamut(t)
	for _, by := range []float64{-1, 0, 1} {
		if err := gamut.Stratify(by); err != nil {
			t.Errorf("Stratify(%v): %v", by, err)
		}
	}
	for _, by := range []float64{-1.01, 1.01, math.NaN()} {
		if gamut.Stratify(by) == nil {
			t.Errorf("Stratify(%v) was taken", by)
		}
	}
}

// TestStratificationAtNoughtKeepsTheChromaSeen holds that at nought a
// colour's chroma is the chroma seen.
func TestStratificationAtNoughtKeepsTheChromaSeen(t *testing.T) {
	gamut, _ := sandGamut(t)
	if err := gamut.Stratify(0); err != nil {
		t.Fatal(err)
	}
	aim := Lab(LightOf(.7, .05, 75))
	if got, seen := gamut.stratifiedChroma(aim, .2), aim.Polar().C; math.Abs(got-seen) > 1e-12 {
		t.Errorf("chroma %v, want the seen %v", got, seen)
	}
}

// TestBlendSharesEachPigment holds that a blend at a share weighs each
// mix's pigments by it, joins a pigment both hold, and is either mix whole
// at nought or one.
func TestBlendSharesEachPigment(t *testing.T) {
	first := Mix{"chart", []Part{{"umber", 1}}}
	second := Mix{"chart", []Part{{"umber", .5}, {"white", .5}}}
	got := blend(first, second, .5)
	want := map[string]float64{"umber": .75, "white": .25}
	if len(got.Parts) != len(want) {
		t.Fatalf("parts %v, want %v", got.Parts, want)
	}
	for _, part := range got.Parts {
		if math.Abs(part.Concentration-want[part.Name]) > 1e-12 {
			t.Errorf("%s at %v, want %v", part.Name, part.Concentration, want[part.Name])
		}
	}
	if blend(first, second, 0).Parts[0].Concentration != 1 || len(blend(first, second, 1).Parts) != 2 {
		t.Error("a blend at nought or one is not that mix whole")
	}
}

// sandGamut is a gamut of one family for a sand picture, and its family's
// value string toward the earth.
func sandGamut(t *testing.T) (*Gamut, []tone) {
	t.Helper()
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(pictureOf(LightOf(.7, .08, 65), LightOf(.7, .08, 65), 1), 1, 60)
	if err != nil {
		t.Fatal(err)
	}
	return gamut, gamut.strings[[2]int{gamut.families[0], gamut.earth}]
}

// TestValueStringStepsEvenly holds that every value string a gamut
// premixes steps evenly in lightness from its pigment to its partner.
func TestValueStringStepsEvenly(t *testing.T) {
	palette, _ := Lookup(oilChart)
	gamut, err := palette.GamutOf(coralAndSand(), 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	for pair, made := range gamut.strings {
		if pair[0] == pair[1] {
			if len(made) != 1 {
				t.Errorf("%v is one pigment in %d steps", pair, len(made))
			}
			continue
		}
		if len(made) != mixSteps+1 {
			t.Fatalf("%v has %d steps, want %d", pair, len(made), mixSteps+1)
		}
		even := (made[mixSteps].lightness - made[0].lightness) / mixSteps
		for i := 1; i < len(made); i++ {
			if step := made[i].lightness - made[i-1].lightness; math.Abs(step-even) > math.Abs(even)/4 {
				t.Errorf("%v step %d is %.3f, want near %.3f", pair, i, step, even)
			}
		}
	}
}

// TestSandLandsWithinHalfAStep holds that a sand target between the earth
// and its family's pigment is painted within half a step of its value.
func TestSandLandsWithinHalfAStep(t *testing.T) {
	gamut, made := sandGamut(t)
	half := math.Abs(made[mixSteps].lightness-made[0].lightness) / mixSteps / 2
	for _, aim := range []float64{.45, .55, .65, .72} {
		light, err := gamut.Mix(LightOf(aim, .08, 65)).Reflectance()
		if err != nil {
			t.Fatal(err)
		}
		if got := Lab(light).L; math.Abs(got-aim) > half+.01 {
			t.Errorf("sand of lightness %.2f painted at %.3f, more than %.3f away", aim, got, half)
		}
	}
}

// TestEighthsInShareLeaveAGap is the reason for value strings: an eighth of
// the earth takes the sand's pigment down by more than two even steps, so
// a string even in share cannot paint the values between.
func TestEighthsInShareLeaveAGap(t *testing.T) {
	gamut, made := sandGamut(t)
	even := math.Abs(made[mixSteps].lightness-made[0].lightness) / mixSteps
	eighth, err := gamut.lightnessOf(gamut.families[0], gamut.earth, 1.0/8)
	if err != nil {
		t.Fatal(err)
	}
	if gap := made[0].lightness - eighth; gap < 2*even {
		t.Errorf("an eighth of earth takes %.3f, under two steps of %.3f", gap, even)
	}
}

// mixKeyOf is a mix's pigments and shares as text, for comparing.
func mixKeyOf(m Mix) string {
	key := m.Palette
	for _, part := range m.Parts {
		key += "|" + part.Name + ":" + strconv.FormatFloat(part.Concentration, 'g', -1, 64)
	}
	return key
}

// TestLightOfIsTheOKLChColour holds that a ground's colour reads back as
// the lightness it was asked for, and a grey as no chroma.
func TestLightOfIsTheOKLChColour(t *testing.T) {
	for _, lightness := range []float64{.2, .4, .8} {
		lab := Lab(LightOf(lightness, 0, 250))
		if math.Abs(lab.L-lightness) > 1e-3 || lab.Polar().C > 1e-3 {
			t.Errorf("grey %.1f read back as %+v", lightness, lab)
		}
	}
	slate := Lab(LightOf(.4, .02, 250)).Polar()
	if math.Abs(slate.C-.02) > 2e-3 || hueApart(slate.H, 250) > 2 {
		t.Errorf("slate read back as %+v", slate)
	}
}
