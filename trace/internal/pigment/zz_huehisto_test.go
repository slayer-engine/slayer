package pigment

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/scrith/maths"
)

// TestZZHueHisto draws the hue histogram of HISTO into HISTO_OUT: OKLCh
// hue in five degree bins, each bar its own hue. The top row counts the
// pixels above noiseChroma; the bottom weights each by its chroma against
// the picture's middle, as GamutOf counts. Ticks mark the family
// boundaries; the families a two-family gamut at 60 degrees chose are
// marked below. The peaks are logged.
func TestZZHueHisto(t *testing.T) {
	in, out := os.Getenv("HISTO"), os.Getenv("HISTO_OUT")
	if in == "" || out == "" {
		t.Skip("HISTO and HISTO_OUT name the pictures")
	}
	p := readLab(t, in)
	const bins, binWidth = 72, 5.0
	var count, weighted, lifted [bins]float64
	var chromas []float64
	for i := range p.l {
		chromas = append(chromas, ok.OKLab{L: p.l[i], A: p.a[i], B: p.b[i]}.Polar().C)
	}
	middle := noiseChroma
	var above []float64
	for _, c := range chromas {
		if c >= noiseChroma {
			above = append(above, c)
		}
	}
	if len(above) > 0 {
		slices.Sort(above)
		middle = above[len(above)/2]
	}
	for i := range p.l {
		polar := ok.OKLab{L: p.l[i], A: p.a[i], B: p.b[i]}.Polar()
		if polar.C < noiseChroma {
			continue
		}
		bin := int(math.Mod(polar.H+360, 360)/binWidth) % bins
		count[bin]++
		weighted[bin] += min(1, polar.C/middle)
		if polar.C >= middle {
			lifted[bin]++
		}
	}
	t.Logf("pixels %d, above noise %d, middle chroma %.4f", len(p.l), len(above), middle)
	for _, row := range []struct {
		name string
		v    *[bins]float64
	}{{"count", &count}, {"weighted", &weighted}, {"above the middle", &lifted}} {
		var order []int
		for b := range bins {
			order = append(order, b)
		}
		slices.SortFunc(order, func(a, b int) int {
			switch {
			case row.v[a] > row.v[b]:
				return -1
			case row.v[a] < row.v[b]:
				return 1
			}
			return 0
		})
		line := ""
		for _, b := range order[:8] {
			line += fmt.Sprintf("  %3.0f-%3.0f: %.0f", float64(b)*binWidth, float64(b+1)*binWidth, row.v[b])
		}
		t.Logf("%s peaks:%s", row.name, line)
	}

	const barW, rowH, pad = 12, 220, 30
	width, height := bins*barW+2*pad, 3*rowH+6*pad
	pic := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := range pic.Pix {
		pic.Pix[i] = 0xf4
	}
	draw := func(v *[bins]float64, top int) {
		most := slices.Max(v[:])
		if most == 0 {
			return
		}
		for b := range bins {
			h := int(math.Sqrt(v[b]/most) * rowH)
			c := hueSwatch(float64(b)*binWidth + binWidth/2)
			for x := pad + b*barW; x < pad+(b+1)*barW-1; x++ {
				for y := top + rowH - h; y < top+rowH; y++ {
					pic.Set(x, y, c)
				}
			}
		}
		for f := 0; f <= 12; f++ {
			x := pad + f*6*barW - 1
			for y := top + rowH; y < top+rowH+6; y++ {
				pic.Set(x, y, color.NRGBA{40, 40, 40, 255})
			}
		}
	}
	draw(&count, pad)
	draw(&weighted, 3*pad+rowH)
	draw(&lifted, 5*pad+2*rowH)
	palette, err := Lookup(oilChart)
	if err != nil {
		t.Fatal(err)
	}
	var lights []maths.Light
	for i := range p.l {
		polar := ok.OKLab{L: p.l[i], A: p.a[i], B: p.b[i]}.Polar()
		lights = append(lights, LightOf(p.l[i], polar.C, polar.H))
	}
	families, apart := 2, 60.0
	if text := os.Getenv("FAMILIES"); text != "" {
		if families, err = strconv.Atoi(text); err != nil {
			t.Fatal(err)
		}
	}
	if text := os.Getenv("SEPARATION"); text != "" {
		if apart, err = strconv.ParseFloat(text, 64); err != nil {
			t.Fatal(err)
		}
	}
	g, err := palette.GamutOf(lights, families, apart)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("asked %d families %v apart; chosen %v at hues %v", families, apart, g.Families(), g.hues)
	for _, hue := range g.hues {
		x := pad + int(hue/binWidth*barW)
		for y := height - pad + 4; y < height-6; y++ {
			for dx := -3; dx <= 3; dx++ {
				pic.Set(x+dx, y, color.NRGBA{20, 20, 20, 255})
			}
		}
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, pic); err != nil {
		t.Fatal(err)
	}
}

// hueSwatch is a hue in degrees as a mid colour of clear chroma.
func hueSwatch(hue float64) color.NRGBA {
	light := LightOf(0.68, 0.12, hue)
	enc := func(v float64) uint8 {
		v = max(0, min(1, v))
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		return uint8(math.Round(255 * v))
	}
	return color.NRGBA{enc(light.R), enc(light.G), enc(light.B), 255}
}
