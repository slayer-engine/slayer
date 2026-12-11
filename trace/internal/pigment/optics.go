package pigment

import (
	"fmt"
	"github.com/slayer-engine/scrith/maths"
	"math"
)

// ks is the Kubelka-Munk ratio of absorption to scattering for a
// reflectance of an opaque layer. Reflectance is held above a tiny floor
// so that black does not divide by zero.
func ks(r float64) float64 { r = max(r, 1e-9); return (1 - r) * (1 - r) / (2 * r) }

// spectrumKS builds a 38 band absorption to scattering curve for a
// colour. It splits the colour into white, the secondary and the primary
// parts, blends a basis curve for each by its share, and applies ks.
func spectrumKS(c maths.Light) (out [38]float64) {
	r, g, b := c.R, c.G, c.B
	w := min(r, g, b)
	r, g, b = r-w, g-w, b-w
	weights := [...]float64{w, min(g, b), min(r, b), min(r, g), max(0, r-max(g, b)), max(0, g-max(r, b)), max(0, b-max(r, g))}
	for i := range out {
		v := 0.
		for j, f := range weights {
			v += basis[j][i] * f
		}
		out[i] = ks(v)
	}
	return
}

// Reflectance is the colour of an opaque layer of the mix. The parts'
// curves are averaged by concentration, turned to reflectance band by
// band and then to a clamped colour. A mix of one pigment returns that
// pigment's own colour. It refuses an unknown palette or pigment, a
// concentration that is negative or not finite, and a total of zero.
func (m Mix) Reflectance() (maths.Light, error) {
	p, e := Lookup(m.Palette)
	if e != nil {
		return maths.Light{}, e
	}
	var sum [38]float64
	var total float64
	var pure maths.Light
	active := 0
	for _, part := range m.Parts {
		i, ok := p.names[part.Name]
		w := part.Concentration
		if !ok || w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
			return maths.Light{}, fmt.Errorf("pigment: invalid part %q", part.Name)
		}
		if w == 0 {
			continue
		}
		s := &p.samples[i]
		pure = s.light
		active++
		total += w
		for j, v := range s.ks {
			sum[j] += w * v
		}
	}
	if total == 0 || math.IsInf(total, 0) {
		return maths.Light{}, fmt.Errorf("pigment: invalid concentration total")
	}
	if active == 1 {
		return pure, nil
	}
	var xyz [3]float64
	for j, v := range sum {
		a := 1 + v/total
		r := 1 / (a + math.Sqrt(a*a-1))
		for i := range xyz {
			xyz[i] += observer[i][j] * r
		}
	}
	x, y, z := xyz[0], xyz[1], xyz[2]
	clip := func(v float64) float64 { return max(0, min(v, 1)) }
	return maths.RGB(clip(3.24096994*x-1.53738318*y-.49861076*z), clip(-.96924364*x+1.8759675*y+.04155506*z), clip(.05563008*x-.20397696*y+1.05697151*z)), nil
}

// Optics gives the absorption and scattering of the mix for each colour
// channel, from its opaque reflectance, with a scattering of one. It
// returns the error Reflectance finds.
func (m Mix) Optics() (maths.Light, maths.Light, error) {
	r, e := m.Reflectance()
	if e != nil {
		return maths.Light{}, maths.Light{}, e
	}
	return maths.RGB(ks(r.R), ks(r.G), ks(r.B)), maths.Grey(1), nil
}

// Layer is the colour of a paint layer of the given thickness over a
// background, by Kubelka-Munk for each channel. A layer of no thickness
// shows the background unchanged.
func Layer(absorption, scatter maths.Light, thickness float64, background maths.Light) maths.Light {
	if thickness == 0 {
		return background
	}
	return maths.RGB(layer(absorption.R, scatter.R, thickness, background.R), layer(absorption.G, scatter.G, thickness, background.G), layer(absorption.B, scatter.B, thickness, background.B))
}

// layer is the reflectance of one channel of a layer with absorption k and
// scattering s and thickness x over a background of reflectance r. It
// takes the closed forms for no scattering and for no absorption, and the
// general hyperbolic form otherwise.
func layer(k, s, x, r float64) float64 {
	if s == 0 {
		return r * math.Exp(-2*k*x)
	}
	if k == 0 {
		if r == 1 {
			return r
		}
		return 1 - (1-r)/(1+s*x*(1-r))
	}
	h := math.Sqrt(k) * math.Sqrt(k+2*s)
	t := math.Tanh(h * x)
	return (h*r + t*(s*(1-r)-k*r)) / (h + t*(k+s*(1-r)))
}
