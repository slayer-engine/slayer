package hand

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"slices"

	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// Where a colour is found: a hue rare in the whole picture but gathered in
// one place is what a painter notices, and makes more of, there.
const (
	hueBand      = 15.0  // width of a band of hue, in degrees, for finding the rare one
	hueTile      = 32    // side of the neighbourhood, in plan pixels, a band's local share is taken over
	hueRarest    = 0.08  // most of the picture's coloured pixels a band may hold and be rare
	hueReach     = 10    // how far, in plan pixels, a hue's map spreads
	hueNoise     = 0.004 // chroma under which a pixel has no hue to map
	hueMapFloor  = 0.15  // share of the map's most under which nothing is lifted
	liftedChroma = 0.07  // the chroma a stroke is lifted toward where the map is full
	liftedKey    = 0.67  // share of the way to white a full map lifts a value: the render's canopy, 0.48, to the blossom photo's 0.83
)

// seenColours is a reference's colour at every pixel, row by row.
func seenColours(ref imageReference) []maths.Light {
	out := make([]maths.Light, ref.size.X*ref.size.Y)
	for y := range ref.size.Y {
		for x := range ref.size.X {
			out[y*ref.size.X+x] = ref.texel(x, y).Reflectance
		}
	}
	return out
}

// rareLocalHue is the band of hue most gathered for how rare it is: of the
// bands holding under hueRarest of the coloured pixels, the one whose
// densest tile holds the most of it against its share of the whole. It
// says each band it weighed.
func rareLocalHue(colours []maths.Light, size image.Point) (float64, []string) {
	bands := int(360 / hueBand)
	whole := make([]float64, bands)
	tilesX, tilesY := (size.X+hueTile-1)/hueTile, (size.Y+hueTile-1)/hueTile
	local := make([][]float64, bands)
	for b := range local {
		local[b] = make([]float64, tilesX*tilesY)
	}
	tileCount := make([]float64, tilesX*tilesY)
	coloured := 0.0
	for i, c := range colours {
		polar := pigment.Lab(c).Polar()
		tile := (i/size.X)/hueTile*tilesX + (i%size.X)/hueTile
		tileCount[tile]++
		if polar.C < hueNoise {
			continue
		}
		b := int(math.Mod(polar.H+360, 360)/hueBand) % bands
		whole[b]++
		local[b][tile]++
		coloured++
	}
	best, bestRatio := -1, 0.0
	var report []string
	for b := range bands {
		share := whole[b] / max(1, coloured)
		if share == 0 || share > hueRarest {
			continue
		}
		densest := 0.0
		for t := range tileCount {
			if tileCount[t] > 0 {
				densest = max(densest, local[b][t]/tileCount[t])
			}
		}
		ratio := densest / share
		report = append(report, fmt.Sprintf("%3.0f-%3.0f: %.3f of the picture, %.3f at its densest, %.1f times",
			float64(b)*hueBand, float64(b+1)*hueBand, share, densest, ratio))
		if ratio > bestRatio {
			best, bestRatio = b, ratio
		}
	}
	return (float64(best) + .5) * hueBand, report
}

// hueMapOf is where a hue is found: each pixel's closeness to the hue,
// within a band either side, times its chroma, spread by a box of
// hueReach and scaled so the most is one.
func hueMapOf(colours []maths.Light, size image.Point, hue float64) []float64 {
	weight := make([]float64, len(colours))
	for i, c := range colours {
		polar := pigment.Lab(c).Polar()
		apart := math.Abs(math.Mod(polar.H-hue+540, 360) - 180)
		if polar.C >= hueNoise && apart < hueBand*2 {
			weight[i] = polar.C * (1 - apart/(hueBand*2))
		}
	}
	spread := boxSpread(weight, size, hueReach)
	most := slices.Max(spread)
	if most > 0 {
		for i := range spread {
			spread[i] /= most
		}
	}
	return spread
}

// boxSpread is a plane blurred by a box reaching r either way, rows then
// columns, the box shortened at the edges.
func boxSpread(plane []float64, size image.Point, r int) []float64 {
	pass := func(in []float64, dx, dy int) []float64 {
		out := make([]float64, len(in))
		for y := range size.Y {
			for x := range size.X {
				sum, n := 0.0, 0.0
				for k := -r; k <= r; k++ {
					u, v := x+k*dx, y+k*dy
					if u >= 0 && v >= 0 && u < size.X && v < size.Y {
						sum += in[v*size.X+u]
						n++
					}
				}
				out[y*size.X+x] = sum / n
			}
		}
		return out
	}
	return pass(pass(plane, 1, 0), 0, 1)
}

// liftedReference is a reference made locally more of a hue: where the map
// is above hueMapFloor, each colour is turned toward the hue, its chroma
// raised toward liftedChroma and its value lifted liftedKey of the way to
// white, by the map times strength. Values keep their order, so the
// modelling stays.
func liftedReference(ref imageReference, colours []maths.Light, hueMap []float64,
	hue, strength float64) imageReference {
	return imageReference{size: ref.size, texel: func(x, y int) trace.ReferenceSample {
		sample := ref.texel(x, y)
		m := hueMap[y*ref.size.X+x]
		if m < hueMapFloor {
			return sample
		}
		by := strength * (m - hueMapFloor) / (1 - hueMapFloor)
		lab := pigment.Lab(colours[y*ref.size.X+x])
		polar := lab.Polar()
		r := hue * math.Pi / 180
		target := max(polar.C, liftedChroma)
		a := polar.C*math.Cos(polar.H*math.Pi/180) + by*(target*math.Cos(r)-polar.C*math.Cos(polar.H*math.Pi/180))
		b := polar.C*math.Sin(polar.H*math.Pi/180) + by*(target*math.Sin(r)-polar.C*math.Sin(polar.H*math.Pi/180))
		lightness := lab.L + by*liftedKey*(1-lab.L)
		lifted := pigment.LightOf(lightness, math.Hypot(a, b), math.Atan2(b, a)*180/math.Pi)
		sample.Radiance, sample.Reflectance = lifted, lifted
		return sample
	}}
}

// writeHueMap draws where a hue was found over a grey copy of the picture:
// the map as that hue, strong where the hue gathers.
func writeHueMap(name string, colours []maths.Light, size image.Point, hueMap []float64, hue float64) error {
	tint := pigment.LightOf(0.6, 0.15, hue)
	picture := image.NewNRGBA(image.Rectangle{Max: size})
	for i, c := range colours {
		grey := pigment.Lab(c).L
		m := hueMap[i]
		mix := func(t float64) uint8 {
			v := (1-m)*srgb.FromLinear(srgb.ToLinear(grey)) + m*srgb.FromLinear(t)
			return uint8(math.Round(255 * max(0, min(1, v))))
		}
		picture.Set(i%size.X, i/size.X, color.NRGBA{mix(tint.R), mix(tint.G), mix(tint.B), 255})
	}
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, picture)
}
