package painting

import (
	"context"
	"fmt"
	"image"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

type nightStyle struct {
	start, full float64
	outline     bool
}

// NewStyle makes the paint pass of a named style, "nocturne" or
// "nocturne-outline". Paint applies from depth start and is fully flat by
// depth full. It refuses a start below zero, a full not past start, and a
// style it does not know.
func NewStyle(name string, start, full float64) (trace.PaintPass, error) {
	if !(start >= 0 && full > start && full <= math.MaxFloat64) {
		return nil, fmt.Errorf("painting: need finite 0 <= start < full")
	}
	switch name {
	case "nocturne", "nocturne-outline":
		return nightStyle{start, full, name == "nocturne-outline"}, nil
	default:
		return nil, fmt.Errorf("painting: unknown style %q", name)
	}
}

// OutlineNocturne is the night style with ink lines drawn along the edges
// and folds of what is near. See NewStyle for start and full.
func OutlineNocturne(start, full float64) (trace.PaintPass, error) {
	return NewStyle("nocturne-outline", start, full)
}

// Nocturne is the night style without outlines. See NewStyle for start
// and full.
func Nocturne(start, full float64) (trace.PaintPass, error) { return NewStyle("nocturne", start, full) }

// Capture says what reference pictures the style needs. The plain style
// needs none. The outlined one asks for a picture of the visible scene,
// with radiance and normals, no larger than 640 pixels on its long side.
func (s nightStyle) Capture(view trace.PaintView) (trace.CaptureSpec, error) {
	if !s.outline {
		return trace.CaptureSpec{}, nil
	}
	const longest = 640
	size := view.Size()
	if extent := max(size.X, size.Y); extent > longest {
		size = image.Pt(max(1, int(float64(size.X)/float64(extent)*longest)), max(1, int(float64(size.Y)/float64(extent)*longest)))
	}
	return trace.CaptureSpec{Size: size, Visible: &trace.LayerSpec{Channels: trace.PaintRadiance | trace.PaintOutwardNormal | trace.PaintRadialCurvature}, Distant: &trace.DistantSpec{Start: s.start, LayerSpec: trace.LayerSpec{Channels: trace.PaintRadiance}}}, nil
}

// Prepare builds the sampler that paints a query. Beyond the start depth
// it gives the night colour as the base, flattened with distance. The
// outlined style reads its colour from a canvas painted from the distant
// reference, and lays ink marks where the visible reference has lines. It
// refuses missing references or camera, and stops when the context ends.
func (s nightStyle) Prepare(ctx context.Context, input trace.PaintInput) (trace.PaintSampler, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.outline {
		return func(q trace.PaintQuery) trace.PaintResult {
			if q.Hit.Kind == trace.HitMissing || q.Hit.Depth <= s.start {
				return trace.PaintResult{}
			}
			return trace.PaintResult{Base: trace.Ink{Alpha: 1, Premultiplied: nocturneLight(q.Ray.Dir, q.Traced.Light().Luminance(), q.Hit.Kind == trace.HitSky)}, Flatten: maths.Smooth(s.start, s.full, q.Hit.Depth)}
		}, nil
	}
	visible, distant := input.Refs.Visible, input.Refs.Distant
	if visible == nil || distant == nil {
		return nil, fmt.Errorf("painting: outlined Nocturne needs visible and distant references")
	}
	center, ok := input.View.RayAt(trace.UV{U: .5, V: .5})
	if !ok {
		return nil, fmt.Errorf("painting: invalid camera")
	}
	features, err := Analyze(ctx, visible, center.At)
	if err != nil {
		return nil, err
	}
	size := distant.Size()
	canvas, err := NewCanvas(ctx, distant, func(p image.Point, tex trace.ReferenceSample) trace.Ink {
		if tex.Hit.Available&trace.PaintRadiance == 0 {
			return trace.Ink{}
		}
		uv := trace.UV{U: max(0, min(1, (float64(p.X)+.5)/float64(size.X))), V: max(0, min(1, (float64(p.Y)+.5)/float64(size.Y)))}
		ray, _ := input.View.RayAt(uv)
		return trace.Ink{Alpha: 1, Premultiplied: nocturneLight(ray.Dir, tex.Radiance.Luminance(), tex.Hit.Kind == trace.HitSky)}
	})
	if err != nil {
		return nil, err
	}
	visSize := visible.Size()
	return func(q trace.PaintQuery) trace.PaintResult {
		var result trace.PaintResult
		if q.Hit.Depth > s.start {
			if ink, ok := canvas.Sample(q.UV, q.Hit); ok {
				result.Base = ink
				result.Flatten = maths.Smooth(s.start, s.full, q.Hit.Depth)
			}
		}
		if q.Hit.Kind == trace.HitSurface {
			x, y := min(visSize.X-1, int(q.UV.U*float64(visSize.X))), min(visSize.Y-1, int(q.UV.V*float64(visSize.Y)))
			tex, ok := visible.At(x, y)
			if ok && compatible(q.Hit, tex.Hit) {
				f, _ := features.At(x, y)
				opacity := 0.
				switch {
				case f.Lines&Silhouette != 0:
					opacity = .70
				case f.Lines&Crease != 0:
					opacity = .54
				case f.Lines&Suggestive != 0:
					opacity = .40
				case f.Lines&(Ridge|Valley) != 0:
					opacity = .24
				}
				result.Marks = trace.Ink{Alpha: opacity, Premultiplied: maths.RGB(.011, .021, .044).Scale(opacity)}
			}
		}
		return result
	}, nil
}
