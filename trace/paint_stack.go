package trace

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// preparedHand is a hand ready to paint: its sampler, its post-light
// pass if it has one, whether it paints every ray, and its name in the
// job, which a refusal of its paint names.
type preparedHand struct {
	sample HandSampler
	post   PaintSampler
	all    bool
	name   string
}
type hitPaint struct {
	colour        maths.Light
	normal        maths.Vec
	height, cover float64
	glow          Ink
}

// nonnegativeLight reports whether every channel of a light is finite and
// at least zero.
func nonnegativeLight(l maths.Light) bool { return finite(l.R, l.G, l.B) && min(l.R, l.G, l.B) >= 0 }

// fault says what is wrong with a deposit, the first thing checked that
// is, with its value, or nothing when it is valid. A valid deposit has
// cover from zero to one and a reflectance that is finite, not negative
// and no more than one.
func (d Deposit) fault() string {
	r := d.Reflectance
	switch {
	case !validUnit(d.Cover):
		return fmt.Sprintf("a cover of %v", d.Cover)
	case !nonnegativeLight(r) || max(r.R, r.G, r.B) > 1:
		return fmt.Sprintf("a reflectance of %v, outside nought to one", r)
	case !nonnegativeLight(d.Absorption):
		return fmt.Sprintf("an absorption of %v", d.Absorption)
	case !nonnegativeLight(d.Scatter):
		return fmt.Sprintf("a scatter of %v", d.Scatter)
	case !finite(d.Thickness) || d.Thickness < 0:
		return fmt.Sprintf("a thickness of %v", d.Thickness)
	case !finite(d.Height) || d.Height < 0:
		return fmt.Sprintf("a height of %v", d.Height)
	case !finite(d.Normal.X, d.Normal.Y, d.Normal.Z, d.Normal.Len()):
		return fmt.Sprintf("a normal of %v", d.Normal)
	}
	if why := d.Glow.fault(); why != "" {
		return "a glow with " + why
	}
	return ""
}

// deposit lays down the hands on the look's stack, in order, over a
// background. Each hand's deposit covers by its share, as a layer when it
// has thickness, and adds height, glow and a new normal when it gives
// them. It returns the colour, normal, height, cover and glow. A bad
// hand or bad result marks the render invalid, and the background is
// returned as it was.
//
// The reflectance is what the surface is at the hit, handed to each hand
// as it is; it is the background for a surface shaded by its colour, and
// the material's colour for fibre, which has none.
func (p *preparedPaint) deposit(seen look, met hit, background, reflectance maths.Light, normal maths.Vec) hitPaint {
	q := HandQuery{Ray: seen.ray, Reflectance: reflectance, Hit: paintSurface(seen.ray, met, true, p.ids, p.channels|PaintAnchor|PaintOutwardNormal)}
	if seen.paint.made {
		q.UV = seen.paint.uv
	}
	return p.mixSurface(seen, q, background, normal)
}

// atMostOne is a colour with each channel held to one.
func atMostOne(c maths.Light) maths.Light {
	return maths.Light{R: min(c.R, 1), G: min(c.G, 1), B: min(c.B, 1)}
}

// mixSurface mixes the hands on a ray's stack over a background at one
// query, as deposit does, for a query made by the CPU or by a device.
func (p *preparedPaint) mixSurface(seen look, q HandQuery, background maths.Light, normal maths.Vec) hitPaint {
	// A reflectance is at most one: no surface sends back more light
	// than reaches it. A texture that says more (Caprica's planet, at
	// 1.26 to 1.43, 2026-12-07) is wrong in its data, and a film laid over
	// it comes out negative; the hands mix over it held to one, white.
	background, q.Reflectance = atMostOne(background), atMostOne(q.Reflectance)
	out := hitPaint{colour: background, normal: normal}
	for _, id := range seen.state.hands[:seen.state.stacked] {
		if id == 0 || int(id) > len(p.hands) {
			p.refuse(fmt.Sprintf("hand %d is on a ray's stack, of %d hands",
				id, len(p.hands)))
			continue
		}
		h := p.hands[id-1]
		if seen.onward && !h.all {
			continue
		}
		d := h.sample(q)
		if why := d.fault(); why != "" {
			p.refuse(fmt.Sprintf("hand %q gave %s on surface %d at %v",
				h.name, why, q.Hit.Surface, q.Hit.Point))
			continue
		}
		if d.Cover > 0 {
			film := d.Reflectance
			if d.Thickness > 0 {
				film = pigment.Layer(d.Absorption, d.Scatter, d.Thickness, out.colour)
			}
			out.colour = out.colour.Scale(1 - d.Cover).Add(film.Scale(d.Cover))
			out.height += d.Height * d.Cover
			out.cover += d.Cover * (1 - out.cover)
			if d.Normal != (maths.Vec{}) {
				out.normal = d.Normal.Unit()
				if out.normal.Dot(seen.ray.Dir) > 0 {
					out.normal = out.normal.Neg()
				}
			}
		}
		if d.Glow.Alpha > 0 {
			out.glow = Ink{Premultiplied: out.glow.Premultiplied.Scale(1 - d.Glow.Alpha).Add(d.Glow.Premultiplied), Alpha: d.Glow.Alpha + out.glow.Alpha*(1-d.Glow.Alpha)}
		}
	}
	if !nonnegativeLight(out.colour) || !finite(out.height) || !out.glow.valid() {
		p.refuse(fmt.Sprintf("the hands mixed to colour %v, height %v and "+
			"glow %+v on surface %d at %v, over a background of %v, the "+
			"surface's reflectance %v", out.colour, out.height, out.glow,
			q.Hit.Surface, q.Hit.Point, background, q.Reflectance))
		return hitPaint{colour: background, normal: normal}
	}
	return out
}

// needsPost reports whether a pixel needs the post pass: it has a glow, a
// picture-wide sampler applies to a ray that is not onward, or a hand on
// the stack has a post step that applies to the ray.
func (p *preparedPaint) needsPost(seen look, glow Ink) bool {
	if glow.Alpha > 0 || p.sample != nil && !seen.onward {
		return true
	}
	if seen.state != nil {
		for _, id := range seen.state.hands[:seen.state.stacked] {
			if id > 0 && int(id) <= len(p.hands) {
				h := p.hands[id-1]
				if h.post != nil && (!seen.onward || h.all) {
					return true
				}
			}
		}
	}
	return false
}

// after runs the post pass on a traced pixel and returns it unchanged
// when no post step applies. Cover and depth are kept as they were.
func (p *preparedPaint) after(seen look, met hit, found bool, glow Ink, pixel frame.Pixel) frame.Pixel {
	if !p.needsPost(seen, glow) {
		return pixel
	}
	return pixelOf(p.afterLight(seen, met, found, glow, pixel.Light(), pixel.Cover, pixel.Depth), pixel.Cover, pixel.Depth)
}

// afterLight is the post pass on the light of one ray. It lays the glow
// over the light, then lets each stacked hand with a post step recolour
// it when the ray found a surface, then the picture-wide sampler. Hands
// are taken in stack order, each seeing the light so far as traced.
func (p *preparedPaint) afterLight(seen look, met hit, found bool, glow Ink, light maths.Light, cover, depth float32) maths.Light {
	if glow.Alpha != 0 {
		light = p.composite(PaintResult{Marks: glow}, light)
	}
	q := PaintQuery{Ray: seen.ray, Hit: paintSurface(seen.ray, met, found, p.ids, p.channels)}
	if seen.paint.made {
		q.UV = seen.paint.uv
	}
	if seen.state != nil && found {
		for _, id := range seen.state.hands[:seen.state.stacked] {
			if id == 0 || int(id) > len(p.hands) {
				continue
			}
			h := p.hands[id-1]
			if h.post != nil && (!seen.onward || h.all) {
				q.Traced = pixelOf(light, cover, depth)
				light = p.composite(h.post(q), light)
			}
		}
	}
	if p.sample != nil && !seen.onward {
		q.Traced = pixelOf(light, cover, depth)
		light = p.composite(p.sample(q), light)
	}
	return light
}

// fibre draws a fibre surface under paint. When the look has hands on its
// stack their deposit is lit by the lamps and sky and laid over the traced
// pixel by its cover, then the post pass runs. A look with no hands only
// has the post pass.
func (p *preparedPaint) fibre(scene *staged, seen look, met hit, pixel frame.Pixel) frame.Pixel {
	var glow Ink
	if seen.state != nil && seen.state.stacked > 0 {
		point := seen.ray.Point(met.dist)
		g := p.deposit(seen, met, maths.Light{}, met.thing.thing.Material.Colour, met.normal(point, seen.ray.Dir))
		glow = g.glow
		if g.cover > 0 {
			from := met.raised(point, seen.ray.Dir).Add(g.normal.Scale(g.height))
			lit := scene.oceanLamplight(from, g.normal, g.colour, seen, met.thing.thing).Add(scene.skylightBy(from, g.normal, g.colour, scene.gatheringOf(seen)))
			lit = scene.air(seen.ray.Dir, seen.come+met.dist, lit.Scale(1/g.cover))
			pixel = pixelOf(pixel.Light().Scale(1-g.cover).Add(lit.Scale(g.cover)), pixel.Cover, pixel.Depth)
		}
	}
	return p.after(seen, met, true, glow, pixel)
}
