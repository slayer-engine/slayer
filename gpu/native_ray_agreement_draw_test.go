//go:build draw && darwin

package gpu

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestNativePrimaryRaysAgreeWithSoftwareOnThinFoliage draws one ray a pixel
// on trees, where thin needles and edge-on faces are the likeliest place for
// hardware and Slayer's own triangle test to part, and counts how each ray's
// depth compares. Native is a documented numerical alternative, so this
// reports the rates and bounds them; it does not demand none.
func TestNativePrimaryRaysAgreeWithSoftwareOnThinFoliage(t *testing.T) {
	const width, height = 320, 240
	for _, name := range []string{"american-elm", "jacaranda"} {
		t.Run(name, func(t *testing.T) {
			row, err := manufacture.KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			made, err := manufacture.MakeWithComplexity(row, manufacture.Sow(5), "quick")
			if err != nil {
				t.Fatal(err)
			}
			things, err := made.Things(maths.Subspace{})
			if err != nil {
				t.Fatal(err)
			}
			world := thing.NewWorld()
			for _, one := range things {
				world.Add(one)
			}
			lamp, err := emit.NewDistant(maths.V(-1, 2, 3), maths.Grey(1))
			if err != nil {
				t.Fatal(err)
			}
			world.Lamp(lamp)
			top := made.Bounds().Max.Y
			from := maths.V(top*1.0, top*0.8, top*1.8)
			eye := maths.Subspace{Origin: from,
				Orientation: maths.LookAt(from, maths.V(0, top*0.5, 0))}
			lens := film.Pinhole{Wide: 50 * maths.Degree}
			truth, err := Sampled(world, eye, lens, 0, width, height, 1)
			if err != nil {
				t.Fatal(err)
			}
			drawn, costs, err := SampledAccelerated(world, eye, lens, 0, width, height, 1)
			if err != nil {
				t.Fatal(err)
			}
			var tally [rayBothMissed + 1]int
			for i := range truth.Pix {
				tally[rayAgreement(truth.Pix[i], drawn.Pix[i])]++
			}
			hits := tally[raySame] + tally[rayNativeFarther] +
				tally[rayNativeNearer] + tally[rayNativeMissed]
			if hits < 1000 {
				t.Fatalf("fixture put only %d rays on the trees", hits)
			}
			t.Logf("%d rays on the trees of %d: same %d, native farther %d, "+
				"nearer %d, missed %d, invented %d; native %+v",
				hits, width*height, tally[raySame], tally[rayNativeFarther],
				tally[rayNativeNearer], tally[rayNativeMissed],
				tally[rayNativeInvented], costs.Native)
			// Measured 2026-12-07 on this fixture: none apart for the elm,
			// one native-farther ray in some 4,300 for the jacaranda. The
			// bar is a fifth of one percent, so a real drift in hardware
			// against Slayer's triangle test fails and rounding does not.
			apart := hits - tally[raySame] + tally[rayNativeInvented]
			if apart > hits/500 {
				t.Errorf("%d of %d rays part from software, over a fifth of a percent",
					apart, hits)
			}
		})
	}
}
