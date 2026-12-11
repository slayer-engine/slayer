package painting

import (
	"context"
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

type referenceGrid struct {
	size  image.Point
	texel func(x, y int) trace.ReferenceSample
}

func (g referenceGrid) Size() image.Point { return g.size }
func (g referenceGrid) At(x, y int) (trace.ReferenceSample, bool) {
	if !image.Pt(x, y).In(image.Rectangle{Max: g.size}) {
		return trace.ReferenceSample{}, false
	}
	s := g.texel(x, y)
	return s, s.Hit.Kind != trace.HitMissing
}
func surfaceTexel(x, y int) trace.ReferenceSample {
	return trace.ReferenceSample{Hit: trace.SurfaceSample{Kind: trace.HitSurface, Region: 2, Depth: 10, Point: maths.V(float64(x), float64(y), 0), Available: trace.PaintRadiance | trace.PaintOutwardNormal, OutwardNormal: maths.ZAxis}, Radiance: maths.Grey(float64(x))}
}

func TestCanvasOwnerDepthAndMargins(t *testing.T) {
	ref := referenceGrid{image.Pt(4, 2), func(x, y int) trace.ReferenceSample {
		p := surfaceTexel(x, y)
		if x < 2 {
			p.Radiance = maths.RGB(1, 0, 0)
		} else {
			p.Radiance = maths.RGB(0, 0, 1)
			if y == 0 {
				p.Hit.Region++
			} else {
				p.Hit.Depth += 5
			}
		}
		return p
	}}
	padded := map[image.Point]bool{}
	c, err := NewCanvas(t.Context(), ref, func(pt image.Point, p trace.ReferenceSample) trace.Ink {
		padded[pt] = true
		return trace.Ink{Alpha: 1, Premultiplied: p.Radiance}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []image.Point{{X: -1}, {Y: -1}, {X: 4}, {Y: 2}, {X: -1, Y: 2}} {
		if !padded[p] {
			t.Fatal("unpainted margin", p)
		}
	}
	for _, v := range []float64{0, .25, .75, 1} {
		for _, u := range []float64{0, .49, .499, .501, .51, 1} {
			p, _ := ref.At(min(3, int(u*4)), min(1, int(v*2)))
			ink, ok := c.Sample(trace.UV{U: u, V: v}, p.Hit)
			if !ok || ink.Premultiplied != p.Radiance || ink.Alpha != 1 {
				t.Fatalf("UV %g,%g: %v %v", u, v, ink, ok)
			}
		}
	}
	if c.Fallbacks() != 0 {
		t.Fatal("controlled silhouette lost a sample")
	}
	h := surfaceTexel(0, 0).Hit
	h.Depth = 90
	if ink, ok := c.Sample(trace.UV{U: .25, V: .5}, h); ok || ink != (trace.Ink{}) || c.Fallbacks() != 1 {
		t.Fatal("unrelated depth did not fall back")
	}
}

func TestFeaturesKeepNearSilhouetteAndInteriorCreases(t *testing.T) {
	ref := referenceGrid{image.Pt(9, 5), func(x, y int) trace.ReferenceSample {
		p := surfaceTexel(x, y)
		if x >= 5 {
			p.Hit.Region++
			p.Hit.Depth += 2
		}
		if x == 2 {
			p.Hit.OutwardNormal = maths.XAxis
		}
		return p
	}}
	f, err := Analyze(t.Context(), ref, maths.V(0, 0, 30))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		x     int
		lines Line
	}{{0, 0}, {1, Crease}, {2, Crease}, {4, Silhouette}, {5, 0}, {8, 0}} {
		got, _ := f.At(v.x, 2)
		if got.Lines != v.lines || math.Abs(got.Flow.V) < .999 || got.Coherence < .99 {
			t.Errorf("x=%d: %+v", v.x, got)
		}
	}
}

func TestCurvatureOnAnalyticProfiles(t *testing.T) {
	for _, trial := range []struct {
		name  string
		curve func(float64) (float64, float64)
		eye   maths.Vec
		line  Line
		want  bool
	}{
		{"radial increasing", func(x float64) (float64, float64) { return -x * x * x / 6, -x * x / 2 }, maths.V(10, 0, 10), Suggestive, true},
		{"radial decreasing", func(x float64) (float64, float64) { return -x * x * x / 6, -x * x / 2 }, maths.V(-10, 0, 10), Suggestive, false},
		{"backfacing", func(x float64) (float64, float64) { return -x * x * x / 6, -x * x / 2 }, maths.V(10, 0, -10), Suggestive, false},
		{"convex crest", func(x float64) (float64, float64) { return math.Cos(x), -math.Sin(x) }, maths.V(3, 0, 10), Ridge, true},
		{"concave trough", func(x float64) (float64, float64) { return -math.Cos(x), math.Sin(x) }, maths.V(3, 0, 10), Valley, true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ref := referenceGrid{image.Pt(17, 7), func(x, y int) trace.ReferenceSample {
				p := surfaceTexel(x, y)
				s := float64(x-8) * .05
				z, slope := trial.curve(s)
				p.Hit.Point = maths.V(s, float64(y-3)*.05, z)
				p.Hit.OutwardNormal = maths.V(-slope, 0, 1).Unit()
				return p
			}}
			f, err := Analyze(t.Context(), ref, trial.eye)
			if err != nil {
				t.Fatal(err)
			}
			center, _ := f.At(8, 3)
			if (center.Lines&trial.line != 0) != trial.want {
				t.Fatalf("center %+v", center)
			}
		})
	}
}

func TestStyleRefusals(t *testing.T) {
	for _, s := range []struct {
		name        string
		start, full float64
	}{{"x", 0, 2}, {"nocturne", -1, 2}, {"nocturne", 2, 2}, {"nocturne", 0, math.Inf(1)}, {"nocturne", math.NaN(), 1}} {
		if _, err := NewStyle(s.name, s.start, s.full); err == nil {
			t.Fatal(s)
		}
	}
	pass, _ := OutlineNocturne(1, 2)
	if _, err := pass.Prepare(t.Context(), trace.PaintInput{}); err == nil {
		t.Fatal("missing references accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := pass.Prepare(ctx, trace.PaintInput{}); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestCapturedRadialCrossingRequiresPositiveDerivative(t *testing.T) {
	for _, rate := range []float64{-1, 0, 1} {
		ref := referenceGrid{image.Pt(7, 5), func(x, y int) trace.ReferenceSample {
			p := surfaceTexel(x, y)
			p.Hit.Available |= trace.PaintRadialCurvature
			p.Hit.Radial = trace.RadialCurvature{Value: float64(x) - 2.5, Derivative: rate}
			return p
		}}
		f, err := Analyze(t.Context(), ref, maths.V(4, 2, 10))
		if err != nil {
			t.Fatal(err)
		}
		for x := range 7 {
			p, _ := f.At(x, 2)
			if (p.Lines&Suggestive != 0) != (x == 3 && rate > 0) {
				t.Fatalf("rate %g at x=%d produced %+v", rate, x, p)
			}
		}
	}
}

func TestCanvasRejectsInvalidInkAndCancelledPreparation(t *testing.T) {
	ref := referenceGrid{image.Pt(2, 2), surfaceTexel}
	for _, ink := range []trace.Ink{{Alpha: math.NaN()}, {Alpha: 0, Premultiplied: maths.Grey(1)}, {Alpha: .5, Premultiplied: maths.Grey(math.Inf(1))}} {
		if _, err := NewCanvas(t.Context(), ref, func(image.Point, trace.ReferenceSample) trace.Ink { return ink }); err == nil {
			t.Fatal(ink)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := NewCanvas(ctx, ref, func(image.Point, trace.ReferenceSample) trace.Ink {
		t.Fatal("called painter after cancellation")
		return trace.Ink{}
	}); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestCanvasTracksDepthAlongSlopingSurface(t *testing.T) {
	ref := referenceGrid{image.Pt(6, 3), func(x, y int) trace.ReferenceSample { p := surfaceTexel(x, y); p.Hit.Depth = 5 + float64(x); return p }}
	c, err := NewCanvas(t.Context(), ref, func(p image.Point, _ trace.ReferenceSample) trace.Ink {
		return trace.Ink{Alpha: 1, Premultiplied: maths.Grey(float64(p.X + 1))}
	})
	if err != nil {
		t.Fatal(err)
	}
	hit, _ := ref.At(2, 1)
	hit.Hit.Depth = 7.5
	ink, ok := c.Sample(trace.UV{U: .5, V: .5}, hit.Hit)
	if !ok || ink.Premultiplied != maths.Grey(3.5) {
		t.Fatalf("slope lost its local depth: %v %v", ink, ok)
	}
}

func TestOneTexelOwnerMarginDoesNotFillDistantHoles(t *testing.T) {
	ref := referenceGrid{image.Pt(6, 2), func(x, y int) trace.ReferenceSample {
		p := surfaceTexel(x, y)
		if x != 2 {
			p.Hit = trace.SurfaceSample{Kind: trace.HitSky, Region: 1, Depth: math.Inf(1)}
			p.Radiance = maths.Grey(20)
		}
		return p
	}}
	c, err := NewCanvas(t.Context(), ref, func(_ image.Point, p trace.ReferenceSample) trace.Ink {
		return trace.Ink{Alpha: 1, Premultiplied: p.Radiance}
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := ref.At(2, 0)
	for _, x := range []int{1, 3} {
		ink, ok := c.Sample(trace.UV{U: (float64(x) + .5) / 6, V: .25}, p.Hit)
		if !ok || ink.Premultiplied != p.Radiance {
			t.Fatalf("lost jittered silhouette %d: %v %v", x, ink, ok)
		}
	}
	if c.Fallbacks() != 0 {
		t.Fatal(c.Fallbacks())
	}
	if _, ok := c.Sample(trace.UV{U: 5.5 / 6, V: .25}, p.Hit); ok {
		t.Fatal("overdraw escaped the one-texel margin")
	}
}

// missingGrid is a reference whose every texel has no data.
func missingGrid() referenceGrid {
	return referenceGrid{image.Pt(4, 4), func(int, int) trace.ReferenceSample {
		return trace.ReferenceSample{Hit: trace.SurfaceSample{Kind: trace.HitMissing}}
	}}
}

// A missing texel is given no pigment and no outline: the canvas that
// the Nocturne sampler reads paints nothing and answers with the zero
// ink, and the features that the outline reads hold no line.
func TestMissingTexelGivesNoPigmentAndNoOutline(t *testing.T) {
	painted := 0
	canvas, err := NewCanvas(t.Context(), missingGrid(), func(image.Point, trace.ReferenceSample) trace.Ink {
		painted++
		return trace.Ink{Alpha: 1}
	})
	if err != nil {
		t.Fatal(err)
	}
	if ink, ok := canvas.Sample(trace.UV{U: .5, V: .5}, trace.SurfaceSample{Kind: trace.HitSky, Region: 1, Depth: math.Inf(1)}); ok || ink != (trace.Ink{}) {
		t.Fatalf("canvas gave %v, %v over missing texels", ink, ok)
	}
	if painted != 0 {
		t.Fatalf("painted %d missing texels", painted)
	}
	features, err := Analyze(t.Context(), missingGrid(), maths.Vec{})
	if err != nil {
		t.Fatal(err)
	}
	if feature, _ := features.At(1, 1); feature.Lines != 0 {
		t.Fatalf("missing texel drew lines %v", feature.Lines)
	}
	if compatible(missingGrid().texel(0, 0).Hit, missingGrid().texel(0, 0).Hit) {
		t.Fatal("two missing texels are compatible")
	}
}
