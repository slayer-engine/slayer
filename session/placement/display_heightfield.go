package placement

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// maxDisplayHeightCells bounds one field before allocating its display mesh.
const maxDisplayHeightCells = 262144

// heightField connects the original grid samples as a labeled approximation.
func (builder *displayBuilder) heightField(field *shape.HeightField, at maths.Subspace, colour maths.Light) error {
	if field == nil {
		return fmt.Errorf("working height field is unavailable")
	}
	heights, samples, extent, _, _, _ := field.Pack()
	cells := samples - 1
	if cells < 1 || len(heights) != samples*samples {
		return fmt.Errorf("working height field exceeds the %d-cell limit or is invalid", maxDisplayHeightCells)
	}
	stride := 1
	if cells > maxDisplayHeightCells/cells {
		if !builder.coarseHeightFields {
			return fmt.Errorf("working height field exceeds the %d-cell limit", maxDisplayHeightCells)
		}
		stride = (cells + 511) / 512
	}
	step := extent / float64(cells)
	point := func(x, z int) maths.Vec {
		return maths.V(-extent/2+float64(x)*step, heights[z*samples+x], -extent/2+float64(z)*step)
	}
	for z := 0; z < cells; z += stride {
		for x := 0; x < cells; x += stride {
			nextX, nextZ := min(x+stride, cells), min(z+stride, cells)
			a, b, c, d := point(x, z), point(nextX, z), point(x, nextZ), point(nextX, nextZ)
			builder.triangle([3]maths.Vec{a, c, b}, [3]maths.Vec{}, false, at, colour)
			builder.triangle([3]maths.Vec{b, c, d}, [3]maths.Vec{}, false, at, colour)
		}
	}
	builder.skin.Notice = "Height field shown as a triangulated approximation between samples"
	return nil
}
