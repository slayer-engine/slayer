package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// The density grid follows the reef's moving wave surface. Its spacing
// regularizes narrow geometric-optics peaks before the camera samples them.
const (
	waveFocusStep      = .25
	waveFocusWidth     = 193
	waveFocusDepths    = 13
	waveFocusDepthStep = 1.
)

// oceanWaveFocus is relative direct-sun density on horizontal receiver planes.
// It is rebuilt from the staged wave geometry at each scene time.
type oceanWaveFocus struct {
	mean          maths.Vec
	metresPerUnit float64
	density       []float32
}

// buildOceanWaveFocus traces incident sun samples through the staged wave boundary into receiver layers.
func buildOceanWaveFocus(sun *oceanDirectSun, mean maths.Vec) *oceanWaveFocus {
	if sun.placedBoundary == nil || sun.sunToward.Y <= 0 {
		return nil
	}
	made := &oceanWaveFocus{
		mean: mean, metresPerUnit: sun.metresPerUnit,
		density: make([]float32, waveFocusDepths*waveFocusWidth*waveFocusWidth),
	}
	half := float64(waveFocusWidth-1) / 2
	originY := sun.placedBoundary.thing.Shape.Bounds().Max.Y*sun.placedBoundary.at.Scale + mean.Y + 1/sun.metresPerUnit
	air := sun.sunToward.Unit().Neg()
	index := sun.material.Dense()
	for row := range waveFocusWidth {
		for col := range waveFocusWidth {
			origin := maths.V(mean.X+(float64(col)-half)*waveFocusStep/sun.metresPerUnit,
				originY, mean.Z+(float64(row)-half)*waveFocusStep/sun.metresPerUnit)
			waterward := maths.Ray{At: origin, Dir: maths.Up.Neg()}
			distance, ok := sun.placedBoundary.meet(waterward, 0, math.Inf(1))
			if !ok {
				continue
			}
			crossing := waterward.Point(distance)
			local := sun.placedBoundary.at.In(crossing)
			normal := shape.Normal(sun.placedBoundary.thing.Shape, local)
			normal = sun.placedBoundary.at.Orientation.Out(normal).Unit()
			if air.Dot(normal) >= 0 {
				continue
			}
			bent, tir := refracted(air, normal, index)
			if tir || bent.Y >= -.05 {
				continue
			}
			for layer := range waveFocusDepths {
				planeY := mean.Y - float64(layer)*waveFocusDepthStep/sun.metresPerUnit
				path := (planeY - crossing.Y) / bent.Y
				if path >= 0 {
					made.splat(layer, float64(col)+bent.X*path*sun.metresPerUnit/waveFocusStep,
						float64(row)+bent.Z*path*sun.metresPerUnit/waveFocusStep)
				}
			}
		}
	}
	return made
}

// splat deposits one equally weighted source patch on its refracted
// receiver position. The four weights preserve its total away from edges.
func (focus *oceanWaveFocus) splat(layer int, x, z float64) {
	if x < 0 || z < 0 || x >= waveFocusWidth-1 || z >= waveFocusWidth-1 {
		return
	}
	col, row := int(x), int(z)
	u, v := float32(x-float64(col)), float32(z-float64(row))
	base := (layer*waveFocusWidth+row)*waveFocusWidth + col
	focus.density[base] += (1 - u) * (1 - v)
	focus.density[base+1] += u * (1 - v)
	focus.density[base+waveFocusWidth] += (1 - u) * v
	focus.density[base+waveFocusWidth+1] += u * v
}

// gain trilinearly interpolates the relative caustic density at point and tapers it near bounds.
func (focus *oceanWaveFocus) gain(point maths.Vec) float64 {
	if focus == nil {
		return 1
	}
	offset := point.Sub(focus.mean).Scale(focus.metresPerUnit)
	depth := -offset.Y / waveFocusDepthStep
	reach := max(math.Abs(offset.X), math.Abs(offset.Z))
	if depth <= 1 || depth >= waveFocusDepths-1 || reach >= 20 {
		return 1
	}
	half := float64(waveFocusWidth-1) / 2
	x, z := half+offset.X/waveFocusStep, half+offset.Z/waveFocusStep
	col, row, layer := int(x), int(z), int(depth)
	u, v, w := x-float64(col), z-float64(row), depth-float64(layer)
	level := func(index int) float64 {
		base := (index*waveFocusWidth+row)*waveFocusWidth + col
		top := float64(focus.density[base])*(1-u) + float64(focus.density[base+1])*u
		bottom := float64(focus.density[base+waveFocusWidth])*(1-u) + float64(focus.density[base+waveFocusWidth+1])*u
		return top*(1-v) + bottom*v
	}
	gain := level(layer)*(1-w) + level(layer+1)*w
	weight := (1 - maths.Smooth(13, 20, reach)) * maths.Smooth(1, 2, depth) *
		(1 - maths.Smooth(9, 12, depth))
	return 1 + weight*(min(6, max(.08, gain))-1)
}
