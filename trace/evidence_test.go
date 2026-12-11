package trace

import (
	"compress/gzip"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestPaintEvidenceRetainsCaptureAndStrokeOrder(t *testing.T) {
	ctx, e := WithPaintEvidence(t.Context())
	finish := beginPaintStage(ctx, "capture")
	size := image.Pt(2, 1)
	recordPaintReferences(ctx, PaintReferences{Visible: &Reference{size: size, pix: []ReferenceSample{
		{Hit: SurfaceSample{Kind: HitSky, Depth: math.Inf(1)}},
		{Hit: SurfaceSample{Kind: HitSurface, Surface: 9, Region: 7, Depth: 3, Available: PaintRadiance}, Radiance: maths.RGB(1, 2, 3)},
	}}})
	finish()
	RecordPaintStrokes(ctx, "oil", []uint64{17, 12})
	dir, err := e.Write(t.TempDir(), size, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "metrics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m paintManifest
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m.Version != 1 || m.Size != size || m.Moment != time.Second || m.Stages["capture"] <= 0 || len(m.Stages) != 1 || len(m.References) != 1 || len(m.Plans) != 1 {
		t.Fatalf("bad manifest %+v", m)
	}
	ref := m.References[0]
	if ref.Width != 2 || ref.Height != 1 || ref.Layer != "visible" {
		t.Fatal(ref)
	}
	f, err := os.Open(filepath.Join(dir, ref.Preview))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	pic, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, skyAlpha := pic.At(0, 0).RGBA()
	r, _, _, surfaceAlpha := pic.At(1, 0).RGBA()
	if skyAlpha != 0 || r != 65535 || surfaceAlpha != 65535 {
		t.Fatal("preview did not distinguish missing from present radiance")
	}
	points := readEvidenceRows[struct {
		Hit struct {
			Kind    HitKind
			Depth   *float64
			Surface SurfaceID
			Region  RegionID
		}
		Radiance maths.Light
	}](t, dir, ref.File)
	if len(points) != 2 || points[0].Hit.Kind != HitSky || points[0].Hit.Depth != nil || points[1].Hit.Depth == nil || *points[1].Hit.Depth != 3 || points[1].Hit.Surface != 9 || points[1].Hit.Region != 7 || points[1].Radiance != maths.RGB(1, 2, 3) {
		t.Fatalf("wrong captured samples %+v", points)
	}
	plan := m.Plans[0]
	marks := readEvidenceRows[uint64](t, dir, plan.File)
	if plan.Hand != "oil" || plan.Count != 2 || len(marks) != 2 || marks[0] != 17 || marks[1] != 12 {
		t.Fatalf("wrong stroke order: %+v %v", plan, marks)
	}
}

func readEvidenceRows[T any](t *testing.T, dir, name string) []T {
	t.Helper()
	file, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	d := json.NewDecoder(z)
	var rows []T
	for {
		var row T
		err := d.Decode(&row)
		if err == io.EOF {
			return rows
		}
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
}

func TestPaintEvidenceRemovesFailedExports(t *testing.T) {
	root := t.TempDir()
	ctx, e := WithPaintEvidence(t.Context())
	RecordPaintStrokes(ctx, "invalid", []float64{math.NaN()})
	if _, err := e.Write(root, image.Pt(1, 1), 0); err == nil {
		t.Fatal("accepted non-JSON stroke")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("incomplete proof left behind: %v %v", entries, err)
	}
}

func TestDisabledPaintEvidenceDoesNotAllocate(t *testing.T) {
	ctx := t.Context()
	strokes := []int{5, 7}
	ref := PaintReferences{Visible: new(Reference)}
	if got := testing.AllocsPerRun(100, func() {
		end := beginPaintStage(ctx, "planning")
		recordPaintReferences(ctx, ref)
		RecordPaintStrokes(ctx, "oil", strokes)
		end()
	}); got != 0 {
		t.Fatalf("disabled stage hooks allocated %v", got)
	}
}

// Run through both final row paths, keeping the actual input to Prepare. This
// catches accidentally measuring only style.Capture (a declaration) or only
// one final sampler path, and guards the pixels against instrumentation.
func TestPaintEvidenceInProductionRender(t *testing.T) {
	for _, exact := range []int{0, 3} {
		req := PaintRequest{World: thing.NewWorld(), Size: image.Pt(4, 3), RaysPerSide: 2, ExactSamples: exact}
		var captured *Reference
		pass := passFixture{spec: CaptureSpec{Size: image.Pt(2, 2), Visible: &LayerSpec{Channels: PaintRadiance}}, prepare: func(in PaintInput) PaintSampler {
			captured = in.Refs.Visible
			return func(PaintQuery) PaintResult {
				return PaintResult{Marks: Ink{Alpha: 1, Premultiplied: maths.Grey(0.25)}}
			}
		}}
		ctrl, err := RenderPaintPass(t.Context(), req, pass)
		if err != nil {
			t.Fatal(err)
		}
		ctx, e := WithPaintEvidence(t.Context())
		got, err := RenderPaintPass(ctx, req, pass)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ctrl.Pix, got.Pix) {
			t.Fatalf("exact=%d: evidence changed render", exact)
		}
		for _, stage := range []string{"capture", "planning", "render"} {
			if e.stages[stage] <= 0 {
				t.Fatalf("exact=%d: missing %s wall duration: %v", exact, stage, e.stages)
			}
		}
		if len(e.references) != 1 || captured == nil || e.references[0].Visible != captured {
			t.Fatalf("exact=%d: did not retain the capture passed to planner", exact)
		}
	}
}
