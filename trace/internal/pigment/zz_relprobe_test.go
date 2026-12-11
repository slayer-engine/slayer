package pigment

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/libtheme-css/spaces/ok"
)

// TestZZRelProbe logs, for each picture in RELPROBE, the median lightness,
// chroma and relative chroma of its pixels with blossom hues (265 to 335
// degrees) and of all its pixels above noiseChroma.
func TestZZRelProbe(t *testing.T) {
	list := os.Getenv("RELPROBE")
	if list == "" {
		t.Skip("RELPROBE lists pictures")
	}
	median := func(v []float64) float64 {
		if len(v) == 0 {
			return 0
		}
		slices.Sort(v)
		return v[len(v)/2]
	}
	for _, name := range strings.Split(list, ",") {
		p := readLab(t, name)
		var bl, bc, br, al, ac, ar []float64
		for i := range p.l {
			lab := ok.OKLab{L: p.l[i], A: p.a[i], B: p.b[i]}
			polar := lab.Polar()
			if polar.C < noiseChroma {
				continue
			}
			rel := relativeChroma(lab.L, polar.C, polar.H)
			al, ac, ar = append(al, lab.L), append(ac, polar.C), append(ar, rel)
			if polar.H >= 265 && polar.H <= 335 {
				bl, bc, br = append(bl, lab.L), append(bc, polar.C), append(br, rel)
			}
		}
		t.Logf("%s: blossom hues %d px, L %.3f C %.4f rel %.3f; all %d px, L %.3f C %.4f rel %.3f",
			name[strings.LastIndex(name, "/")+1:], len(bl), median(bl), median(bc), median(br),
			len(al), median(al), median(ac), median(ar))
	}
}
