package pigment

import (
	"fmt"
	"testing"
)

// TestZZChartProbe lists the oil chart's pigments by OKLCh, and the pigment
// each thirty degree family would take as its cleanest.
func TestZZChartProbe(t *testing.T) {
	p, err := Lookup(oilChart)
	if err != nil {
		t.Fatal(err)
	}
	coloured := 0
	for _, s := range p.samples {
		polar := s.lab.Polar()
		if polar.C >= greyChroma {
			coloured++
		}
		fmt.Printf("%-24s L %.3f C %.3f H %5.1f\n", s.name, s.lab.L, polar.C, polar.H)
	}
	fmt.Printf("%d pigments, %d coloured\n", len(p.samples), coloured)
	for family := range fullCircle / familyWidth {
		hue := (float64(family) + .5) * familyWidth
		fmt.Printf("family %3.0f takes %s\n", hue, p.samples[p.cleanest(hue)].name)
	}
}
