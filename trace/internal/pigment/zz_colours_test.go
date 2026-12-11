package pigment

// TEMPORARY, never committed: the colours a picture expresses, in OKLCh,
// the greys apart and the rest by hue. Run with COLOURS set to PNG paths
// separated by commas.

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
)

type hueBin struct {
	n          int
	l, c, maxC float64
	r, g, b    float64
}

func TestZZColours(t *testing.T) {
	list := os.Getenv("COLOURS")
	if list == "" {
		t.Skip("COLOURS not set")
	}
	for _, path := range strings.Split(list, ",") {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		picture, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		report(t, path, picture)
	}
}

func report(t *testing.T, path string, picture image.Image) {
	bounds := picture.Bounds()
	total := 0
	chromaBands := [5]int{} // <.02 grey, <.05 muted, <.10 colourful, <.15 vivid, more
	var greyL [5]int
	var greyA, greyB float64
	var bins [12]hueBin
	maxC := 0.0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r16, g16, b16, _ := picture.At(x, y).RGBA()
			r, g, b := float64(r16)/65535, float64(g16)/65535, float64(b16)/65535
			lab := ok.FromSwatch(srgb.FromLight(srgb.ToLinear(r), srgb.ToLinear(g), srgb.ToLinear(b)))
			lch := lab.Polar()
			total++
			maxC = max(maxC, lch.C)
			switch {
			case lch.C < .02:
				chromaBands[0]++
				greyL[min(4, int(lch.L*5))]++
				greyA += lab.A
				greyB += lab.B
				continue
			case lch.C < .05:
				chromaBands[1]++
			case lch.C < .10:
				chromaBands[2]++
			case lch.C < .15:
				chromaBands[3]++
			default:
				chromaBands[4]++
			}
			bin := &bins[int(lch.H/30)%12]
			bin.n++
			bin.l += lch.L
			bin.c += lch.C
			bin.maxC = max(bin.maxC, lch.C)
			bin.r += r
			bin.g += g
			bin.b += b
		}
	}
	share := func(n int) string { return fmt.Sprintf("%5.1f%%", 100*float64(n)/float64(total)) }
	t.Logf("== %s: %d pixels, chroma at most %.3f", path, total, maxC)
	t.Logf("chroma: grey %s, muted %s, colourful %s, vivid %s, more %s",
		share(chromaBands[0]), share(chromaBands[1]), share(chromaBands[2]),
		share(chromaBands[3]), share(chromaBands[4]))
	grey := chromaBands[0]
	if grey > 0 {
		t.Logf("greys by lightness (dark to light): %s %s %s %s %s; mean tint a %.4f b %.4f",
			share(greyL[0]), share(greyL[1]), share(greyL[2]), share(greyL[3]), share(greyL[4]),
			greyA/float64(grey), greyB/float64(grey))
	}
	for index, bin := range bins {
		if bin.n == 0 || float64(bin.n)/float64(total) < .002 {
			continue
		}
		n := float64(bin.n)
		hex := fmt.Sprintf("#%02x%02x%02x", int(math.Round(255*bin.r/n)),
			int(math.Round(255*bin.g/n)), int(math.Round(255*bin.b/n)))
		t.Logf("hue %3d-%3d: %s of pixels, mean L %.2f, mean C %.3f, max C %.3f, mean colour %s",
			index*30, index*30+30, share(bin.n), bin.l/n, bin.c/n, bin.maxC, hex)
	}
}
