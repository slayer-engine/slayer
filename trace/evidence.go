package trace

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/slayer-engine/ninjafilm/colour"
)

// PaintEvidence belongs to one frame. Capture and planning append immutable
// inputs on the preparation goroutine; final-ray workers never touch it.
// Write after rendering, so compression and disk I/O do not enter stage times.
type PaintEvidence struct {
	stages     map[string]time.Duration
	references []PaintReferences
	plans      []strokeEvidence
}

type paintEvidenceKey struct{}

// WithPaintEvidence opts one render into retaining its real planning inputs.
func WithPaintEvidence(ctx context.Context) (context.Context, *PaintEvidence) {
	e := &PaintEvidence{stages: make(map[string]time.Duration)}
	return context.WithValue(ctx, paintEvidenceKey{}, e), e
}

// evidenceFor returns the evidence a context is collecting for a painting,
// or nil when it holds none, in which case nothing is recorded.
func evidenceFor(ctx context.Context) *PaintEvidence {
	e, _ := ctx.Value(paintEvidenceKey{}).(*PaintEvidence)
	return e
}

// beginPaintStage starts timing a named stage of the painting. The
// function it returns stops the timer and adds the time to that stage. Its
// result does nothing when the context collects no evidence.
func beginPaintStage(ctx context.Context, name string) func() {
	e := evidenceFor(ctx)
	if e == nil {
		return func() {}
	}
	start := time.Now()
	return func() { e.stages[name] += time.Since(start) }
}

// recordPaintReferences keeps the reference pictures a painting captured,
// when the context collects evidence and at least one picture was made.
func recordPaintReferences(ctx context.Context, refs PaintReferences) {
	if e := evidenceFor(ctx); e != nil && (refs.Visible != nil || refs.Distant != nil) {
		e.references = append(e.references, refs)
	}
}

type strokeEvidence struct {
	name  string
	count int
	write func(*json.Encoder) error
}

// RecordPaintStrokes retains the exact immutable slice accepted by the stroke
// index. A hand that does not plan paths can omit this call.
func RecordPaintStrokes[T any](ctx context.Context, name string, strokes []T) {
	if e := evidenceFor(ctx); e != nil {
		e.plans = append(e.plans, strokeEvidence{name, len(strokes), func(enc *json.Encoder) error {
			for i := range strokes {
				if err := enc.Encode(&strokes[i]); err != nil {
					return err
				}
			}
			return nil
		}})
	}
}

type referenceFile struct {
	Preview string `json:"radiance_preview,omitempty"`
	Layer   string `json:"layer"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	File    string `json:"file"`
}
type strokeFile struct {
	Hand  string `json:"hand"`
	Count int    `json:"count"`
	File  string `json:"file"`
}
type paintManifest struct {
	Version    int                      `json:"version"`
	Size       image.Point              `json:"frame_size"`
	Moment     time.Duration            `json:"moment_ns"`
	Stages     map[string]time.Duration `json:"stage_ns"`
	References []referenceFile          `json:"references"`
	Plans      []strokeFile             `json:"stroke_lists"`
}

// Write creates a fresh frame directory under root. metrics.json is written
// last; a failure removes the incomplete frame and is reported to the caller.
func (e *PaintEvidence) Write(root string, size image.Point, moment time.Duration) (string, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "frame-")
	if err != nil {
		return "", err
	}
	if err = e.writeFrame(dir, size, moment); err != nil {
		_ = os.RemoveAll(dir)
		return "", fmt.Errorf("write paint evidence: %w", err)
	}
	return dir, nil
}

// writeFrame writes the evidence of one frame into dir: each captured
// reference as compressed lines with a preview picture when it has
// radiance, each stroke plan as compressed lines, and a metrics file that
// names them all with the stage times.
func (e *PaintEvidence) writeFrame(dir string, size image.Point, moment time.Duration) error {
	m := paintManifest{Version: 1, Size: size, Moment: moment, Stages: e.stages, References: []referenceFile{}, Plans: []strokeFile{}}
	for i, refs := range e.references {
		for _, layer := range []struct {
			name string
			ref  *Reference
		}{{"visible", refs.Visible}, {"distant", refs.Distant}} {
			if layer.ref == nil {
				continue
			}
			name := fmt.Sprintf("references-%03d-%s.jsonl.gz", i, layer.name)
			if err := compressedJSON(filepath.Join(dir, name), layer.ref.writeEvidence); err != nil {
				return err
			}
			meta := referenceFile{Layer: layer.name, Width: layer.ref.size.X, Height: layer.ref.size.Y, File: name}
			preview := fmt.Sprintf("references-%03d-%s.png", i, layer.name)
			if made, err := layer.ref.writePreview(filepath.Join(dir, preview)); err != nil {
				return err
			} else if made {
				meta.Preview = preview
			}
			m.References = append(m.References, meta)
		}
	}
	for i, p := range e.plans {
		name := fmt.Sprintf("strokes-%03d.jsonl.gz", i)
		if err := compressedJSON(filepath.Join(dir, name), p.write); err != nil {
			return err
		}
		m.Plans = append(m.Plans, strokeFile{p.name, p.count, name})
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "metrics.json"), append(raw, '\n'), 0600)
}

// A clamped sRGB preview for visual comparison; the JSONL remains the
// authoritative, unclipped linear capture. Absent radiance is transparent.
func (ref *Reference) writePreview(path string) (bool, error) {
	var pic *image.RGBA
	for i, s := range ref.pix {
		if s.Hit.Available&PaintRadiance == 0 {
			continue
		}
		if pic == nil {
			pic = image.NewRGBA(image.Rectangle{Max: ref.size})
		}
		rgb := s.Radiance
		pic.SetRGBA(i%ref.size.X, i/ref.size.X, color.RGBA{R: colour.Encode(rgb.R), G: colour.Encode(rgb.G), B: colour.Encode(rgb.B), A: 255})
	}
	if pic == nil {
		return false, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return false, err
	}
	err = png.Encode(f, pic)
	closeErr := f.Close()
	if err != nil {
		return false, err
	}
	return true, closeErr
}

// JSON cannot represent +Inf (the sky depth). Use null only for that sentinel;
// other invalid depths fail encoding, rather than silently becoming sky.
func (ref *Reference) writeEvidence(enc *json.Encoder) error {
	for i := range ref.pix {
		s := &ref.pix[i]
		d := &s.Hit.Depth
		if s.Hit.Kind == HitSky && math.IsInf(*d, 1) {
			d = nil
		}
		hit := struct {
			*SurfaceSample
			Depth *float64
		}{&s.Hit, d}
		if err := enc.Encode(struct {
			*ReferenceSample
			Hit any
		}{s, hit}); err != nil {
			return err
		}
	}
	return nil
}

// compressedJSON creates the file at path and writes into it, gzipped, the
// lines that write encodes. It returns the first error met.
func compressedJSON(path string, write func(*json.Encoder) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return writeCompressed(f, write)
}

// writeCompressed gzips what write encodes into f and closes f. It
// returns the encoding error first, then the gzip error, then the close
// error, and closes everything whichever it returns.
func writeCompressed(f io.WriteCloser, write func(*json.Encoder) error) error {
	z := gzip.NewWriter(f)
	err := write(json.NewEncoder(z))
	zipErr := z.Close()
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if zipErr != nil {
		return zipErr
	}
	return closeErr
}
