package painting

import (
	"context"
	"fmt"
	"image"
	"math"
	"sync/atomic"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

type Reference interface {
	Size() image.Point
	At(int, int) (trace.ReferenceSample, bool)
}

type TexelPainter func(image.Point, trace.ReferenceSample) trace.Ink

type canvasTap struct {
	region         trace.RegionID
	kind           trace.HitKind
	depth          float64
	slopeX, slopeY float64
	ink            trace.Ink
}
type Canvas struct {
	size   image.Point
	taps   []canvasTap
	misses atomic.Uint64
}

// checkSize refuses a reference size that is empty, negative or so large
// that its texel count, with margin, would pass about a million.
func checkSize(size image.Point) error {
	if size.X < 1 || size.Y < 1 || size.X > (1<<20)/size.Y {
		return fmt.Errorf("painting: invalid reference size %v", size)
	}
	return nil
}

// NewCanvas paints every texel of the reference once, plus a one texel
// margin that repeats the edge, and keeps each ink with the region, kind
// and depth of its hit and the depth slope across it. It refuses a nil
// reference or painter, a bad size or an invalid ink, and stops at once
// when the context ends.
func NewCanvas(ctx context.Context, ref Reference, paint TexelPainter) (*Canvas, error) {
	if ref == nil || paint == nil {
		return nil, fmt.Errorf("painting: canvas needs a reference and a texel painter")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	size := ref.Size()
	if err := checkSize(size); err != nil {
		return nil, err
	}
	canvas := &Canvas{size: size, taps: make([]canvasTap, (size.X+2)*(size.Y+2))}
	for y := -1; y <= size.Y; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := -1; x <= size.X; x++ {
			sx, sy := max(0, min(size.X-1, x)), max(0, min(size.Y-1, y))
			pixel, ok := ref.At(sx, sy)
			if !ok || pixel.Hit.Region == 0 {
				continue
			}
			ink := paint(image.Pt(x, y), pixel)
			if !validInk(ink) {
				return nil, fmt.Errorf("painting: invalid ink at texel (%d,%d)", x, y)
			}
			canvas.taps[(y+1)*(size.X+2)+x+1] = canvasTap{region: pixel.Hit.Region, kind: pixel.Hit.Kind, depth: pixel.Hit.Depth, ink: ink}
			if pixel.Hit.Kind == trace.HitSurface {
				tap := &canvas.taps[(y+1)*(size.X+2)+x+1]
				tap.slopeX = depthSlope(ref, sx, sy, 1, 0, pixel.Hit)
				tap.slopeY = depthSlope(ref, sx, sy, 0, 1, pixel.Hit)
			}
		}
	}
	return canvas, nil
}

// depthMatch reports whether two hits of one kind lie on the same thing.
// Sky matches sky, and surfaces match when their depths agree within three
// percent of the nearer. Any other kind never matches.
func depthMatch(kind trace.HitKind, a, b float64) bool {
	if kind == trace.HitSky {
		return math.IsInf(a, 1) && math.IsInf(b, 1)
	}
	return kind == trace.HitSurface && a > 0 && b > 0 && math.Abs(a-b) <= 0.03*min(a, b)
}

// Fallbacks is the number of samples so far that found no ink on the
// canvas, so the caller had to paint those points another way.
func (c *Canvas) Fallbacks() uint64 { return c.misses.Load() }

// Sample returns the ink at a point of the picture, blended from the four
// nearest texels that belong to the same region, kind and depth as the
// hit. If none do, a second pass also takes the nearest owner among the
// neighbours. It returns false, and counts a fallback, when there is no
// owner or the point is off the canvas.
func (c *Canvas) Sample(uv trace.UV, hit trace.SurfaceSample) (trace.Ink, bool) {
	x, y := uv.U*float64(c.size.X)-0.5, uv.V*float64(c.size.Y)-0.5
	if !(x >= -1 && x <= float64(c.size.X) && y >= -1 && y <= float64(c.size.Y)) {
		c.misses.Add(1)
		return trace.Ink{}, false
	}
	left, top := int(math.Floor(x)), int(math.Floor(y))
	dx, dy := x-float64(left), y-float64(top)

	for pass := range 2 {
		var light maths.Light
		var weight, alpha float64
		for j, h := range [2]float64{1 - dy, dy} {
			for i, w := range [2]float64{1 - dx, dx} {
				mass := h * w
				if mass == 0 {
					continue
				}
				tap, ok := c.owned(left+i, top+j, x, y, hit, pass == 1)
				if !ok {
					continue
				}
				weight += mass
				alpha += tap.ink.Alpha * mass
				light = light.Add(tap.ink.Premultiplied.Scale(mass))
			}
		}
		if weight > 0 {
			return trace.Ink{Alpha: min(1, alpha/weight), Premultiplied: light.Scale(1 / weight)}, true
		}
	}
	c.misses.Add(1)
	return trace.Ink{}, false
}

// owned finds the texel that owns a hit at (x, y). Without margin it is
// the texel at (tx, ty) if it matches. With margin it is the matching
// texel nearest the point among the nine around (tx, ty).
func (c *Canvas) owned(tx, ty int, x, y float64, hit trace.SurfaceSample, margin bool) (canvasTap, bool) {
	if !margin {
		return c.match(tx, ty, x, y, hit)
	}
	var best canvasTap
	nearest := math.Inf(1)
	for j := max(-1, ty-1); j <= min(c.size.Y, ty+1); j++ {
		for i := max(-1, tx-1); i <= min(c.size.X, tx+1); i++ {
			tap, ok := c.match(i, j, x, y, hit)
			if !ok {
				continue
			}
			d := (float64(i)-x)*(float64(i)-x) + (float64(j)-y)*(float64(j)-y)
			if d < nearest {
				best, nearest = tap, d
			}
		}
	}
	return best, !math.IsInf(nearest, 1)
}

// match returns the texel at (i, j) when it was painted from the same
// region and kind as the hit and its depth, carried to (x, y) along its
// slope, agrees with the hit's depth.
func (c *Canvas) match(i, j int, x, y float64, hit trace.SurfaceSample) (canvasTap, bool) {
	tap := c.taps[(j+1)*(c.size.X+2)+i+1]
	if tap.region != hit.Region || tap.kind != hit.Kind {
		return canvasTap{}, false
	}
	local := tap.depth
	if tap.slopeX != 0 || tap.slopeY != 0 {
		tx, ty := max(0, min(c.size.X-1, i)), max(0, min(c.size.Y-1, j))
		local += tap.slopeX*(x-float64(tx)) + tap.slopeY*(y-float64(ty))
	}
	return tap, depthMatch(hit.Kind, local, hit.Depth)
}

// validInk reports whether an ink has an alpha from zero to one and light
// that is finite and not negative, so it is safe to blend.
func validInk(ink trace.Ink) bool {
	l := ink.Premultiplied
	return ink.Alpha >= 0 && ink.Alpha <= 1 && l.R >= 0 && l.R <= math.MaxFloat64 && l.G >= 0 && l.G <= math.MaxFloat64 && l.B >= 0 && l.B <= math.MaxFloat64 && (ink.Alpha > 0 || l == (maths.Light{}))
}

// depthSlope is the change of depth per texel along one axis at a surface
// hit, from the two neighbours either side. It is zero when a neighbour is
// missing, belongs to another region or kind, or the depth does not change
// steadily, as at an edge.
func depthSlope(ref Reference, x, y, dx, dy int, h trace.SurfaceSample) float64 {
	a, ok := ref.At(x-dx, y-dy)
	b, yes := ref.At(x+dx, y+dy)
	if !ok || !yes || a.Hit.Region != h.Region || b.Hit.Region != h.Region || a.Hit.Kind != h.Kind || b.Hit.Kind != h.Kind {
		return 0
	}
	lo, hi := h.Depth-a.Hit.Depth, b.Hit.Depth-h.Depth
	if lo*hi <= 0 || math.Abs(lo-hi) > .25*max(math.Abs(lo), math.Abs(hi)) {
		return 0
	}
	return (lo + hi) / 2
}
