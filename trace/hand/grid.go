package hand

import (
	"context"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

const (
	// gridPalette is the chart the grid uses when none is named. The grid
	// is no paint medium, so it takes the flat, opaque colours of a
	// professional acrylic chart, the nearest thing to tiles.
	gridPalette = "wn-professional-acrylic"
	// defaultCell is the width of a cell in metres.
	defaultCell = 0.3
	// defaultBevel is the share of a cell, at each edge, that is bevelled.
	defaultBevel = 0.08
	// defaultCover is how much of the surface the grid paints over.
	defaultCover = 1.0
	// highestBevel is the share the bevel must stay under, so two
	// bevels never meet in the middle of a cell.
	highestBevel = 0.5
	// halfCell is half a cell, as a share of a cell.
	halfCell = 0.5
)

// gridDefaults are the profile keys of the grid and their defaults.
var gridDefaults = map[string]float64{
	"cell":  defaultCell,
	"bevel": defaultBevel,
	"cover": defaultCover,
}

// grid is the hand that paints a world grid of flat, bevelled cells.
type grid struct {
	palette            *pigment.Palette
	cell, bevel, cover float64
}

// newGrid makes the grid hand from a palette name, empty for the grid's
// own chart, and a profile of cell, bevel and cover. It refuses an
// unknown palette, a bad key, and a value outside its range.
func newGrid(name string, profile map[string]float64) (*grid, error) {
	if name == "" {
		name = gridPalette
	}
	palette, err := pigment.Lookup(name)
	if err != nil {
		return nil, fmt.Errorf("hand: unknown palette %q", name)
	}
	values, err := readProfile(profile, gridDefaults)
	if err != nil {
		return nil, err
	}
	made := &grid{palette, values["cell"], values["bevel"], values["cover"]}
	switch {
	case made.cell <= 0:
		return nil, fmt.Errorf("hand: cell %v must be above zero", made.cell)
	case made.bevel < 0 || made.bevel >= highestBevel:
		return nil, fmt.Errorf("hand: bevel %v must be from 0 to under %v",
			made.bevel, highestBevel)
	case made.cover < 0 || made.cover > 1:
		return nil, fmt.Errorf("hand: cover %v must be from 0 to 1", made.cover)
	}
	return made, nil
}

// Capture asks for nothing. The grid reads each surface's own
// reflectance from the query, so it needs no reference picture, and a
// capture it did not need would cost a whole pass.
func (g *grid) Capture(trace.PaintView) (trace.CaptureSpec, error) {
	return trace.CaptureSpec{}, nil
}

// PrepareHand returns the grid's sampler. It stops when the context
// ends. The sampler holds only what the grid was made with and never
// writes it, so workers may share it.
func (g *grid) PrepareHand(
	ctx context.Context, _ trace.PaintInput,
) (trace.HandSampler, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return g.deposit, nil
}

// deposit is the grid's sampler. A hit on a surface gets the colour of
// the palette's pigment nearest the surface's own reflectance there,
// the grid's cover, and a normal bent near the cell's edges. The
// reflectance is what the surface is, so the light that shades the
// pigment afterwards counts once. Sky and a missing hit get the zero
// deposit.
//
// Every hit in a cell gets one pigment when the surface has one
// reflectance across the cell, as a flat material does. A textured
// surface can vary within a cell, and then the pigment follows it: no
// other point of the material is reachable from a hit, and a cache the
// workers wrote would make a render depend on their order.
func (g *grid) deposit(query trace.HandQuery) trace.Deposit {
	if query.Hit.Kind != trace.HitSurface {
		return trace.Deposit{}
	}
	return trace.Deposit{
		Reflectance: g.palette.NearestLight(query.Reflectance),
		Cover:       g.cover,
		Normal: g.bent(query.Hit.OutwardNormal,
			g.offsetIn(query.Hit.Point)),
	}
}

// offsetIn is where a point lies from the centre of the world cell that
// holds it, in cells, along each axis.
func (g *grid) offsetIn(point maths.Vec) maths.Vec {
	return maths.V(offsetAxis(point.X, g.cell), offsetAxis(point.Y, g.cell),
		offsetAxis(point.Z, g.cell))
}

// offsetAxis is a value's distance, in cells, from the centre of the
// cell along one axis that holds it.
func offsetAxis(value, cell float64) float64 {
	return value/cell - math.Floor(value/cell) - halfCell
}

// bent tilts a surface normal toward the cell edge a point is near. The
// tilt lies in the plane of the surface, so the normal stays a normal of
// the same face. It gives the zero vector, meaning no change, when there
// is no bevel or no normal.
func (g *grid) bent(normal, offset maths.Vec) maths.Vec {
	if g.bevel == 0 || normal == (maths.Vec{}) {
		return maths.Vec{}
	}
	push := maths.V(g.edge(offset.X), g.edge(offset.Y), g.edge(offset.Z))
	push = push.Sub(normal.Scale(push.Dot(normal)))
	return normal.Add(push).Unit()
}

// edge is how far into the bevel a distance from the cell's centre lies,
// from zero at the bevel's inner line to one at the cell's edge, signed
// like the distance. It is zero in the flat middle of a face.
func (g *grid) edge(offset float64) float64 {
	depth := (math.Abs(offset) - (halfCell - g.bevel)) / g.bevel
	if depth <= 0 {
		return 0
	}
	return math.Copysign(depth, offset)
}
