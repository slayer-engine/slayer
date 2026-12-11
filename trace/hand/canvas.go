package hand

import (
	"image"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
)

// paper is what an unpainted pixel of the canvas counts as: white, so the
// planner does not paint where the target is already paper-coloured and
// does where it is not.
var paper = ok.White

// canvas is the planner's picture of the paint laid so far, in reference
// pixels and OKLab reflectance. It is never shown. A pixel is set once a
// stamp has covered it; a later stamp replaces the colour, as opaque
// paint does.
type canvas struct {
	size image.Point
	lab  []ok.OKLab
	set  []bool
}

// newCanvas makes an unpainted canvas of a size.
func newCanvas(size image.Point) *canvas {
	count := max(0, size.X) * max(0, size.Y)
	return &canvas{size: size, lab: make([]ok.OKLab, count),
		set: make([]bool, count)}
}

// stamp lays a colour along a path of pixels: a disc of the radius, in
// pixels, at each point and at every pixel on the straight run between
// one point and the next. Parts off the canvas are dropped.
//
// Only pixels on the stroke's own thing are laid, the thing of the
// path's first point, by render/painting's rule, so paint never crosses
// a silhouette into the error of another thing. A path whose first
// point is on no sample of the reference lays nothing.
func (c *canvas) stamp(ref painting.Reference, path []image.Point,
	radius float64, colour ok.OKLab) {
	if len(path) == 0 {
		return
	}
	seed, found := ref.At(path[0].X, path[0].Y)
	if !found {
		return
	}
	own := func(at image.Point) bool {
		sample, there := ref.At(at.X, at.Y)
		return there && painting.Compatible(&seed.Hit, &sample.Hit)
	}
	for i, point := range path {
		if i > 0 {
			c.run(path[i-1], point, radius, colour, own)
		}
		c.disc(point, radius, colour, own)
	}
}

// run stamps the pixels strictly between two points, one disc for each
// pixel step along the longer axis.
func (c *canvas) run(from, to image.Point, radius float64, colour ok.OKLab,
	own func(image.Point) bool) {
	steps := max(absPixels(to.X-from.X), absPixels(to.Y-from.Y))
	for step := 1; step < steps; step++ {
		x := from.X + (to.X-from.X)*step/steps
		y := from.Y + (to.Y-from.Y)*step/steps
		c.disc(image.Pt(x, y), radius, colour, own)
	}
}

// disc sets every pixel within the radius of a centre that own accepts
// to a colour.
func (c *canvas) disc(centre image.Point, radius float64, colour ok.OKLab,
	own func(image.Point) bool) {
	reach := int(radius)
	for dy := -reach; dy <= reach; dy++ {
		for dx := -reach; dx <= reach; dx++ {
			at := image.Pt(centre.X+dx, centre.Y+dy)
			inside := float64(dx*dx+dy*dy) <= radius*radius
			if inside && at.In(image.Rectangle{Max: c.size}) && own(at) {
				c.lab[at.Y*c.size.X+at.X] = colour
				c.set[at.Y*c.size.X+at.X] = true
			}
		}
	}
}

// at is the colour of a pixel, paper where nothing is laid.
func (c *canvas) at(x, y int) ok.OKLab {
	if i := y*c.size.X + x; c.set[i] {
		return c.lab[i]
	}
	return paper
}

// error is how far the canvas is from the target around (x, y): the mean
// OKLab distance, over the disc of the radius in pixels, between the
// target's blurred reflectance and the canvas. Only pixels on the same
// thing as the centre count, by render/painting's rule, so a neighbour
// across a silhouette does not pull the error. It is zero when the target
// is not the canvas's size, or the centre has no reflectance.
func (c *canvas) error(target *blurred, x, y, radius int) float64 {
	if target.size != c.size {
		return 0
	}
	centre, _, found := target.colour(x, y)
	if !found {
		return 0
	}
	var total float64
	var count int
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			if distance, counted := c.distance(target, centre, x+dx, y+dy); counted {
				total, count = total+distance, count+1
			}
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}

// distance is the OKLab distance between the target and the canvas at a
// pixel. It is not counted when the pixel is off the picture, has no
// reflectance or is not on the same thing as the centre.
func (c *canvas) distance(target *blurred, centre trace.SurfaceSample,
	x, y int) (float64, bool) {
	hit, lab, found := target.colour(x, y)
	if !found || !painting.Compatible(&centre, &hit) {
		return 0, false
	}
	return ok.Distance(lab, c.at(x, y)), true
}

// absPixels is the absolute value of a distance in pixels.
func absPixels(v int) int { return max(v, -v) }
