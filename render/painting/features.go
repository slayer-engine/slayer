package painting

import (
	"context"
	"errors"
	"image"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

type Line uint8

const (
	Silhouette Line = 1 << iota
	Crease
	Suggestive
	Ridge
	Valley
)

type Feature struct {
	Lines     Line
	Flow      trace.UV
	Coherence float64
}
type Features struct {
	size   image.Point
	pixels []Feature
}

// At returns the feature found at pixel (x, y), or false when the pixel
// lies outside the analysed picture.
func (f *Features) At(x, y int) (Feature, bool) {
	if !image.Pt(x, y).In(image.Rectangle{Max: f.size}) {
		return Feature{}, false
	}
	return f.pixels[y*f.size.X+x], true
}

type differential struct {
	radial, high, low          float64
	radialDir, highDir, lowDir trace.UV
	ok                         bool
}
type tensor struct{ xx, xy, yy float64 }

// compatible reports whether two hits are on one thing: both in the same
// real region, of the same kind and at depths that agree.
func compatible(a, b trace.SurfaceSample) bool { return Compatible(&a, &b) }

// Compatible is the rule for compatible, exported so a planner that works
// on the picture, as trace/hand's blur does, keeps to the same rule for
// what is one thing as the feature analysis does. It takes pointers
// because a surface sample is large and the blur asks it per tap.
func Compatible(a, b *trace.SurfaceSample) bool {
	return a.Region != 0 && a.Region == b.Region && a.Kind == b.Kind && depthMatch(a.Kind, a.Depth, b.Depth)
}

// derivative returns the samples either side of a centre sample along one
// step (dx, dy). A side that is missing or on another thing is replaced by
// the centre. The bool is false when both sides are the centre, so there
// is no difference to take.
func derivative(ref Reference, x, y, dx, dy int, center trace.ReferenceSample) (trace.ReferenceSample, trace.ReferenceSample, bool) {
	a, okA := ref.At(x-dx, y-dy)
	b, okB := ref.At(x+dx, y+dy)
	if !okA || !compatible(center.Hit, a.Hit) {
		a = center
	}
	if !okB || !compatible(center.Hit, b.Hit) {
		b = center
	}
	return a, b, a != b
}

// shapeAt reads the curvature of the surface at the centre hit c from its
// four neighbours a, b, d and e, seen from the eye. It gives the radial,
// highest and lowest curvature with their directions on the picture. It
// returns the zero value when a hit lacks a finite normal or faces away.
func shapeAt(eye maths.Vec, c, a, b, d, e trace.SurfaceSample) differential {
	for _, hit := range [...]trace.SurfaceSample{c, a, b, d, e} {
		if hit.Available&trace.PaintOutwardNormal == 0 || !hit.Point.Finite() || !hit.OutwardNormal.Finite() || math.Abs(hit.OutwardNormal.Dot(hit.OutwardNormal)-1) > 1e-5 || c.OutwardNormal.Dot(hit.OutwardNormal) < 0.85 {
			return differential{}
		}
	}
	n := c.OutwardNormal
	view := eye.Sub(c.Point).Unit()
	face := n.Dot(view)
	if face <= 0 {
		return differential{}
	}
	tangent := view.Sub(n.Scale(face))
	dx := b.Point.Sub(a.Point)
	dy := e.Point.Sub(d.Point)
	dx = dx.Sub(n.Scale(dx.Dot(n)))
	dy = dy.Sub(n.Scale(dy.Dot(n)))
	u := dx.Unit()
	v := n.Cross(u)
	xx, yx, yy := dx.Dot(u), dy.Dot(u), dy.Dot(v)
	if xx <= 0 || math.Abs(yy) < 1e-8*dy.Len() || yy == 0 {
		return differential{}
	}
	nu := b.OutwardNormal.Sub(a.OutwardNormal).Scale(1 / xx)
	nv := e.OutwardNormal.Sub(d.OutwardNormal).Sub(nu.Scale(yx)).Scale(1 / yy)
	aa, bb, cc := nu.Dot(u), 0.5*(nu.Dot(v)+nv.Dot(u)), nv.Dot(v)
	theta := 0.5 * math.Atan2(2*bb, aa-cc)
	sn, cs := math.Sincos(theta)
	rad := math.Hypot(0.5*(aa-cc), bb)
	mean := 0.5 * (aa + cc)
	planar := func(s, t float64) trace.UV {
		py := t / yy
		px := (s - py*yx) / xx
		den := math.Hypot(px, py)
		if den == 0 {
			return trace.UV{}
		}
		return trace.UV{U: px / den, V: py / den}
	}
	t := tangent.Unit()
	p, q := t.Dot(u), t.Dot(v)
	r := differential{ok: true, radial: aa*p*p + 2*bb*p*q + cc*q*q, high: mean + rad, low: mean - rad, highDir: planar(cs, sn), lowDir: planar(-sn, cs)}
	if tangent.Len() > 1e-5 {
		r.radialDir = planar(p, q)
	}
	return r
}

// Analyze reads a reference picture and finds, for each pixel, the line
// kinds that pass through it (silhouette, crease, suggestive contour,
// ridge, valley) and the direction and coherence of the radiance flow. It
// refuses a nil reference or an unusable eye or size, and stops at once
// when the context ends.
func Analyze(ctx context.Context, ref Reference, eye maths.Vec) (*Features, error) {
	if ref == nil || !eye.Finite() {
		return nil, errors.New("painting: feature analysis needs a reference and a finite eye")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	size := ref.Size()
	if err := checkSize(size); err != nil {
		return nil, err
	}
	out := &Features{size: size, pixels: make([]Feature, size.X*size.Y)}
	geo := make([]differential, len(out.pixels))
	field := make([]tensor, len(out.pixels))
	for y := range size.Y {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := range size.X {
			i := y*size.X + x
			center, found := ref.At(x, y)
			if !found {
				continue
			}
			a, b, okX := derivative(ref, x, y, 1, 0, center)
			d, e, okY := derivative(ref, x, y, 0, 1, center)
			if center.Hit.Available&trace.PaintRadiance != 0 {
				gx, gy := (b.Radiance.Luminance()-a.Radiance.Luminance())/2, (e.Radiance.Luminance()-d.Radiance.Luminance())/2
				field[i] = tensor{gx * gx, gx * gy, gy * gy}
			}
			if center.Hit.Kind != trace.HitSurface {
				continue
			}
			out.pixels[i].Lines = boundaryLines(ref, x, y, center.Hit, eye)
			if okX && okY {
				geo[i] = shapeAt(eye, center.Hit, a.Hit, b.Hit, d.Hit, e.Hit)
			}
		}
	}
	for y := range size.Y {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := range size.X {
			center, found := ref.At(x, y)
			if !found {
				continue
			}
			i := y*size.X + x
			f := &out.pixels[i]
			f.Flow, f.Coherence = flowAt(ref, x, y, center.Hit, field)
			if !geo[i].ok {
				continue
			}
			g := geo[i]
			adjacent := func(dir trace.UV) (differential, differential, bool) {
				if dir == (trace.UV{}) {
					return differential{}, differential{}, false
				}
				dx, dy := int(math.Round(dir.U)), int(math.Round(dir.V))
				a, ok := ref.At(x-dx, y-dy)
				b, yes := ref.At(x+dx, y+dy)
				if !ok || !yes || !compatible(a.Hit, center.Hit) || !compatible(b.Hit, center.Hit) {
					return differential{}, differential{}, false
				}
				left, right := geo[(y-dy)*size.X+x-dx], geo[(y+dy)*size.X+x+dx]
				return left, right, left.ok && right.ok
			}
			if a, b, ok := adjacent(g.radialDir); ok && center.Hit.Available&trace.PaintRadialCurvature == 0 && a.radial <= 0 && g.radial >= 0 && b.radial > a.radial && g.radial < b.radial {
				f.Lines |= Suggestive
			}
			if a, b, ok := adjacent(g.highDir); ok && g.high > 0 && g.high > a.high+1e-5*math.Abs(g.high) && g.high > b.high+1e-5*math.Abs(g.high) {
				f.Lines |= Ridge
			}
			if a, b, ok := adjacent(g.lowDir); ok && g.low < 0 && g.low < a.low-1e-5*math.Abs(g.low) && g.low < b.low-1e-5*math.Abs(g.low) {
				f.Lines |= Valley
			}
		}
	}
	return out, nil
}

// absInt is the absolute value of an int.
func absInt(v int) int { return max(v, -v) }

// flowAt smooths the radiance gradient tensors of the nine pixels around
// (x, y) that are on the same thing as the centre, with weights that fall
// off from the middle. It returns the flow direction, along the strokes of
// brightness, and its coherence from zero to one.
func flowAt(ref Reference, x, y int, center trace.SurfaceSample, field []tensor) (trace.UV, float64) {
	var smooth tensor
	for j := -1; j <= 1; j++ {
		for k := -1; k <= 1; k++ {
			p, ok := ref.At(x+k, y+j)
			if !ok || !compatible(center, p.Hit) {
				continue
			}
			m := field[(y+j)*ref.Size().X+x+k]
			w := float64((2 - absInt(k)) * (2 - absInt(j)))
			smooth.xx += w * m.xx
			smooth.xy += w * m.xy
			smooth.yy += w * m.yy
		}
	}
	var f Feature
	if energy := smooth.xx + smooth.yy; energy > 0 {
		f.Coherence = math.Hypot(smooth.xx-smooth.yy, 2*smooth.xy) / energy
		angle := 0.5 * math.Atan2(2*smooth.xy, smooth.xx-smooth.yy)
		sn, cs := math.Sincos(angle)
		f.Flow = trace.UV{U: -sn, V: cs}
	}

	return f.Flow, min(1, f.Coherence)
}

// boundaryLines marks the lines that a surface hit makes against its four
// neighbours: a silhouette where it is the nearer side of a break in
// depth, a crease where the normals differ sharply, and a suggestive
// contour where radial curvature turns negative next to it. Neighbours
// off the picture are skipped.
func boundaryLines(ref Reference, x, y int, hit trace.SurfaceSample, eye maths.Vec) Line {
	const shapes = trace.PaintRadialCurvature | trace.PaintOutwardNormal
	radial := hit.Available&shapes == shapes && hit.Radial.Derivative > 0 && hit.Radial.Value >= 0 && hit.OutwardNormal.Dot(eye.Sub(hit.Point)) > 0
	var lines Line
	for _, d := range [...]image.Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}} {
		p, ok := ref.At(x+d.X, y+d.Y)
		if !ok {
			continue
		}
		near := p.Hit
		if !compatible(hit, near) {
			if hit.Depth < near.Depth || hit.Depth == near.Depth && hit.Region < near.Region {
				lines |= Silhouette
			}
			continue
		}
		if hit.Available&near.Available&trace.PaintOutwardNormal != 0 && hit.OutwardNormal.Dot(near.OutwardNormal) < 0.85 {
			lines |= Crease
		}
		if radial && near.Available&shapes == shapes && near.OutwardNormal.Dot(eye.Sub(near.Point)) > 0 && near.Radial.Value < 0 {
			lines |= Suggestive
		}
	}
	return lines
}
