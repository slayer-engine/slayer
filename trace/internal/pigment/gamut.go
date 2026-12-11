package pigment

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"sync"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
)

// A gamut is the few pigments a picture is painted with, chosen from a
// palette by the picture's own colours (doc/painting-review/value-and-hue.md):
// one clean pigment for each hue family that holds the most area, no two
// closer in hue than the separation asked for; the palette's white; an
// earth, its darkest warm pigment, to mix the greys and darken the
// families; and its darkest, to take the earth deeper.
//
// Every paint it gives is one pigment alone or with one partner: few
// pigments, blended less than one would imagine.
type Gamut struct {
	palette *Palette
	// families are the chosen pigments, largest family first, with the
	// OKLCh hue each stands for
	families []int
	hues     []float64
	white    int
	// earth darkens and greys: the palette's darkest warm pigment, or its
	// darkest of all where it has no warm one
	earth int
	// dark is the palette's darkest pigment, which takes the earth down
	// past its own value, to the deepest darks
	dark int
	// strings are the value strings premixed for each pigment and partner
	// a paint can be mixed from
	strings map[[2]int][]tone
	// middle is the picture's middle chroma, where its colour starts: the
	// median relative chroma of its colours above noiseChroma
	middle float64
	// middles is each family's own middle, the median relative chroma of
	// the picture's colours in that family, so a muted pink is judged among
	// the pinks and a muted blue among the blues; a family the picture
	// holds none of has the picture's middle
	middles [fullCircle / familyWidth]float64
	// stratification, when stratified, is how far the picture's chroma is
	// pulled apart about its middle (doc/painting-review/glossary.md)
	stratification float64
	stratified     bool
}

// A tone is one step of a value string: a mix and its OKLab lightness and
// chroma.
type tone struct {
	mix       Mix
	lightness float64
	chroma    float64
}

const (
	// familyWidth is a hue family's width, in degrees of OKLCh hue.
	familyWidth = 30
	// greyChroma is the OKLCh chroma under which a colour is a grey and
	// in no family.
	greyChroma = 0.02
	// mixSteps is how many steps a value string takes from a pigment
	// alone to its partner alone, so a plan resolves few distinct mixes.
	mixSteps = 8
	// shareHalvings is how many times the share is halved to find a value
	// string's step.
	shareHalvings = 24
	// fullCircle is a hue's whole turn, in degrees.
	fullCircle = 360
	// earthFrom and earthTo are the warm hues an earth is found among, in
	// OKLCh degrees: the umbers, siennas and ochres.
	earthFrom, earthTo = 20.0, 100.0
	// brokenValue is one clear step of value, in OKLab lightness: how far
	// a stroke's paint moves at full broken colour.
	brokenValue = 0.15
	// brokenReach is how far in hue, in degrees, the second family may lie
	// from a stroke's target and still break it: a touch of a neighbour,
	// never a colour across the wheel.
	brokenReach = 60.0
	// noiseChroma is the OKLCh chroma under which a colour is truly
	// neutral: no hue a person would read. Above it a pale colour is still
	// its colour, however subtle.
	noiseChroma = 0.004
)

// GamutOf chooses a gamut of at most n families from the palette for
// colours, the reflectances of the picture to be painted, no two of them
// closer in hue than apart degrees. A family is familyWidth degrees of
// hue; it holds any colour above noiseChroma, counted by its chroma against
// the picture's middle chroma, as people see colour: in a muted picture a
// pale pink counts in full, and nothing counts more than once.
//
// The families holding the most colours are kept, largest first, each as
// the palette's pigment of most chroma within it, or, in a family the
// palette has no pigment for, the pigment of most chroma among those
// nearest it in hue. A family closer than apart to one already kept is
// passed over, so a gamut may have fewer than n.
//
// It refuses n below one, apart outside nought to half a turn, and a
// palette with fewer than two pigments.
func (p *Palette) GamutOf(colours []maths.Light, n int, apart float64) (*Gamut, error) {
	switch {
	case n < 1:
		return nil, errors.New("pigment: a gamut needs at least one family")
	case !(apart >= 0 && apart <= fullCircle/2):
		return nil, errors.New("pigment: a gamut's separation is not from nought to 180 degrees")
	case len(p.samples) < 2:
		return nil, errors.New("pigment: a gamut needs a palette of two pigments")
	}
	middle := middleChroma(colours)
	var count [fullCircle / familyWidth]float64
	for _, c := range colours {
		lab := Lab(c)
		polar := lab.Polar()
		if polar.C < noiseChroma {
			continue
		}
		count[familyOf(polar.H)] += min(1, relativeChroma(lab.L, polar.C, polar.H)/middle)
	}
	order := make([]int, len(count))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(count[b], count[a]) })
	g := &Gamut{palette: p, white: p.extreme(1), earth: p.earth(), dark: p.extreme(-1),
		middle: middle, middles: familyMiddles(colours, middle)}
	for _, family := range order {
		if len(g.families) == n || count[family] == 0 {
			break
		}
		hue := (float64(family) + .5) * familyWidth
		chosen := p.cleanest(hue)
		if slices.Contains(g.families, chosen) || g.within(hue, apart) {
			continue
		}
		g.families = append(g.families, chosen)
		g.hues = append(g.hues, hue)
	}
	if err := g.premix(); err != nil {
		return nil, err
	}
	return g, nil
}

// Keep adds a family for a hue the painter chose to make more of, though
// the picture holds too little of it to be chosen, and however near it
// lies to a family already kept. A hue whose cleanest pigment is already
// a family adds nothing.
func (g *Gamut) Keep(hue float64) error {
	chosen := g.palette.cleanest(hue)
	if slices.Contains(g.families, chosen) {
		return nil
	}
	g.families = append(g.families, chosen)
	g.hues = append(g.hues, hue)
	return g.premix()
}

// premix makes the value string of every pigment a paint is mixed from,
// each family and the earth, with every partner it may take: the white,
// the earth and the dark.
func (g *Gamut) premix() error {
	g.strings = map[[2]int][]tone{}
	for _, base := range append([]int{g.earth}, g.families...) {
		for _, partner := range []int{g.white, g.earth, g.dark} {
			made, err := g.stringOf(base, partner)
			if err != nil {
				return err
			}
			g.strings[[2]int{base, partner}] = made
		}
	}
	greys, err := g.stringOf(g.dark, g.white)
	g.strings[[2]int{g.dark, g.white}] = greys
	return err
}

// stringOf is the value string of base with partner, as a painter premixes
// one: mixSteps steps from base alone to partner alone, even in lightness,
// not in share. A dark partner's first touch takes far more value than its
// last, so a string even in share leaves the lightnesses between base and
// its first step unpaintable.
func (g *Gamut) stringOf(base, partner int) ([]tone, error) {
	first, err := toneOf(g.mixOf(base, partner, 0))
	if err != nil || base == partner {
		return []tone{first}, err
	}
	last, err := toneOf(g.mixOf(base, partner, 1))
	if err != nil {
		return nil, err
	}
	made := []tone{first}
	for step := 1; step < mixSteps; step++ {
		want := first.lightness + (last.lightness-first.lightness)*float64(step)/mixSteps
		share, err := g.shareFor(base, partner, want, last.lightness > first.lightness)
		if err != nil {
			return nil, err
		}
		next, err := toneOf(g.mixOf(base, partner, share))
		if err != nil {
			return nil, err
		}
		made = append(made, next)
	}
	return append(made, last), nil
}

// toneOf is a mix with its OKLab lightness and chroma.
func toneOf(m Mix) (tone, error) {
	light, err := m.Reflectance()
	if err != nil {
		return tone{}, err
	}
	lab := Lab(light)
	return tone{mix: m, lightness: lab.L, chroma: lab.Polar().C}, nil
}

// middleChroma is the median relative chroma (relativeChroma) of the
// colours above noiseChroma: where colour starts in this picture. A
// picture with none is given noiseChroma, so nothing divides by nought.
func middleChroma(colours []maths.Light) float64 {
	var chromas []float64
	for _, c := range colours {
		lab := Lab(c)
		polar := lab.Polar()
		if polar.C >= noiseChroma {
			chromas = append(chromas, relativeChroma(lab.L, polar.C, polar.H))
		}
	}
	if len(chromas) == 0 {
		return noiseChroma
	}
	slices.Sort(chromas)
	return chromas[len(chromas)/2]
}

// familyMiddles is the median relative chroma of the colours above
// noiseChroma in each family of hue; a family with none has whole, the
// picture's middle.
func familyMiddles(colours []maths.Light, whole float64) [fullCircle / familyWidth]float64 {
	var chromas [fullCircle / familyWidth][]float64
	for _, c := range colours {
		lab := Lab(c)
		polar := lab.Polar()
		if polar.C >= noiseChroma {
			family := familyOf(polar.H)
			chromas[family] = append(chromas[family], relativeChroma(lab.L, polar.C, polar.H))
		}
	}
	var middles [fullCircle / familyWidth]float64
	for family, in := range chromas {
		middles[family] = whole
		if len(in) > 0 {
			slices.Sort(in)
			middles[family] = in[len(in)/2]
		}
	}
	return middles
}

// Stratify sets the gamut's stratification, from -1 to 1: how far the
// picture's chroma is pulled apart about its middle. At one what has
// colour goes to its family's clean pigment and what is muddy to a grey of
// its own value; at nought each paint keeps the chroma seen; at -1 every
// chroma meets the middle. It refuses a value outside -1 to 1.
func (g *Gamut) Stratify(by float64) error {
	if !(by >= -1 && by <= 1) {
		return errors.New("pigment: stratification is not from -1 to 1")
	}
	g.stratification, g.stratified = by, true
	return nil
}

// stratifiedChroma is a colour's chroma, pulled by the stratification
// about its family's middle, where most is the clean pigment's chroma.
// Which side of the middle a colour falls is judged by its relative
// chroma, so a pale tint is coloured and a dull dark is mud, and judged
// among its own family, so a muted hue the picture holds only muted is
// coloured too.
func (g *Gamut) stratifiedChroma(aim ok.OKLab, most float64) float64 {
	seen := aim.Polar()
	relative := relativeChroma(aim.L, seen.C, seen.H)
	middle := g.middles[familyOf(seen.H)]
	by := g.stratification
	switch {
	case by > 0 && relative >= middle:
		return seen.C + by*(most-seen.C)
	case by > 0:
		return seen.C * (1 - by)
	case by < 0:
		return seen.C + -by*(middle*maxChroma(aim.L, seen.H)-seen.C)
	}
	return seen.C
}

// Relative chroma: how much of what a hue can hold at a value a colour
// has. Near white or black even the cleanest colour is faint, so a little
// chroma there is a lot.
const (
	// chromaReach is past the most chroma any displayable colour has, in
	// OKLCh, where the search for a hue's most begins.
	chromaReach = 0.4
	// chromaHalvings is how many times that search is halved.
	chromaHalvings = 16
	// chromaRows and chromaColumns are how finely the most chroma is
	// tabled, by lightness and by hue.
	chromaRows, chromaColumns = 64, 72
)

// relativeChroma is a chroma over the most a hue holds at a lightness, held
// to one.
func relativeChroma(lightness, chroma, hue float64) float64 {
	most := maxChroma(lightness, hue)
	if most <= 0 {
		return 0
	}
	return min(1, chroma/most)
}

// maxChroma is the most OKLCh chroma a hue holds at a lightness and stays
// displayable, from a table made once.
func maxChroma(lightness, hue float64) float64 {
	row := int(math.Round(max(0, min(1, lightness)) * (chromaRows - 1)))
	column := int(math.Round(math.Mod(hue+fullCircle, fullCircle)/fullCircle*chromaColumns)) % chromaColumns
	return chromaTable()[row][column]
}

// chromaTable is the most displayable chroma by lightness and hue, found
// by halving the chroma until the colour is just inside the display's
// range.
var chromaTable = sync.OnceValue(func() [chromaRows][chromaColumns]float64 {
	var table [chromaRows][chromaColumns]float64
	for row := range chromaRows {
		lightness := float64(row) / (chromaRows - 1)
		for column := range chromaColumns {
			r := float64(column) / chromaColumns * 2 * math.Pi
			low, high := 0.0, chromaReach
			for range chromaHalvings {
				middle := (low + high) / 2
				red, green, blue := srgb.Light(ok.OKLab{L: lightness,
					A: middle * math.Cos(r), B: middle * math.Sin(r)}.Swatch())
				if min(red, green, blue) >= 0 && max(red, green, blue) <= 1 {
					low = middle
				} else {
					high = middle
				}
			}
			table[row][column] = low
		}
	}
	return table
})

// shareFor is the partner's share that mixes base to a lightness, found by
// halving: a mix's lightness runs one way with its partner's share, rising
// toward a lighter partner and falling toward a darker one.
func (g *Gamut) shareFor(base, partner int, want float64, rising bool) (float64, error) {
	low, high := 0.0, 1.0
	for range shareHalvings {
		middle := (low + high) / 2
		got, err := g.lightnessOf(base, partner, middle)
		if err != nil {
			return 0, err
		}
		if (got < want) == rising {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2, nil
}

// lightnessOf is the OKLab lightness of base with partner at a share.
func (g *Gamut) lightnessOf(base, partner int, share float64) (float64, error) {
	made, err := toneOf(g.mixOf(base, partner, share))
	return made.lightness, err
}

// within says whether a hue is closer than apart degrees to a family the
// gamut already has.
func (g *Gamut) within(hue, apart float64) bool {
	for _, kept := range g.hues {
		if hueApart(kept, hue) < apart {
			return true
		}
	}
	return false
}

// earth is the palette's darkest warm pigment, an umber or a sienna, or its
// darkest of all where it has no pigment of chroma among the warm hues.
func (p *Palette) earth() int {
	best := -1
	for i, s := range p.samples {
		polar := s.lab.Polar()
		if polar.C < greyChroma || polar.H < earthFrom || polar.H > earthTo {
			continue
		}
		if best < 0 || s.lab.L < p.samples[best].lab.L {
			best = i
		}
	}
	if best < 0 {
		return p.extreme(-1)
	}
	return best
}

// Earth is the name of the gamut's earth.
func (g *Gamut) Earth() string { return g.palette.samples[g.earth].name }

// familyOf is the family of a hue in degrees.
func familyOf(hue float64) int {
	return int(math.Mod(hue+fullCircle, fullCircle)/familyWidth) % (fullCircle / familyWidth)
}

// hueApart is how far two hues are round the circle, in degrees.
func hueApart(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), fullCircle)
	return min(d, fullCircle-d)
}

// cleanest is the pigment of most chroma in the family of a hue, or, when
// the family has none, of most chroma among the pigments nearest the hue.
// Greys are never chosen while a coloured pigment is.
func (p *Palette) cleanest(hue float64) int {
	best, bestChroma, bestApart := -1, 0.0, math.Inf(1)
	for i, s := range p.samples {
		polar := s.lab.Polar()
		if polar.C < greyChroma {
			continue
		}
		apart := max(0, hueApart(polar.H, hue)-familyWidth/2)
		if apart < bestApart || (apart == bestApart && polar.C > bestChroma) {
			best, bestChroma, bestApart = i, polar.C, apart
		}
	}
	if best < 0 {
		return p.extreme(-1)
	}
	return best
}

// extreme is the lightest pigment for a positive sign and the darkest for
// a negative one.
func (p *Palette) extreme(sign float64) int {
	at := 0
	for i, s := range p.samples {
		if sign*(s.lab.L-p.samples[at].lab.L) > 0 {
			at = i
		}
	}
	return at
}

// Families is the names of the gamut's pigments, largest family first.
func (g *Gamut) Families() []string {
	names := make([]string, len(g.families))
	for i, at := range g.families {
		names[i] = g.palette.samples[at].name
	}
	return names
}

// Mix is the gamut's paint for a target reflectance, with no broken
// colour: Broken at nought.
func (g *Gamut) Mix(target maths.Light) Mix {
	return g.Broken(target, 0, [2]float64{})
}

// Broken is the gamut's paint for a target reflectance, stepped by broken
// colour (doc/painting-review/glossary.md), from nought to one, by two
// draws from nought up to one, the stroke's own. The first moves the
// target's value up or down, by up to broken times brokenValue.
//
// Where the second draw is below half of broken, the paint takes the
// family second nearest the target in hue instead of the nearest, if that
// family lies within brokenReach of the target; if not, the stroke breaks
// by value alone.
//
// Its pigment is that family, or for a grey the earth. A target lighter
// than the pigment takes the white; one between the earth and the pigment
// takes the earth, a warm dark that keeps its colour; one darker than the
// earth is the earth with the dark. The paint is the step of their value
// string nearest the target's OKLab lightness.
//
// A stratified gamut (Stratify) also paints the chroma: the target's
// chroma, pulled by the stratification, is mixed by taking that step
// toward the grey of the same value on the string of the dark and the
// white, in eighths. Its families then hold any colour above
// noiseChroma, so a pale colour is painted as its own, subtly.
func (g *Gamut) Broken(target maths.Light, broken float64, draw [2]float64) Mix {
	aim := Lab(target)
	polar := aim.Polar()
	lightness := max(0, min(1, aim.L+broken*brokenValue*(2*draw[0]-1)))
	floor := greyChroma
	if g.stratified {
		floor = noiseChroma
	}
	base := g.earth
	if polar.C >= floor && len(g.families) > 0 {
		family := g.familyFor(polar.H, false)
		if second := g.familyFor(polar.H, true); draw[1] < broken/2 &&
			hueApart(g.hues[second], polar.H) <= brokenReach {
			family = second
		}
		base = g.families[family]
	}
	earthL := g.palette.samples[g.earth].lab.L
	partner := g.earth
	switch {
	case lightness > g.palette.samples[base].lab.L:
		partner = g.white
	case lightness < earthL:
		base, partner = g.earth, g.dark
	}
	coloured := g.nearest(base, partner, lightness)
	if !g.stratified {
		return coloured.mix
	}
	grey := g.nearest(g.dark, g.white, lightness)
	if coloured.chroma <= grey.chroma {
		return coloured.mix
	}
	want := max(grey.chroma, min(coloured.chroma, g.stratifiedChroma(aim, coloured.chroma)))
	share := math.Round(mixSteps*(coloured.chroma-want)/(coloured.chroma-grey.chroma)) / mixSteps
	return blend(coloured.mix, grey.mix, share)
}

// nearest is the step of the value string of base with partner nearest a
// lightness.
func (g *Gamut) nearest(base, partner int, lightness float64) tone {
	best, bestApart := tone{}, math.Inf(1)
	for _, step := range g.strings[[2]int{base, partner}] {
		if apart := math.Abs(step.lightness - lightness); apart < bestApart {
			best, bestApart = step, apart
		}
	}
	return best
}

// blend is two mixes of one palette mixed, the second at a share: each
// pigment's concentration weighted and the same pigment's joined.
func blend(first, second Mix, share float64) Mix {
	switch {
	case share <= 0:
		return first
	case share >= 1:
		return second
	}
	parts := []Part{}
	add := func(from Mix, weight float64) {
		for _, part := range from.Parts {
			at := slices.IndexFunc(parts, func(p Part) bool { return p.Name == part.Name })
			if at < 0 {
				parts = append(parts, Part{part.Name, part.Concentration * weight})
				continue
			}
			parts[at].Concentration += part.Concentration * weight
		}
	}
	add(first, 1-share)
	add(second, share)
	return Mix{first.Palette, parts}
}

// familyFor is the family nearest a hue, or, when second is asked for and
// the gamut has more than one, the next nearest.
func (g *Gamut) familyFor(hue float64, second bool) int {
	order := make([]int, len(g.hues))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(hueApart(g.hues[a], hue), hueApart(g.hues[b], hue))
	})
	if second && len(order) > 1 {
		return order[1]
	}
	return order[0]
}

// mixOf is base with partner at a share; a share of nought is base alone,
// and of one partner alone.
func (g *Gamut) mixOf(base, partner int, share float64) Mix {
	names := g.palette.samples
	switch {
	case share <= 0 || base == partner:
		return Mix{g.palette.id, []Part{{names[base].name, 1}}}
	case share >= 1:
		return Mix{g.palette.id, []Part{{names[partner].name, 1}}}
	}
	return Mix{g.palette.id, []Part{{names[base].name, 1 - share},
		{names[partner].name, share}}}
}

// LightOf is an OKLCh colour, as lightness, chroma and hue in degrees, as
// linear light: a ground's colour.
func LightOf(lightness, chroma, hue float64) maths.Light {
	r := hue * math.Pi / (fullCircle / 2)
	lab := ok.OKLab{L: lightness, A: chroma * math.Cos(r), B: chroma * math.Sin(r)}
	red, green, blue := srgb.Light(lab.Swatch())
	return maths.RGB(max(0, red), max(0, green), max(0, blue))
}
