package trace

import (
	"context"
	"fmt"
	"math"
	"reflect"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

const maxCastCells = 1 << 24

// DefaultVoxelsAcross is how many voxels a thing is cast into across its
// largest side when no cell size is named: the cell is a share of the
// thing, not a length, so a thing casts to the same look at any size.
const DefaultVoxelsAcross = 24

// cellAcross is the local cell size that casts a shape into
// DefaultVoxelsAcross voxels across its largest side, or nought for a
// shape with no edge, which castSolid refuses.
func cellAcross(s shape.Shape) float64 {
	b := s.Bounds()
	if !edged(b) {
		return 0
	}
	span := b.Max.Sub(b.Min)
	return max(span.X, span.Y, span.Z) / DefaultVoxelsAcross
}

type voxelSolid struct {
	grid   *voxel.Grid
	centre maths.Vec
}

// Bounds is the grid's box moved to the solid's centre.
func (v voxelSolid) Bounds() maths.Box {
	b := v.grid.Bounds()
	return maths.Box{Min: b.Min.Add(v.centre), Max: b.Max.Add(v.centre)}
}

// Distance is the grid's distance from a point in the centred frame.
func (v voxelSolid) Distance(p maths.Vec) float64 { return v.grid.Distance(p.Sub(v.centre)) }

// Normal is the grid's normal at a point in the centred frame.
func (v voxelSolid) Normal(p maths.Vec) maths.Vec { return v.grid.Normal(p.Sub(v.centre)) }

// Hit is the grid's hit for a ray moved into the centred frame.
func (v voxelSolid) Hit(r maths.Ray, near, far float64) (float64, bool) {
	r.At = r.At.Sub(v.centre)
	return v.grid.Hit(r, near, far)
}

// nearSurface is how near the surface, in cells, a cell's middle must lie
// for the cast to choose its kind: half the cell's long diagonal, so every
// cell the surface passes through is asked.
const nearSurface = 0.8660254037844386

// chooseKind is the kind of the cell whose low corner is at origin, of the
// given size, that best matches the shape, and whether any is better than
// leaving the cell empty: voxel.ChooseKind by the shape's distance.
func chooseKind(s shape.Shape, origin maths.Vec, cell float64) (voxel.Kind, bool, error) {
	return voxel.ChooseKind(s.Distance, origin, cell)
}

// castSolid fills a voxel grid of cubes from a shape at a cell size,
// drawing the grid's cells from the budget. It never changes the shape.
func castSolid(ctx context.Context, s shape.Shape, cell float64, remaining *int) (shape.Shape, error) {
	return castCells(ctx, s, cell, false, remaining)
}

// castCells is castSolid, and when cut is asked, each cell the surface
// crosses becomes the cube or cut kind nearest the shape (chooseKind), or
// is left empty when that is nearer.
func castCells(ctx context.Context, s shape.Shape, cell float64, cut bool, remaining *int) (shape.Shape, error) {
	switch s.(type) {
	case *voxel.Grid, voxel.Set, *voxel.Set, *voxel.Apart:
		// already voxels: a voxset, or its grid or voxels apart at a
		// moment, is drawn as it is and never recast
		return s, nil
	}
	var faces int
	var corners func(int) (maths.Vec, maths.Vec, maths.Vec)
	switch v := s.(type) {
	case shape.Sphere, *shape.Sphere, shape.Tube, *shape.Tube:
	case *mesh.Mesh:
		if !v.Closed() {
			faces = v.FaceCount()
			corners = v.Corners
		}
	case *shape.Mesh:
		if !v.Closed() {
			faces = len(v.Faces)
			corners = func(i int) (maths.Vec, maths.Vec, maths.Vec) {
				f := v.Faces[i]
				return v.Vertices[f[0]], v.Vertices[f[1]], v.Vertices[f[2]]
			}
		}
	default:
		return nil, fmt.Errorf("no voxel cast for %T", s)
	}
	b := s.Bounds()
	span := b.Max.Sub(b.Min)
	if !edged(b) || (min(span.X, span.Y, span.Z) < 0 || min(span.X, span.Y, span.Z) == 0 && faces == 0) || !finite(cell) || cell <= 0 {
		return nil, fmt.Errorf("invalid voxel bounds or cell size")
	}
	dims := maths.V(max(1, math.Ceil(span.X/cell)), max(1, math.Ceil(span.Y/cell)), max(1, math.Ceil(span.Z/cell)))
	count := dims.X * dims.Y * dims.Z
	if !(count >= 1 && count <= float64(*remaining)) {
		return nil, fmt.Errorf("voxel cast exceeds cell budget")
	}
	*remaining -= int(count)
	g, err := voxel.New(dims, cell)
	if err != nil {
		return nil, err
	}
	centre := b.Min.Add(span.Scale(.5))
	corner := centre.Add(g.Bounds().Min)
	if corners != nil {
		if err := castFaces(ctx, g, corner, faces, corners); err != nil {
			return nil, err
		}
		return voxelSolid{g, centre}, nil
	}
	filled := false
	for z := 0; z < int(dims.Z); z++ {
		for y := 0; y < int(dims.Y); y++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for x := 0; x < int(dims.X); x++ {
				p := corner.Add(maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5).Scale(cell))
				d := s.Distance(p)
				if !finite(d) {
					return nil, fmt.Errorf("voxel cast encountered nonfinite distance")
				}
				if cut && math.Abs(d) <= cell*nearSurface {
					kind, keep, err := chooseKind(s, corner.Add(maths.V(float64(x), float64(y), float64(z)).Scale(cell)), cell)
					if err != nil {
						return nil, err
					}
					if keep {
						g.Set(x, y, z, 1)
						g.SetKind(x, y, z, kind)
						filled = true
					}
					continue
				}
				if d <= 0 {
					g.Set(x, y, z, 1)
					filled = true
				}
			}
		}
	}
	if !filled {
		return nil, fmt.Errorf("voxel pitch resolves no occupied cells")
	}
	return voxelSolid{g, centre}, nil
}

// castKey names one cast: the shape, the local cell size castCells was
// given, and whether its cells are cut. A cast depends on nothing else, so
// equal keys cast equal.
type castKey struct {
	shape shape.Shape
	cell  float64
	cut   bool
}

// castKeyOf makes the key for a shape and cell size. It reports false for
// a shape whose value cannot be compared, which is then cast uncached; the
// reflect check looks at the dynamic value, so a map lookup never panics.
func castKeyOf(s shape.Shape, cell float64) (castKey, bool) {
	if !reflect.ValueOf(s).Comparable() {
		return castKey{}, false
	}
	return castKey{shape: s, cell: cell}, true
}

// solid casts a shape, or returns the solid cast earlier for the same key.
// Only a fresh cast draws on the budget, since the budget stands for the
// memory a cast holds and a cached solid is shared, never copied. A cast
// solid is read-only once made, so sharing it between things is safe.
func (w *portalWorlds) solid(ctx context.Context, s shape.Shape, cell float64, remaining *int) (shape.Shape, error) {
	key, cacheable := castKeyOf(s, cell)
	key.cut = w.cut
	if cacheable {
		if cached, ok := w.solids[key]; ok {
			return cached, nil
		}
	}
	made, err := castCells(ctx, s, cell, w.cut, remaining)
	if err != nil || !cacheable {
		return made, err
	}
	if w.solids == nil {
		w.solids = map[castKey]shape.Shape{}
	}
	w.solids[key] = made
	return made, nil
}

// cast copies a staged world with every visible thing's shape swapped for
// its voxel cast, drawing fresh casts from the budget.
func (w *portalWorlds) cast(ctx context.Context, seen view, source *staged, cell float64, remaining *int) (*staged, error) {
	if len(source.fields) > 0 || len(source.volumes) > 0 || seen.world.OceanSurface != nil {
		return nil, fmt.Errorf("trace: voxel cast does not support fields, participating volumes or ocean interfaces")
	}
	world := *seen.world
	world.Things = append([]*thing.Thing(nil), world.Things...)
	placed := 0
	for i, t := range world.Things {
		if t.Hidden() || t.Shape == nil {
			continue
		}
		// the staged things are these same things in order, each with
		// its shape as it is at this moment
		moment := source.crowd.things[placed]
		placed++
		id := w.surfaces[t]
		if _, isPortal := w.portals[id]; isPortal {
			continue
		}
		m := t.Material
		if m != nil && (m.Through != 0 || m.Fibre != nil || m.Subsurface.Enabled() || m.ThinTissue.Enabled()) {
			return nil, fmt.Errorf("trace: surface %d has unsupported voxel transport", id)
		}
		at := t.At(seen.at)
		if !shape.ValidPlacement(at) {
			return nil, fmt.Errorf("trace: invalid voxel placement on surface %d", id)
		}
		local := cellAcross(t.Shape)
		if cell > 0 {
			local = cell / unitScale(at)
		}
		solid, err := w.solid(ctx, moment.solid(), local, remaining)
		if err != nil {
			return nil, fmt.Errorf("trace: voxel surface %d: %w", id, err)
		}
		copy := *t
		copy.Shape = solid
		world.Things[i] = &copy
		w.surfaces[&copy] = id
	}
	seen.world = &world
	return seen.staging()
}
