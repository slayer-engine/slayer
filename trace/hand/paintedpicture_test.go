package hand

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// Paint replacing light: the oil hand painting a picture as it is seen.
// Each stroke is planned over the seen picture and mixed for the colour
// seen there, and the strokes are laid in the picture itself, on the
// hand's ground. No lamp of the scene lights the paint; the only light on
// it is an even one from the upper left, on its relief.
const (
	seenLongest  = 640        // the seen picture's long side, as the planner reads it
	seenScale    = 1e-3       // local units a picture pixel is, on the plane strokes lie in
	seenRaking   = 0.45       // how much the even light's slant shows the relief
	seenSurface  = 1          // the one surface the picture is
	seenDistance = 1.0        // depth of every seen pixel, so a pixel is seenScale wide
	seenMost     = 1.0 - 1e-6 // the most a seen colour may be: a reflectance under one
)

// TestPaintedPicture paints PICTURE, a PNG, into PAINTED_OUT in the oil
// hand at oil's defaults, with BROKEN for broken colour when given.
func TestPaintedPicture(t *testing.T) {
	in, out := os.Getenv("PICTURE"), os.Getenv("PAINTED_OUT")
	if in == "" || out == "" {
		t.Skip("PICTURE and PAINTED_OUT name the pictures")
	}
	profile := map[string]float64{}
	if b := os.Getenv("BROKEN"); b != "" {
		value, err := strconv.ParseFloat(b, 64)
		if err != nil {
			t.Fatal(err)
		}
		profile["broken"] = value
	}
	for _, key := range []string{"stratification", "families", "separation", "attention", "impasto",
		"ground", "ground-chroma", "ground-hue", "wobble", "hardness", "splay"} {
		if text := os.Getenv(strings.ToUpper(strings.ReplaceAll(key, "-", "_"))); text != "" {
			value, err := strconv.ParseFloat(text, 64)
			if err != nil {
				t.Fatal(err)
			}
			profile[key] = value
		}
	}
	seen := readSeen(t, in)
	full := seen.Bounds().Size()
	size := fitted(full, seenLongest)
	ref := seenReference(seen, size)
	// a lifted hue is kept as a family of its own, and the rest are chosen
	// from the picture before the lift, so the hue displaces none of them
	var familiesFrom *imageReference
	var kept []float64
	if name := os.Getenv("HUE_MAP"); name != "" {
		colours := seenColours(ref)
		hue, report := rareLocalHue(colours, size)
		for _, line := range report {
			t.Log(line)
		}
		if text := os.Getenv("HUE"); text != "" {
			chosen, err := strconv.ParseFloat(text, 64)
			if err != nil {
				t.Fatal(err)
			}
			hue = chosen
		}
		t.Logf("mapping hue %.0f", hue)
		hueMap := hueMapOf(colours, size, hue)
		if err := writeHueMap(name, colours, size, hueMap, hue); err != nil {
			t.Fatal(err)
		}
		if text := os.Getenv("LIFT"); text != "" {
			strength, err := strconv.ParseFloat(text, 64)
			if err != nil {
				t.Fatal(err)
			}
			before := ref
			familiesFrom, kept = &before, append(kept, hue)
			ref = liftedReference(ref, colours, hueMap, hue, strength)
		}
	}
	if os.Getenv("KEY") != "" {
		var key, cool, warm float64
		for name, at := range map[string]*float64{"KEY": &key, "COOL": &cool, "WARM": &warm} {
			if text := os.Getenv(name); text != "" {
				value, err := strconv.ParseFloat(text, 64)
				if err != nil {
					t.Fatal(err)
				}
				*at = value
			}
		}
		ref = seenThrough(seen, size, keyedEye(key, cool, warm))
		if os.Getenv("CONSTANT") != "" {
			sky := skyOf(seen)
			t.Logf("sky %.3f %.3f %.3f", sky.R, sky.G, sky.B)
			ref = seenThrough(seen, size, constantEye(sky, key, cool, warm))
		}
	}

	m, err := newOil("", profile)
	if err != nil {
		t.Fatal(err)
	}
	palette, err := pigment.Lookup(oilPalette)
	if err != nil {
		t.Fatal(err)
	}
	source := ref
	if familiesFrom != nil {
		source = *familiesFrom
	}
	var colours []maths.Light
	for y := range size.Y {
		for x := range size.X {
			sample, _ := source.At(x, y)
			colours = append(colours, sample.Reflectance)
		}
	}
	gamut, err := palette.GamutOf(colours, m.families, m.separation)
	if err != nil {
		t.Fatal(err)
	}
	for _, hue := range kept {
		if err := gamut.Keep(hue); err != nil {
			t.Fatal(err)
		}
	}
	if err := gamut.Stratify(m.stratification); err != nil {
		t.Fatal(err)
	}
	t.Logf("families %v, earth %s, stratification %v", gamut.Families(), gamut.Earth(), m.stratification)
	if os.Getenv("NO_FLOORS") != "" {
		m.plan.gradient, m.plan.coherence = 0, 0
	}
	if text := os.Getenv("THRESHOLD"); text != "" {
		if m.plan.threshold, err = strconv.ParseFloat(text, 64); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("MIN_LENGTH"); text != "" {
		if m.plan.minLength, err = strconv.Atoi(text); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("MAX_LENGTH"); text != "" {
		if m.plan.maxLength, err = strconv.Atoi(text); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("RADII"); text != "" {
		m.plan.radii = nil
		for _, field := range strings.Split(text, ",") {
			radius, err := strconv.ParseFloat(field, 64)
			if err != nil {
				t.Fatal(err)
			}
			m.plan.radii = append(m.plan.radii, radius)
		}
	}
	if text := os.Getenv("COUNT"); text != "" {
		if m.plan.count, err = strconv.ParseFloat(text, 64); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("GRID"); text != "" {
		if m.plan.grid, err = strconv.ParseFloat(text, 64); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("HATCH"); text != "" {
		m.plan.hatched = true
		m.plan.hatchSpread, m.plan.hatchPatch = 15, 6
		if m.plan.hatch, err = strconv.ParseFloat(text, 64); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("floors: gradient %v, coherence %v; threshold %v, shortest %d samples",
		m.plan.gradient, m.plan.coherence, m.plan.threshold, m.plan.minLength)
	strokes, stats, err := m.plan.strokes(t.Context(), ref, maths.V(0, 0, seenDistance),
		seenScale, gamutPaints{gamut, m.broken})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d strokes, by layer %v", len(strokes), stats.perLayer)
	if name := os.Getenv("PAINTED_PLAN"); name != "" {
		if err := planTo(name, size, strokes); err != nil {
			t.Fatal(err)
		}
	}
	lengths := map[float64][]int{}
	for _, s := range strokes {
		lengths[s.drawn] = append(lengths[s.drawn], len(s.pixels))
	}
	for radius, all := range lengths {
		slices.Sort(all)
		t.Logf("radius %v: %d strokes, path pixels at the quartiles %d %d %d, longest %d",
			radius, len(all), all[len(all)/4], all[len(all)/2], all[3*len(all)/4], all[len(all)-1])
	}
	for i := range strokes {
		strokes[i].relief = standing(strokes[i].paint.reflectance, m.impasto)
		strokes[i].shape = shapeOf(strokes[i].path, strokes[i].facing,
			strokes[i].radius, strokes[i].seed)
	}
	index, err := newStrokeIndex(strokes, m.brush, m.compose, m.facing, m.cover)
	if err != nil {
		t.Fatal(err)
	}
	incursion, open := incursionOf(index.deposit, size)
	t.Logf("incursion %.3f, open canvas %.3f", incursion, open)
	sample := onGround(*m.ground, index.deposit)

	light := maths.V(-1, -1, 1.5).Unit()
	flat := light.Z
	picture := image.NewNRGBA(image.Rectangle{Max: full})
	across := float64(size.X) / float64(full.X)
	for y := range full.Y {
		for x := range full.X {
			at := maths.V((float64(x)+.5)*across*seenScale, (float64(y)+.5)*across*seenScale, 0)
			d := sample(trace.HandQuery{Hit: seenHit(at)})
			shade := 1.0
			if d.Normal != (maths.Vec{}) {
				shade = 1 - seenRaking + seenRaking*max(0, d.Normal.Unit().Dot(light))/flat
			}
			r := d.Reflectance.Scale(shade)
			red, green, blue := srgb.FromLinear(r.R), srgb.FromLinear(r.G), srgb.FromLinear(r.B)
			picture.Set(x, y, color.NRGBA{byteOf(red), byteOf(green), byteOf(blue), 255})
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, picture); err != nil {
		t.Fatal(err)
	}
}

// incursionReach is how far, in plan pixels, a bare pixel looks for its
// painted neighbours: about a touch's radius, so a gap between touches is
// seen as one.
const incursionReach = 4

// incursionOf counts, like minesweeper played at a touch's scale, on the
// plan's own grid of pixels: a pixel is bare where the paint covers less
// than half of it, and each bare pixel counts the painted pixels within
// incursionReach. Incursion is the share of a grouping that is ground
// showing through it: bare pixels whose neighbourhood is at least half
// painted, over those and the painted ones. Open canvas is the share of
// the picture bare with no painted pixel in reach.
func incursionOf(sample trace.HandSampler, size image.Point) (incursion, open float64) {
	painted := make([]bool, size.X*size.Y)
	for y := range size.Y {
		for x := range size.X {
			at := maths.V((float64(x)+.5)*seenScale, (float64(y)+.5)*seenScale, 0)
			painted[y*size.X+x] = sample(trace.HandQuery{Hit: seenHit(at)}).Cover >= .5
		}
	}
	paint, through, bare := 0, 0, 0
	for y := range size.Y {
		for x := range size.X {
			if painted[y*size.X+x] {
				paint++
				continue
			}
			neighbours, around := 0, 0
			for dy := -incursionReach; dy <= incursionReach; dy++ {
				for dx := -incursionReach; dx <= incursionReach; dx++ {
					u, v := x+dx, y+dy
					if u < 0 || v < 0 || u >= size.X || v >= size.Y || dx == 0 && dy == 0 {
						continue
					}
					around++
					if painted[v*size.X+u] {
						neighbours++
					}
				}
			}
			switch {
			case 2*neighbours >= around:
				through++
			case neighbours == 0:
				bare++
			}
		}
	}
	return float64(through) / float64(max(1, paint+through)), float64(bare) / float64(size.X*size.Y)
}

// byteOf is a display value from nought to one as a byte.
func byteOf(v float64) uint8 { return uint8(math.Round(255 * max(0, min(1, v)))) }

// readSeen reads a PNG.
func readSeen(t *testing.T, name string) image.Image {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	picture, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return picture
}

// seenHit is the one flat surface a seen picture is, at a local point.
func seenHit(at maths.Vec) trace.SurfaceSample {
	return trace.SurfaceSample{Kind: trace.HitSurface, Region: seenSurface,
		Depth: seenDistance, Point: at, LocalNormal: maths.V(0, 0, 1),
		OutwardNormal: maths.V(0, 0, 1),
		Available:     trace.PaintRadiance | trace.PaintReflectance | trace.PaintAnchor,
		Anchor:        trace.Anchor{Kind: trace.AnchorObjectPoint, SurfaceID: seenSurface, Local: at}}
}

// seenReference is a picture as the planner reads it, at size: every
// pixel one surface, its colour as seen both the light and what the paint
// is mixed for.
func seenReference(seen image.Image, size image.Point) imageReference {
	return seenThrough(seen, size, func(c maths.Light) maths.Light { return c })
}

// Monet's eye, as value-and-hue.md has it: the key high, and shade a cool
// hue, not a drop toward black.
const (
	shadeHue   = 275.0 // the cool of shade lit by the sky: a violet-blue, OKLCh degrees
	shadeFloor = 0.04  // the least chroma a shade is given, so it reads as a hue
	warmHue    = 45.0  // the warm of a light: a pinkish warm white
	warmFloor  = 0.015 // the least chroma a near-grey light is given
	shadeFrom  = 0.65  // lightness under which a passage begins to be shade
	shadeFull  = 0.35  // lightness at which it is shade in full
)

// coolTurn is how far, in degrees, shade's hue turns toward blue after the
// eye has discounted the sky's light.
const coolTurn = 15.0

// constantEye is a painter's eye with colour constancy: in shade, lit by
// the sky, it divides out the sky's own colour (von Kries), so a pink lit
// blue is seen pink again, then turns the shade's hue coolTurn toward
// blue by cool; the lights keep their hue, a near-grey taking a faint
// warm. The key lifts lightness by a power, the lights more than the
// darks, so the darks keep their weight.
func constantEye(sky maths.Light, key, cool, warm float64) func(maths.Light) maths.Light {
	mean := (sky.R + sky.G + sky.B) / 3
	return func(c maths.Light) maths.Light {
		shade := 1 - maths.Smooth(shadeFull, shadeFrom, pigment.Lab(c).L)
		balanced := maths.RGB(c.R*mean/sky.R, c.G*mean/sky.G, c.B*mean/sky.B)
		c = c.Scale(1 - shade).Add(balanced.Scale(shade))
		lab := pigment.Lab(c)
		polar := lab.Polar()
		hue := polar.H
		if polar.C >= warmFloor {
			hue -= shade * cool * coolTurn * math.Copysign(1, math.Sin((shadeHue-hue)*math.Pi/180))
		}
		chroma := polar.C
		if polar.C < warmFloor {
			chroma, hue = polar.C+(1-shade)*warm*(warmFloor-polar.C), warmHue
		}
		lightness := math.Pow(max(0, lab.L), 1-key)
		return pigment.LightOf(lightness, chroma, hue)
	}
}

// skyOf is the seen picture's sky: the mean of its light, blue pixels,
// lightness above 0.7 and hue from 220 to 270 degrees.
func skyOf(seen image.Image) maths.Light {
	var sum maths.Light
	count := 0.0
	b := seen.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r, g, bl, _ := seen.At(x, y).RGBA()
			c := maths.RGB(srgb.ToLinear(float64(r)/65535), srgb.ToLinear(float64(g)/65535),
				srgb.ToLinear(float64(bl)/65535))
			lab := pigment.Lab(c)
			polar := lab.Polar()
			if lab.L > .7 && polar.H >= 220 && polar.H <= 270 {
				sum, count = sum.Add(c), count+1
			}
		}
	}
	if count == 0 {
		return maths.Grey(1)
	}
	return sum.Scale(1 / count)
}

// keyedEye is a painter's eye that lifts the key and splits light from
// shade by temperature: every lightness lifted toward white by key; the
// darker a colour, the more of cool it takes toward shadeHue; the lighter,
// the more a near-grey takes a faint warm. Lightness is judged before the
// lift, so the order of values is kept.
func keyedEye(key, cool, warm float64) func(maths.Light) maths.Light {
	return func(c maths.Light) maths.Light {
		lab := pigment.Lab(c)
		polar := lab.Polar()
		shade := 1 - maths.Smooth(shadeFull, shadeFrom, lab.L)
		a, b := polar.C*math.Cos(polar.H*math.Pi/180), polar.C*math.Sin(polar.H*math.Pi/180)
		toward := func(hue, floor, by float64) {
			c := max(polar.C, floor)
			a += by * (c*math.Cos(hue*math.Pi/180) - a)
			b += by * (c*math.Sin(hue*math.Pi/180) - b)
		}
		toward(shadeHue, shadeFloor, shade*cool)
		if polar.C < warmFloor {
			toward(warmHue, warmFloor, (1-shade)*warm)
		}
		lightness := 1 - (1-lab.L)*(1-key)
		return pigment.LightOf(lightness, math.Hypot(a, b), math.Atan2(b, a)*180/math.Pi)
	}
}

// seenThrough is seenReference with each colour seen through an eye.
func seenThrough(seen image.Image, size image.Point, eye func(maths.Light) maths.Light) imageReference {
	full := seen.Bounds().Size()
	return imageReference{size: size, texel: func(x, y int) trace.ReferenceSample {
		var sum maths.Light
		count := 0.0
		x0, x1 := x*full.X/size.X, (x+1)*full.X/size.X
		y0, y1 := y*full.Y/size.Y, (y+1)*full.Y/size.Y
		for v := y0; v < max(y1, y0+1); v++ {
			for u := x0; u < max(x1, x0+1); u++ {
				r, g, b, _ := seen.At(u, v).RGBA()
				sum = sum.Add(maths.RGB(srgb.ToLinear(float64(r)/65535),
					srgb.ToLinear(float64(g)/65535), srgb.ToLinear(float64(b)/65535)))
				count++
			}
		}
		colour := eye(sum.Scale(1 / count))
		colour = maths.RGB(min(colour.R, seenMost), min(colour.G, seenMost), min(colour.B, seenMost))
		at := maths.V((float64(x)+.5)*seenScale, (float64(y)+.5)*seenScale, 0)
		return trace.ReferenceSample{Hit: seenHit(at), Radiance: colour, Reflectance: colour}
	}}
}
