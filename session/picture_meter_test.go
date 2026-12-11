package session

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
)

// TestTheLogAverageIsTheGeometricMean says that the meter reads a
// picture of two greys, one a hundred times the other, as their
// geometric mean: a tenth of the brighter, not half of it, so one bright
// region does not set the exposure alone.
func TestTheLogAverageIsTheGeometricMean(t *testing.T) {
	drawn := &frame.Frame{W: 2, H: 1, Pix: []frame.Pixel{
		{R: 1, G: 1, B: 1}, {R: 0.01, G: 0.01, B: 0.01}}}
	got, lit := logAverage(drawn)
	if !lit || math.Abs(got-0.1) > 1e-6 {
		t.Errorf("log-average %v (lit %v), want 0.1", got, lit)
	}
}

// TestADarkPictureMetersNothing is the anti-test: a picture of no light,
// or of none at all, is not lit, and the meter leaves the exposure.
func TestADarkPictureMetersNothing(t *testing.T) {
	dark := &frame.Frame{W: 2, H: 1, Pix: make([]frame.Pixel, 2)}
	if _, lit := logAverage(dark); lit {
		t.Error("a black picture is lit")
	}
	if _, lit := logAverage(nil); lit {
		t.Error("no picture is lit")
	}
}

// shadowedAverage is the log-average luminance of the glass study of
// September at the sky meter's exposure, which asked 1,064 times.
const shadowedAverage = 0.0001692

// A picture that is mostly shadow asks the meter for a thousand times
// the light, and is brightened only by the meter's most, four times
// where the film does not say, and held there.
func TestTheMeterBrightensNoMoreThanItsMost(t *testing.T) {
	got, held := meteredExposure(shadowedAverage, 0)
	if got != meterMostUnsaid || !held {
		t.Errorf("a shadowed picture is printed at %v (held %v), want %v",
			got, held, meterMostUnsaid)
	}
}

// Anti: the meter darkens freely. A picture ten times the grey card is
// printed at a tenth, however small the most, and is not held.
func TestTheMeterDarkensFreely(t *testing.T) {
	for _, most := range []float64{0, 1, 4} {
		got, held := meteredExposure(10*meterGrey, most)
		if math.Abs(got-0.1) > 1e-12 || held {
			t.Errorf("with a most of %v a bright picture is printed at "+
				"%v (held %v), want 0.1", most, got, held)
		}
	}
}

// A film's own most is the meter's: a most of eight lets a picture that
// asks five times have all five, and a most of two holds it at two.
func TestAFilmsMostIsTheMeters(t *testing.T) {
	average := meterGrey / 5
	for _, each := range []struct {
		most, want float64
		held       bool
	}{{8, 5, false}, {2, 2, true}} {
		got, held := meteredExposure(average, each.most)
		if math.Abs(got-each.want) > 1e-12 || held != each.held {
			t.Errorf("with a most of %v a picture asking five is printed "+
				"at %v (held %v), want %v (held %v)", each.most, got, held,
				each.want, each.held)
		}
	}
}
