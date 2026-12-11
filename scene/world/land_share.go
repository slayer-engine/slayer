package world

import "github.com/slayer-engine/scrith/maths"

// LandShare returns the fraction of land under a pixel. It samples the
// same world-tree height as the ground renderer. Angle is the pixel's
// angular width in radians at the world's centre. Zero samples a point.
//
// Mix selects the Scrooged blend. Zero reads the coarse tile's class as
// wholly land or wholly sea.
//
// It is what a camera is found from, so that a coast stays where the
// camera is whatever the terrain's numbers do.
func (w *World) LandShare(p maths.Vec, angle, mix float64) float64 {
	point := p.Unit()
	if mix <= 0 {
		if Land(w.Biome(w.Tiling.Nearest(point))) {
			return 1
		}
		return 0
	}
	ground := &scrooged{w: w, tree: w.tree(), mix: mix}
	return ground.landShare(point, angle)
}
