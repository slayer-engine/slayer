package gpu

import (
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
)

// rayVerdict is how one primary ray's native answer compares with the
// software answer for the same ray.
type rayVerdict int

const (
	raySame rayVerdict = iota
	rayNativeFarther
	rayNativeNearer
	rayNativeMissed
	rayNativeInvented
	rayBothMissed
)

// rayTolerance is how far apart two hit depths may be, as a share of the
// nearer, and still be one hit. Float32 rounds a depth about 1.2e-7 of
// itself; the bar is two orders above that.
const rayTolerance = 1e-5

// rayAgreement says how native's pixel compares with software's, for one
// ray through one sample: coverage is a hit for a ray sampled once.
func rayAgreement(software, native frame.Pixel) rayVerdict {
	switch {
	case software.Cover <= 0 && native.Cover <= 0:
		return rayBothMissed
	case native.Cover <= 0:
		return rayNativeMissed
	case software.Cover <= 0:
		return rayNativeInvented
	}
	gap := native.Depth - software.Depth
	near := min(native.Depth, software.Depth)
	switch {
	case gap > rayTolerance*near:
		return rayNativeFarther
	case -gap > rayTolerance*near:
		return rayNativeNearer
	}
	return raySame
}

func TestRayAgreementSortsEachWayTheTwoCanDiffer(t *testing.T) {
	hit := func(depth float32) frame.Pixel { return frame.Pixel{Cover: 1, Depth: depth} }
	miss := frame.Pixel{}
	for name, test := range map[string]struct {
		software, native frame.Pixel
		want             rayVerdict
	}{
		"same":          {hit(10), hit(10 * (1 + 1e-7)), raySame},
		"farther":       {hit(10), hit(10.01), rayNativeFarther},
		"nearer":        {hit(10), hit(9.99), rayNativeNearer},
		"native missed": {hit(10), miss, rayNativeMissed},
		"invented":      {miss, hit(10), rayNativeInvented},
		"both missed":   {miss, miss, rayBothMissed},
	} {
		if got := rayAgreement(test.software, test.native); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}
}
