package hand

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

// TestFittedScalesTheLongSideAndKeepsTheShape proves a size over the
// limit comes down to it on its long side, in either direction, with its
// shape kept, and a size at or under the limit is left alone.
func TestFittedScalesTheLongSideAndKeepsTheShape(t *testing.T) {
	cases := map[string]struct{ size, want image.Point }{
		"wide":   {image.Pt(1920, 1080), image.Pt(640, 360)},
		"tall":   {image.Pt(1000, 4000), image.Pt(160, 640)},
		"exact":  {image.Pt(640, 480), image.Pt(640, 480)},
		"small":  {image.Pt(48, 32), image.Pt(48, 32)},
		"sliver": {image.Pt(6400, 1), image.Pt(640, 1)},
	}
	for name, c := range cases {
		if got := fitted(c.size, longestSide); got != c.want {
			t.Errorf("%s: %v fitted to %v, want %v", name, c.size, got, c.want)
		}
	}
}

// TestCaptureAsksForTheFourChannels proves the capture is of the visible
// reference only, with radiance, reflectance, anchors and outward
// normals, and no distant one.
func TestCaptureAsksForTheFourChannels(t *testing.T) {
	made, err := newWatercolor("", nil)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := made.Capture(trace.PaintView{})
	if err != nil {
		t.Fatal(err)
	}
	want := trace.PaintRadiance | trace.PaintReflectance | trace.PaintAnchor |
		trace.PaintOutwardNormal
	if spec.Visible == nil || spec.Visible.Channels != want ||
		spec.Distant != nil {
		t.Errorf("got %+v, want only the visible layer with %v", spec, want)
	}
}

// TestAMediumKeepsItsStrokesBySurface proves the medium says so, which
// is what the paint's refusal of a moment portal reads.
func TestAMediumKeepsItsStrokesBySurface(t *testing.T) {
	made, err := newWatercolor("", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !made.KeyedBySurface() {
		t.Error("the medium does not say it is keyed by surface")
	}
}

// listStroke is a whole stroke of a surface and a seed, from a palette's
// pigment nearest a grey.
func listStroke(t *testing.T, surface trace.SurfaceID, seed uint64) stroke {
	t.Helper()
	made, err := newWatercolor("", nil)
	if err != nil {
		t.Fatal(err)
	}
	mix := made.palette.Nearest(maths.Grey(.5))
	paint, err := layerOf(mix)
	if err != nil {
		t.Fatal(err)
	}
	return stroke{seed: seed, surface: surface,
		path:   []maths.Vec{maths.V(0, 0, 0), maths.V(.5, 0, .25)},
		facing: maths.V(0, 1, 0), radius: .125, scale: 2, mix: mix,
		paint: paint, opacity: 1}
}

// TestWriteStrokesWritesOneLineAStroke proves each stroke is one line, in
// draw order, with its surface, radius, seed and every point of its path,
// and that a field has no space in it, so a line splits on spaces.
func TestWriteStrokesWritesOneLineAStroke(t *testing.T) {
	strokes := []stroke{listStroke(t, 3, 0xab), listStroke(t, 7, 0xcd)}
	var text strings.Builder
	if err := writeStrokes(&text, strokes); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(text.String(), "\n"), "\n")
	if len(lines) != len(strokes) {
		t.Fatalf("%d lines for %d strokes:\n%s", len(lines), len(strokes), text.String())
	}
	for index, want := range [][]string{
		{"1", "surface=3", "radius=0.125", "scale=2", "seed=ab",
			"path=0,0,0;0.5,0,0.25"},
		{"2", "surface=7", "radius=0.125", "scale=2", "seed=cd",
			"path=0,0,0;0.5,0,0.25"},
	} {
		fields := strings.Fields(lines[index])
		if len(fields) != len(want)+2 {
			t.Fatalf("line %d has %d fields: %q", index+1, len(fields), lines[index])
		}
		for _, field := range want {
			if !strings.Contains(lines[index], " "+field) &&
				!strings.HasPrefix(lines[index], field+" ") {
				t.Errorf("line %d lacks %q: %q", index+1, field, lines[index])
			}
		}
	}
}

// TestWriteStrokesOfNoneWritesNothing proves an empty list is empty text.
func TestWriteStrokesOfNoneWritesNothing(t *testing.T) {
	var text strings.Builder
	if err := writeStrokes(&text, nil); err != nil || text.Len() != 0 {
		t.Errorf("got %q, %v", text.String(), err)
	}
}

// brokenWriter is a writer that always fails.
type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errBroken }

var errBroken = errors.New("the writer is broken")

// TestWriteStrokesGivesTheWritersError proves a write that fails is
// reported, and not dropped.
func TestWriteStrokesGivesTheWritersError(t *testing.T) {
	err := writeStrokes(brokenWriter{}, []stroke{listStroke(t, 1, 1)})
	if !errors.Is(err, errBroken) {
		t.Errorf("got %v, want the writer's error", err)
	}
}
