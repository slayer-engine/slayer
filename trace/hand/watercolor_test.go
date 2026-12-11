package hand_test

import (
	"image"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

// watercolorKeys are the controls of the watercolor hand, each with the
// top of its range. The bottom of every range is zero.
var watercolorKeys = map[string]float64{
	"hardness": 1, "splay": 1, "density": 1, "intensity": 2, "rim": 1,
	"tooth": 1, "wobble": 1, "cover": 1,
}

// overshoot is how far past the top of a range a refused value lies.
const overshoot = 0.5

// smokeSize is the picture of the smoke render, large enough that the
// planner lays strokes at every layer.
var smokeSize = image.Pt(96, 64)

// TestNewAcceptsWatercolor proves the hand binds with no profile, an
// empty one, every key at its default and every key at the top of its
// range.
func TestNewAcceptsWatercolor(t *testing.T) {
	defaults := map[string]float64{"hardness": .17, "splay": .68,
		"density": .55, "intensity": .91, "rim": .23, "tooth": 1,
		"wobble": .2, "cover": 1}
	for name, profile := range map[string]map[string]float64{
		"nil": nil, "empty": {}, "defaults": defaults, "top": watercolorKeys,
	} {
		if _, err := hand.New("watercolor", "", profile); err != nil {
			t.Errorf("%s profile: %v", name, err)
		}
	}
}

// TestWatercolorRefusesAValueOutOfRangeNamingItsKey proves each control
// refuses a value under zero and one over its top, and names the key,
// while the same key at the top of its range is taken. Intensity takes
// 1.5, which any other control refuses.
func TestWatercolorRefusesAValueOutOfRangeNamingItsKey(t *testing.T) {
	for key, top := range watercolorKeys {
		if _, err := hand.New("watercolor", "",
			map[string]float64{key: top}); err != nil {
			t.Errorf("%s at its top %v: %v", key, top, err)
		}
		for _, value := range []float64{-overshoot, top + overshoot} {
			got, err := hand.New("watercolor", "",
				map[string]float64{key: value})
			if err == nil || got != nil {
				t.Errorf("%s of %v: want a refusal, got %v, %v", key, value,
					got, err)
				continue
			}
			if !strings.Contains(err.Error(), key) {
				t.Errorf("%s of %v: %q does not name the key", key, value, err)
			}
		}
	}
	if _, err := hand.New("watercolor", "",
		map[string]float64{"intensity": 1.5}); err != nil {
		t.Errorf("intensity of 1.5: %v", err)
	}
	if _, err := hand.New("watercolor", "",
		map[string]float64{"hardness": 1.5}); err == nil {
		t.Error("hardness of 1.5 was taken")
	}
}

// TestWatercolorRefusesWhatTheGridTakes proves a key of the grid is an
// unknown key to watercolor, naming it, and an unknown palette is refused.
func TestWatercolorRefusesWhatTheGridTakes(t *testing.T) {
	_, err := hand.New("watercolor", "", map[string]float64{"cell": 1})
	if err == nil || !strings.Contains(err.Error(), `"cell"`) {
		t.Errorf("cell: got %v", err)
	}
	_, err = hand.New("watercolor", "no-such", nil)
	if err == nil || !strings.Contains(err.Error(), `"no-such"`) {
		t.Errorf("palette: got %v", err)
	}
}

// TestWatercolorNeedsAReference proves a hand prepared with no visible
// reference says so and returns no sampler.
func TestWatercolorNeedsAReference(t *testing.T) {
	made, err := hand.New("watercolor", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := made.PrepareHand(t.Context(), trace.PaintInput{})
	if err == nil || sample != nil ||
		!strings.Contains(err.Error(), "visible reference") {
		t.Errorf("got %v, %v", sample != nil, err)
	}
}

// TestWatercolorOfNoCoverIsPlain proves a watercolor hand of cover zero
// renders bit for bit as the plain trace does, and that the comparison can
// fail: at a cover of one half the frame differs.
func TestWatercolorOfNoCoverIsPlain(t *testing.T) {
	plain, err := trace.RenderPaint(t.Context(), request(), trace.Paint{})
	if err != nil {
		t.Fatal(err)
	}
	for cover, want := range map[float64]bool{0: false, .5: true} {
		made, err := hand.New("watercolor", "", map[string]float64{"cover": cover})
		if err != nil {
			t.Fatal(err)
		}
		if got := differs(plain, paintWith(t, made)); got != want {
			t.Errorf("cover %v: differs is %v, want %v", cover, got, want)
		}
	}
}

// scraped is the value a metric has in the scrape, taken from the metric
// itself or, for a histogram, from its count, and whether it was there.
func scraped(t testing.TB, name string) (float64, bool) {
	t.Helper()
	response := httptest.NewRecorder()
	observability.Handler().ServeHTTP(response,
		httptest.NewRequest(http.MethodGet, "/metrics", nil))
	for _, line := range strings.Split(response.Body.String(), "\n") {
		for _, prefix := range []string{name + " ", name + "_count "} {
			if text, ok := strings.CutPrefix(line, prefix); ok {
				value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
				if err != nil {
					t.Fatal(err)
				}
				return value, true
			}
		}
	}
	return 0, false
}

// paintedDifferently is how many pixels of the frames differ.
func paintedDifferently(a, b *frame.Frame) int {
	count := 0
	for index := range a.Pix {
		if a.Pix[index] != b.Pix[index] {
			count++
		}
	}
	return count
}

// TestWatercolorSmokeRender renders one small scene through the real
// paint at the hand's defaults. It returns no error, paints some pixels
// differently from the plain trace, and records the capture, preparation,
// stroke and overflow metrics.
func TestWatercolorSmokeRender(t *testing.T) {
	req := request()
	req.Size = smokeSize
	plain, err := trace.RenderPaint(t.Context(), req, trace.Paint{})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"slayer_paint_capture_seconds",
		"slayer_paint_prepare_seconds", "slayer_paint_strokes_total"}
	before := map[string]float64{}
	for _, name := range names {
		before[name], _ = scraped(t, name)
	}
	made, err := hand.New("watercolor", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	painted := paintRequest(t, req, made)
	if got := paintedDifferently(plain, painted); got == 0 {
		t.Error("watercolor left every pixel of the picture as it was")
	} else {
		t.Logf("%d of %d pixels differ from the plain trace", got,
			len(plain.Pix))
	}
	for _, name := range names {
		if after, found := scraped(t, name); !found || after <= before[name] {
			t.Errorf("%s did not grow: %v before, %v after", name,
				before[name], after)
		}
	}
	if _, found := scraped(t, "slayer_paint_overflow_total"); !found {
		t.Error("slayer_paint_overflow_total is not reported")
	}
}
