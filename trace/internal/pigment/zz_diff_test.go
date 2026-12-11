package pigment

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

// TestZZDiff compares two pictures pixel by pixel in OKLab lightness: the
// mean difference, the share of pixels apart by more than 0.01, 0.02 and
// 0.05, and the most apart; and writes the difference, amplified ten
// times, as a grey picture. DIFF is "first,second", DIFF_OUT the picture.
func TestZZDiff(t *testing.T) {
	pair := strings.Split(os.Getenv("DIFF"), ",")
	if len(pair) != 2 {
		t.Skip("DIFF names two pictures")
	}
	a, b := readLab(t, pair[0]), readLab(t, pair[1])
	if a.w != b.w || a.h != b.h {
		t.Fatalf("sizes %dx%d and %dx%d", a.w, a.h, b.w, b.h)
	}
	out := image.NewGray(image.Rect(0, 0, a.w, a.h))
	var sum, most float64
	over := [3]int{}
	for i := range a.l {
		d := math.Abs(a.l[i] - b.l[i])
		sum += d
		most = max(most, d)
		for k, edge := range []float64{.01, .02, .05} {
			if d > edge {
				over[k]++
			}
		}
		out.Pix[i] = uint8(min(255, d*10*255))
	}
	n := float64(len(a.l))
	t.Logf("mean %.4f  over 0.01 %.1f%%  over 0.02 %.1f%%  over 0.05 %.1f%%  most %.3f",
		sum/n, 100*float64(over[0])/n, 100*float64(over[1])/n, 100*float64(over[2])/n, most)
	if name := os.Getenv("DIFF_OUT"); name != "" {
		f, err := os.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, out); err != nil {
			t.Fatal(err)
		}
	}
	_ = color.Gray{}
}
