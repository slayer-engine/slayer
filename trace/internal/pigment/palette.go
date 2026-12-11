package pigment

import (
	"fmt"
	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/muesli/gamut"
	"github.com/slayer-engine/scrith/maths"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"
)

type Part struct {
	Name          string
	Concentration float64
}
type Mix struct {
	Palette string
	Parts   []Part
}
type swatch struct {
	name  string
	light maths.Light
	lab   ok.OKLab
	ks    [38]float64
}
type Palette struct {
	id      string
	gamut   gamut.Palette
	samples []swatch
	names   map[string]int
}

var catalog = sync.OnceValue(func() map[string]*Palette {
	sets := make(map[string]*Palette, len(charts))
	for _, c := range charts {
		p := &Palette{id: c.id, names: map[string]int{}}
		sets[c.id] = p
		for line := range strings.Lines(c.entries) {
			name, hex, _ := strings.Cut(strings.TrimSpace(line), " ")
			n, err := strconv.ParseUint(hex[1:], 16, 32)
			if err != nil {
				panic(err)
			}
			r, g, b := uint8(n>>16), uint8(n>>8), uint8(n)
			s := swatch{name: name, lab: ok.FromSwatch(srgb.RGB8(r, g, b).Swatch()), light: maths.RGB(srgb.ToLinear(float64(r)/255), srgb.ToLinear(float64(g)/255), srgb.ToLinear(float64(b)/255))}
			s.ks = spectrumKS(s.light)
			p.names[name] = len(p.samples)
			p.samples = append(p.samples, s)
			p.gamut.AddColors(gamut.Colors{{Name: name, Color: color.RGBA{R: r, G: g, B: b, A: 255}, Reference: c.url}})
		}
	}
	return sets
})

// Lookup returns the palette of a medium by name, or an error when no
// palette has that name.
func Lookup(name string) (*Palette, error) {
	if p := catalog()[name]; p != nil {
		return p, nil
	}
	return nil, fmt.Errorf("pigment: unknown palette %q", name)
}

// Lab converts a light to OKLab, the space in which colour distances are
// measured.
func Lab(c maths.Light) ok.OKLab { return ok.FromSwatch(srgb.FromLight(c.R, c.G, c.B)) }

// Nearest returns the single pigment of the palette whose colour is
// closest to the light in OKLab, as a mix of that pigment alone.
func (p *Palette) Nearest(c maths.Light) Mix {
	return Mix{p.id, []Part{{p.samples[p.nearest(c)].name, 1}}}
}

// NearestLight is the colour of the pigment Nearest would choose for a
// light. It is the same as Nearest followed by Reflectance, without the
// mix or the lookup.
func (p *Palette) NearestLight(c maths.Light) maths.Light {
	return p.samples[p.nearest(c)].light
}

// nearest is the index of the swatch closest to a light in OKLab.
func (p *Palette) nearest(c maths.Light) int {
	l := Lab(c)
	idx := 0
	distance := math.Inf(1)
	for i := range p.samples {
		q := &p.samples[i]
		d := ok.Distance(q.lab, l)
		if d < distance {
			idx, distance = i, d
		}
	}
	return idx
}

// Clamped moves each colour that lies outside the palette's gamut to the
// nearest colour the palette can make, and returns the result.
func (p *Palette) Clamped(colors []color.Color) gamut.Colors { return p.gamut.Clamped(colors) }
