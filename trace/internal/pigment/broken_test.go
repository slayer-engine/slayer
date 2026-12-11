package pigment

// A tool, kept as a test until it is a verb: how broken a picture's colour
// is, the contrast between neighbouring touches against the contrast
// across the picture (doc/painting-review/glossary.md, "Broken colour").
//
// The picture is taken into OKLab and softened over a quarter of a brush
// width, so the grain inside one touch does not count. The contrast at a
// distance is the mean difference between each place and the places that
// far from it, in four directions. Broken colour is the contrast at one
// brush width against the contrast at an eighth of the picture, with what
// a smooth gradient would give taken off, from nought to one: nought is
// as smooth as a gradient, one is neighbouring touches differing as much
// as far parts of the picture. Value (lightness) and hue (the colour
// apart from lightness) are measured apart, then together.
//
// BROKEN lists the pictures, by commas; BRUSHES the brush widths to try,
// as shares of the picture's long side, by commas, 0.02 unless given.

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
)

// labPicture is a picture in OKLab, three planes of one size.
type labPicture struct {
	w, h    int
	l, a, b []float64
}

func TestBrokenColour(t *testing.T) {
	list := os.Getenv("BROKEN")
	if list == "" {
		t.Skip("BROKEN lists the pictures to measure")
	}
	brushes := []float64{0.02}
	if text := os.Getenv("BRUSHES"); text != "" {
		brushes = nil
		for _, field := range strings.Split(text, ",") {
			share, err := strconv.ParseFloat(field, 64)
			if err != nil || !(share > 0 && share < 0.125) {
				t.Fatalf("BRUSHES %q", field)
			}
			brushes = append(brushes, share)
		}
	}
	for _, name := range strings.Split(list, ",") {
		picture := readLab(t, name)
		long := float64(max(picture.w, picture.h))
		far := max(2, int(math.Round(long/8)))
		for _, share := range brushes {
			near := max(1, int(math.Round(long*share)))
			soft := blurLab(picture, max(1, near/4))
			value, hue, both := brokenOf(soft, near, far)
			t.Logf("%-34s brush %4.3f (%3d px of %4.0f): value %.2f  hue %.2f  together %.2f",
				filepath.Base(name), share, near, long, value, hue, both)
		}
	}
}

func readLab(t *testing.T, name string) labPicture {
	t.Helper()
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	bounds := picture.Bounds()
	p := labPicture{w: bounds.Dx(), h: bounds.Dy()}
	n := p.w * p.h
	p.l, p.a, p.b = make([]float64, n), make([]float64, n), make([]float64, n)
	for y := range p.h {
		for x := range p.w {
			r16, g16, b16, _ := picture.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			lab := ok.FromSwatch(srgb.FromLight(srgb.ToLinear(float64(r16)/65535),
				srgb.ToLinear(float64(g16)/65535), srgb.ToLinear(float64(b16)/65535)))
			i := y*p.w + x
			p.l[i], p.a[i], p.b[i] = lab.L, lab.A, lab.B
		}
	}
	return p
}

// blurLab softens each plane by a box of a radius, twice, across and down.
func blurLab(p labPicture, radius int) labPicture {
	out := labPicture{w: p.w, h: p.h}
	out.l, out.a, out.b = boxed(p.l, p.w, p.h, radius), boxed(p.a, p.w, p.h, radius), boxed(p.b, p.w, p.h, radius)
	return out
}

func boxed(plane []float64, w, h, radius int) []float64 {
	for range 2 {
		plane = boxPass(plane, w, h, radius, 1, 0)
		plane = boxPass(plane, w, h, radius, 0, 1)
	}
	return plane
}

func boxPass(plane []float64, w, h, radius, dx, dy int) []float64 {
	out := make([]float64, len(plane))
	for y := range h {
		for x := range w {
			sum, n := 0.0, 0
			for k := -radius; k <= radius; k++ {
				xx, yy := x+k*dx, y+k*dy
				if xx >= 0 && xx < w && yy >= 0 && yy < h {
					sum += plane[yy*w+xx]
					n++
				}
			}
			out[y*w+x] = sum / float64(n)
		}
	}
	return out
}

// contrastAt is the mean difference, in value, in hue and in both, between
// each place and the places a distance from it in four directions.
func contrastAt(p labPicture, distance int) (value, hue, both float64) {
	k := max(1, int(math.Round(float64(distance)/math.Sqrt2)))
	steps := [][2]int{{distance, 0}, {0, distance}, {k, k}, {k, -k}}
	n := 0
	for y := range p.h {
		for x := range p.w {
			i := y*p.w + x
			for _, s := range steps {
				xx, yy := x+s[0], y+s[1]
				if xx < 0 || xx >= p.w || yy < 0 || yy >= p.h {
					continue
				}
				j := yy*p.w + xx
				dl, da, db := p.l[i]-p.l[j], p.a[i]-p.a[j], p.b[i]-p.b[j]
				value += math.Abs(dl)
				hue += math.Hypot(da, db)
				both += math.Sqrt(dl*dl + da*da + db*db)
				n++
			}
		}
	}
	return value / float64(n), hue / float64(n), both / float64(n)
}

// brokenOf is how broken a picture's colour is at a brush width against a
// far distance, in value, hue and both, each from nought to one.
func brokenOf(p labPicture, near, far int) (value, hue, both float64) {
	nv, nh, nb := contrastAt(p, near)
	fv, fh, fb := contrastAt(p, far)
	smooth := float64(near) / float64(far)
	of := func(n, f float64) float64 {
		if f == 0 {
			return 0
		}
		return max(0, min(1, (n/f-smooth)/(1-smooth)))
	}
	return of(nv, fv), of(nh, fh), of(nb, fb)
}
