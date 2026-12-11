package trace

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observability"
)

// observedCount is how many observations the metrics hold under name, read
// from the scrape the way a consumer reads it. It is zero before the first.
func observedCount(t testing.TB, name string) int {
	t.Helper()
	response := httptest.NewRecorder()
	observability.Handler().ServeHTTP(response,
		httptest.NewRequest(http.MethodGet, "/metrics", nil))
	prefix := name + "_count "
	for _, line := range strings.Split(response.Body.String(), "\n") {
		if text, ok := strings.CutPrefix(line, prefix); ok {
			count, err := strconv.Atoi(strings.TrimSpace(text))
			if err != nil {
				t.Fatal(err)
			}
			return count
		}
	}
	return 0
}

// observedHands is a paint of the given number of trivial hands, all in
// the stack.
func observedHands(count int) Paint {
	var conf Paint
	for i := range count {
		conf.Hands = append(conf.Hands, HandSpec{
			Hand: lampProofFilm{maths.RGB(1, .1, .1), .8}})
		conf.Stack = append(conf.Stack, HandID(i+1))
	}
	return conf
}

// TestPaintStagesObserveOncePerCaptureAndPerHand checks that a capture and
// a hand's preparation each record one observation under their names, for
// one hand and for two, and that the pass's capture counts as a capture.
func TestPaintStagesObserveOncePerCaptureAndPerHand(t *testing.T) {
	cases := map[string]struct {
		conf              Paint
		captures, prepare int
	}{
		"one hand":  {observedHands(1), 1, 1},
		"two hands": {observedHands(2), 2, 2},
		"a hand and a pass": {func() Paint {
			conf := observedHands(1)
			conf.Pass = plainPass{}
			return conf
		}(), 2, 2},
	}
	for name, c := range cases {
		captured := observedCount(t, paintCaptureSeconds)
		prepared := observedCount(t, paintPrepareSeconds)
		standingPainted(t, c.conf)
		if got := observedCount(t, paintCaptureSeconds) - captured; got != c.captures {
			t.Errorf("%s: %d capture observations, want %d", name, got, c.captures)
		}
		if got := observedCount(t, paintPrepareSeconds) - prepared; got != c.prepare {
			t.Errorf("%s: %d prepare observations, want %d", name, got, c.prepare)
		}
	}
}

// refusingHand is a hand whose capture is refused, or, when capture is
// allowed, whose preparation is refused.
type refusingHand struct{ capture bool }

func (h refusingHand) Capture(PaintView) (CaptureSpec, error) {
	if h.capture {
		return CaptureSpec{}, nil
	}
	return CaptureSpec{}, errors.New("refused capture")
}

func (refusingHand) PrepareHand(context.Context, PaintInput) (HandSampler, error) {
	return nil, errors.New("refused preparation")
}

// TestRefusedStagesAreNotObserved checks that a capture or a preparation
// that fails records no time, as door observes only a frame it drew, so
// refusals do not pull the histograms toward nothing.
func TestRefusedStagesAreNotObserved(t *testing.T) {
	for name, hand := range map[string]refusingHand{
		"capture": {capture: false}, "preparation": {capture: true},
	} {
		captured := observedCount(t, paintCaptureSeconds)
		prepared := observedCount(t, paintPrepareSeconds)
		conf := Paint{Hands: []HandSpec{{Hand: hand}}, Stack: []HandID{1}}
		if _, err := RenderPaint(t.Context(), standingRequest(), conf); err == nil {
			t.Fatalf("%s: a refusing hand rendered", name)
		}
		wantCaptures := 0
		if hand.capture {
			wantCaptures = 1
		}
		if got := observedCount(t, paintCaptureSeconds) - captured; got != wantCaptures {
			t.Errorf("%s: %d capture observations, want %d", name, got, wantCaptures)
		}
		if got := observedCount(t, paintPrepareSeconds) - prepared; got != 0 {
			t.Errorf("%s: %d prepare observations, want none", name, got)
		}
	}
}

// TestEmptyPaintObservesNothing is the anti-test: the plain path never
// reaches a stage, so it records nothing, and its frame is the ordinary one.
func TestEmptyPaintObservesNothing(t *testing.T) {
	captured := observedCount(t, paintCaptureSeconds)
	prepared := observedCount(t, paintPrepareSeconds)
	painted := standingPainted(t, Paint{})
	if observedCount(t, paintCaptureSeconds) != captured ||
		observedCount(t, paintPrepareSeconds) != prepared {
		t.Fatal("an empty paint reached an observed stage")
	}
	if at := standingSame(standingOrdinary(t), painted); at >= 0 {
		t.Fatalf("empty paint differs from the ordinary render at pixel %d", at)
	}
}

// TestPaintObservationsLeaveTheFrameAlone checks that a hand's frame is the
// same whether or not memory stages are on, since both are diagnostic.
func TestPaintObservationsLeaveTheFrameAlone(t *testing.T) {
	conf := observedHands(1)
	t.Setenv(observability.MemoryStagesVariable, "")
	quiet := standingPainted(t, conf)
	t.Setenv(observability.MemoryStagesVariable, "1")
	loud := standingPainted(t, conf)
	if at := standingSame(quiet, loud); at >= 0 {
		t.Fatalf("memory stages changed pixel %d", at)
	}
}

// stderrDuring runs work with the process's stderr captured, and returns
// what was written to it.
func stderrDuring(t *testing.T, work func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	previous := os.Stderr
	os.Stderr = writer
	work()
	os.Stderr = previous
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

// TestPaintMemoryStagesOnlyWhenTheVariableIsSet checks that the two stage
// lines appear when SLAYER_MEMORY_STAGES is set and not when it is not.
func TestPaintMemoryStagesOnlyWhenTheVariableIsSet(t *testing.T) {
	conf := observedHands(1)
	t.Setenv(observability.MemoryStagesVariable, "")
	if got := stderrDuring(t, func() { standingPainted(t, conf) }); strings.Contains(got, "paint-") {
		t.Fatalf("stage lines written with the variable unset: %s", got)
	}
	t.Setenv(observability.MemoryStagesVariable, "1")
	got := stderrDuring(t, func() { standingPainted(t, conf) })
	for _, stage := range []string{paintCaptureStage, paintPrepareStage} {
		if !strings.Contains(got, `"stage":"`+stage+`"`) {
			t.Errorf("no %s line with the variable set: %s", stage, got)
		}
	}
	if stage := paintCaptureStage; stage != "paint-capture-after" ||
		paintPrepareStage != "paint-prepare-after" {
		t.Errorf("stage names drifted from the brief: %s", stage)
	}
}

// TestReportMemoryStageIsOptIn checks the helper writes only when enabled.
func TestReportMemoryStageIsOptIn(t *testing.T) {
	var out bytes.Buffer
	reportMemoryStage(&out, false, "paint-capture-after")
	if out.Len() != 0 {
		t.Fatal("a disabled report wrote a line")
	}
	reportMemoryStage(&out, true, "paint-capture-after")
	if !strings.Contains(out.String(), `"stage":"paint-capture-after"`) {
		t.Fatalf("an enabled report omitted the stage: %s", out.String())
	}
}
