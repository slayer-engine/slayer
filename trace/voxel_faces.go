package trace

import (
	"context"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// castFaces fills a voxel grid with the triangles that corners gives, one
// call for each of faces. A cell is set where the triangle crosses it,
// found by testing the cell's centre against the triangle's slab on ten
// axes. Corners are taken from the origin corner, in units of the voxel
// size. It refuses a triangle that is not finite, more work than the
// budget allows, and a context that has ended.
func castFaces(ctx context.Context, g *voxel.Grid, corner maths.Vec, faces int, corners func(int) (maths.Vec, maths.Vec, maths.Vec)) error {
	size := g.Size()
	dims := g.Dims()
	tests := 0
	for i := range faces {
		if err := ctx.Err(); err != nil {
			return err
		}
		a, b, c := corners(i)
		a = a.Sub(corner).Scale(1 / size)
		b = b.Sub(corner).Scale(1 / size)
		c = c.Sub(corner).Scale(1 / size)
		if !a.Finite() || !b.Finite() || !c.Finite() {
			return fmt.Errorf("trace: nonfinite voxel triangle")
		}
		span := func(u, v, w, n float64) (int, int) {
			return max(0, int(math.Ceil(min(u, v, w)))-1), min(int(n)-1, int(math.Floor(max(u, v, w))))
		}
		x0, x1 := span(a.X, b.X, c.X, dims.X)
		y0, y1 := span(a.Y, b.Y, c.Y, dims.Y)
		z0, z1 := span(a.Z, b.Z, c.Z, dims.Z)
		tests += (x1 - x0 + 1) * (y1 - y0 + 1) * (z1 - z0 + 1)
		if tests > 8*maxCastCells {
			return fmt.Errorf("trace: voxel triangle coverage exceeds work budget")
		}
		ab, bc, ca := b.Sub(a), c.Sub(b), a.Sub(c)
		axes := [10]maths.Vec{ab.Cross(bc), ab.Cross(maths.XAxis), ab.Cross(maths.YAxis), ab.Cross(maths.ZAxis), bc.Cross(maths.XAxis), bc.Cross(maths.YAxis), bc.Cross(maths.ZAxis), ca.Cross(maths.XAxis), ca.Cross(maths.YAxis), ca.Cross(maths.ZAxis)}
		var lo, hi [10]float64
		for j, v := range axes {
			r := (math.Abs(v.X) + math.Abs(v.Y) + math.Abs(v.Z)) * .5
			u1, u2, u3 := v.Dot(a), v.Dot(b), v.Dot(c)
			lo[j], hi[j] = min(u1, u2, u3)-r, max(u1, u2, u3)+r
		}
		for z := z0; z <= z1; z++ {
			for y := y0; y <= y1; y++ {
				if err := ctx.Err(); err != nil {
					return err
				}
				for x := x0; x <= x1; x++ {
					centre := maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5)
					inside := true
					for j, v := range axes {
						d := centre.Dot(v)
						if d < lo[j] || d > hi[j] {
							inside = false
							break
						}
					}
					if inside {
						g.Set(x, y, z, 1)
					}
				}
			}
		}
	}
	return nil
}
