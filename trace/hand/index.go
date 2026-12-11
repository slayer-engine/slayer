package hand

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// The stroke index answers, at every hit of a painted surface, which
// strokes cover the point, and lays them in draw order through the hand's
// composer. It is built once from the planned strokes and only read after,
// so every worker of a render shares one.
//
// Each surface has its own box tree, in the surface's own space, over the
// segments of every stroke on it. A hit walks its surface's tree to the
// segments whose capsule holds its point, keeps the latest maxOverlap
// strokes among them, and lays those oldest first. A stroke covers a point
// once, however its path bends: its nearest segment gives the footprint.
// A stroke paints only the faces that look the way its seed did.
//
// Strokes also raise the paint. Relief adds as paint does: each stroke's
// height and slope, weighted by its cover, are summed over the point and
// shared over the film's cover, so one stroke gives its own height and
// slope, and strokes that overlap pile up. The sum does not depend on the
// order the strokes are laid in.

const (
	// noDirection is the length below which an across direction is none.
	noDirection = 1e-12

	// maxOverlap is how many strokes one point is composed from. Beyond it,
	// the earliest strokes are left out and overflow counts the point.
	maxOverlap = 64

	// treeStack is the stack a box tree is built for and walked with. A
	// tree over a billion segments needs thirty-three of it.
	treeStack = 64

	// maxSegments is the most segments an index holds, so that a segment's
	// number and a stroke's both fit a thirty-two bit word with room for the
	// tree's own leaves.
	maxSegments = math.MaxInt32 / 2

	// unitTolerance is how far from one a facing's length may be.
	unitTolerance = 1e-6

	// stampAlong is where on its path a stroke of one place lies: its middle.
	stampAlong = 0.5

	// paintOverflowTotal is the metric of points where more than maxOverlap
	// strokes met.
	paintOverflowTotal = "slayer_paint_overflow_total"
)

// stroke is one brush path fixed to one surface. Every length is in the
// surface's own space, the space of Anchor.Local.
type stroke struct {
	seed    uint64 // noise.Mix of the plan's seed and the stroke's order
	surface trace.SurfaceID
	path    []maths.Vec // object-local; one point stamps
	// facing is the object-local outward normal at the seed, unit.
	facing  maths.Vec
	radius  float64     // object-local units
	scale   float64     // metres per local unit, from Space.Scale; zero means one
	mix     pigment.Mix // kept for the stroke list
	paint   layer
	opacity float64 // (0, 1]
	// relief is how much the stroke stands up, times its brush's height:
	// zero means one, as watercolor lays it; oil's impasto sets it by the
	// paint's lightness, thick lights and thin darks.
	relief float64
	// pixels and drawn are the path as the planner grew it, in reference
	// pixels, and its layer's radius in reference pixels, kept for the
	// plan list (planlist.go).
	pixels []image.Point
	drawn  float64
	// shape is how the brush moves along the path, for a medium that lays
	// splabs (thrust.go); nil for one that does not.
	shape *thrustShape
}

// segment is one piece of one stroke's path.
type segment struct {
	stroke int32
	a, b   maths.Vec
	// from and span are where on the path it starts and how much of it it
	// covers, in [0, 1].
	from, span float64
}

// surfaceTree is one surface's segments under a box tree, in the
// surface's own space. A leaf of the tree is a segment's place within the
// range, so the segment is segments[first+leaf].
type surfaceTree struct {
	tree       strategies.BoxTree
	first, end int32 // its range of segments
}

// strokeIndex answers which strokes cover a point, in draw order. It is
// built once, only read, and shared by every worker.
type strokeIndex struct {
	brush    brush
	compose  composer
	facing   float64 // cosine limit of the facing guard
	cover    float64 // the hand's cover
	surfaces map[trace.SurfaceID]surfaceTree
	segments []segment
	strokes  []stroke
	// lengths is each stroke's path length in radii, for tapers.
	lengths []float64
	// members lists, stroke by stroke, the places of its segments, and
	// starts gives where each stroke's list begins and ends.
	members, starts []int32
	// overflow counts points where more than maxOverlap strokes met.
	overflow atomic.Uint64
}

// newStrokeIndex builds the index over strokes, which are in draw order,
// the first drawn first. Facing is the cosine below which a stroke does not
// paint a face, and cover is the hand's cover. It refuses a missing brush
// or composer, a facing outside [-1, 1], a cover outside [0, 1], and any
// stroke that is not whole, naming the stroke.
func newStrokeIndex(strokes []stroke, b brush, c composer, facing,
	cover float64) (*strokeIndex, error) {
	if err := checkSettings(b, c, facing, cover); err != nil {
		return nil, err
	}
	for i := range strokes {
		if err := strokes[i].check(); err != nil {
			return nil, fmt.Errorf("hand: stroke %d: %w", i, err)
		}
	}
	return indexOver(strokes, segmentsOf(strokes), b, c, facing, cover)
}

// checkSettings refuses what an index cannot be built with.
func checkSettings(b brush, c composer, facing, cover float64) error {
	switch {
	case b == nil:
		return errors.New("hand: an index needs a brush")
	case c == nil:
		return errors.New("hand: an index needs a composer")
	case !(facing >= -1 && facing <= 1):
		return fmt.Errorf("hand: facing %v is not a cosine in [-1, 1]", facing)
	case !(cover >= 0 && cover <= 1):
		return fmt.Errorf("hand: cover %v is not in [0, 1]", cover)
	}
	return nil
}

// check refuses a stroke the index cannot hold: no path, a path of points
// that are not numbers, a radius that is not above zero, a scale below
// zero, a facing that is not a unit vector, or an opacity outside (0, 1].
func (s stroke) check() error {
	if len(s.path) == 0 {
		return errors.New("the path is empty")
	}
	for i, point := range s.path {
		if !point.Finite() {
			return fmt.Errorf("path point %d is not finite", i)
		}
	}
	switch {
	case !(s.radius > 0) || math.IsInf(s.radius, 0):
		return fmt.Errorf("radius %v is not above zero and finite", s.radius)
	case !(s.scale >= 0) || math.IsInf(s.scale, 0):
		return fmt.Errorf("scale %v is below zero or not finite", s.scale)
	case !s.facing.Finite() || math.Abs(s.facing.Len()-1) > unitTolerance:
		return fmt.Errorf("facing %v is not a unit vector", s.facing)
	case !(s.opacity > 0 && s.opacity <= 1):
		return fmt.Errorf("opacity %v is not in (0, 1]", s.opacity)
	}
	return nil
}

// pathLength is the length of a path, in its own units.
func pathLength(path []maths.Vec) float64 {
	total := 0.0
	for i := 1; i < len(path); i++ {
		total += path[i].Sub(path[i-1]).Len()
	}
	return total
}

// segmentsOf cuts every stroke's path into segments, in path order, stroke
// by stroke. A path of one place, or of places that are all one, is a
// single segment of no length, lying in the middle of its path.
func segmentsOf(strokes []stroke) []segment {
	var cut []segment
	for i := range strokes {
		path, total := strokes[i].path, pathLength(strokes[i].path)
		if total == 0 {
			cut = append(cut, segment{stroke: int32(i), a: path[0], b: path[0],
				from: stampAlong})
			continue
		}
		done := 0.0
		for k := 1; k < len(path); k++ {
			span := path[k].Sub(path[k-1]).Len() / total
			cut = append(cut, segment{stroke: int32(i), a: path[k-1],
				b: path[k], from: done, span: span})
			done += span
		}
	}
	return cut
}

// indexOver builds the index over strokes and their segments, which may be
// in any order: every answer is the same whichever order the tree is built
// in. It sorts the segments by surface, keeping their order within one.
func indexOver(strokes []stroke, segments []segment, b brush, c composer,
	facing, cover float64) (*strokeIndex, error) {
	if err := checkSegments(len(segments)); err != nil {
		return nil, err
	}
	slices.SortStableFunc(segments, func(one, other segment) int {
		return cmp.Compare(strokes[one.stroke].surface,
			strokes[other.stroke].surface)
	})
	surfaces, err := treesOver(strokes, segments)
	if err != nil {
		return nil, err
	}
	index := &strokeIndex{brush: b, compose: c, facing: facing, cover: cover,
		surfaces: surfaces, segments: segments, strokes: strokes}
	index.lengths = make([]float64, len(strokes))
	for i := range strokes {
		index.lengths[i] = pathLength(strokes[i].path) / strokes[i].radius
	}
	index.starts, index.members = membersOf(len(strokes), segments)
	return index, nil
}

// checkSegments refuses a count of segments that is more than an index
// holds.
func checkSegments(count int) error {
	if count > maxSegments {
		return fmt.Errorf("hand: %d segments is more than an index holds", count)
	}
	return nil
}

// treesOver builds one box tree for each run of segments on one surface.
func treesOver(strokes []stroke, segments []segment) (
	map[trace.SurfaceID]surfaceTree, error) {
	trees := make(map[trace.SurfaceID]surfaceTree)
	for first := 0; first < len(segments); {
		surface := strokes[segments[first].stroke].surface
		end := first
		boxes := make([]strategies.TreeBox, 0)
		for end < len(segments) && strokes[segments[end].stroke].surface == surface {
			one := segments[end]
			box := maths.SegmentBox(one.a, one.b, strokes[one.stroke].radius)
			boxes = append(boxes, strategies.TreeBox{
				Low:  [3]float64{box.Min.X, box.Min.Y, box.Min.Z},
				High: [3]float64{box.Max.X, box.Max.Y, box.Max.Z}})
			end++
		}
		tree, err := strategies.BuildBoxTree(boxes, treeStack)
		if err != nil {
			return nil, fmt.Errorf("hand: surface %d: %w", surface, err)
		}
		trees[surface] = surfaceTree{tree: tree, first: int32(first),
			end: int32(end)}
		first = end
	}
	return trees, nil
}

// membersOf lists the places of each stroke's segments, stroke by stroke,
// and where each stroke's list starts; the list ends where the next starts.
func membersOf(count int, segments []segment) (starts, members []int32) {
	starts = make([]int32, count+1)
	for _, one := range segments {
		starts[one.stroke+1]++
	}
	for i := 1; i <= count; i++ {
		starts[i] += starts[i-1]
	}
	members = make([]int32, len(segments))
	next := slices.Clone(starts[:count])
	for place, one := range segments {
		members[next[one.stroke]] = int32(place)
		next[one.stroke]++
	}
	return starts, members
}

// gathered is the strokes found covering one point: the latest maxOverlap
// of them, whatever order they were found in.
type gathered struct {
	ids     [maxOverlap]int32
	count   int
	dropped bool // a stroke was left out, so the point overflowed
}

// offer adds a stroke found covering the point. A stroke already held is
// not held twice. When the array is full, the stroke replaces the earliest
// one held if it is later, and either way a stroke is left out.
func (g *gathered) offer(s int32) {
	if slices.Contains(g.ids[:g.count], s) {
		return
	}
	if g.count < maxOverlap {
		g.ids[g.count] = s
		g.count++
		return
	}
	g.dropped = true
	earliest := 0
	for i := 1; i < maxOverlap; i++ {
		if g.ids[i] < g.ids[earliest] {
			earliest = i
		}
	}
	if s > g.ids[earliest] {
		g.ids[earliest] = s
	}
}

// faces is whether a stroke paints a face: the stroke's facing and the
// hit's normal are unit vectors of the same space, so their dot product is
// their cosine. A normal that is no number is not faced.
func (index *strokeIndex) faces(s *stroke, normal maths.Vec) bool {
	return s.facing.Dot(normal) >= index.facing
}

// reaches is whether one segment's capsule holds a point on a face its
// stroke paints.
func (index *strokeIndex) reaches(one segment, local, normal maths.Vec) bool {
	s := &index.strokes[one.stroke]
	if !index.faces(s, normal) {
		return false
	}
	distance, _ := maths.NearestOnSegment(local, one.a, one.b)
	return distance <= s.radius
}

// gather finds the strokes covering a point of a surface.
func (index *strokeIndex) gather(tree surfaceTree, local, normal maths.Vec) gathered {
	var found gathered
	var stack [treeStack]int32
	visit := func(leaf int32) bool {
		one := index.segments[tree.first+leaf]
		if index.reaches(one, local, normal) {
			found.offer(one.stroke)
		}
		return true
	}
	// The stack is the one the tree was built for, so it is always enough.
	_ = tree.tree.Containing([3]float64{local.X, local.Y, local.Z}, stack[:],
		visit)
	return found
}

// reach is a segment a point lies within the capsule of.
type reach struct {
	one       segment
	distance  float64
	nearestAt float64 // where along the segment the point's nearest place is
}

// nearer is whether a reach is the stronger of two: the closer, and when
// they are as close, the earlier on the path, so that the choice does not
// depend on the order segments are held in.
func (r reach) nearer(other reach) bool {
	if r.distance != other.distance {
		return r.distance < other.distance
	}
	return r.one.from < other.one.from
}

// within is one stroke's footprint at a point: its strongest segment there,
// the nearest one, so a stroke deposits once however its path bends. It is
// false where the stroke has no segment within its radius of the point, or
// does not face the normal. The footprint's tooth is left for the index to
// set once for all the strokes over the point.
func (index *strokeIndex) within(s int32, local, normal maths.Vec) (footprint, bool) {
	near, found := index.nearest(s, local, normal)
	if !found {
		return footprint{}, false
	}
	return index.footprintOf(s, near, local), true
}

// nearest is the segment of a stroke nearest a point, within the stroke's
// radius of it. It is false where there is none, or where the stroke does
// not face the normal.
func (index *strokeIndex) nearest(s int32, local, normal maths.Vec) (reach, bool) {
	held := &index.strokes[s]
	if !index.faces(held, normal) {
		return reach{}, false
	}
	var best reach
	found := false
	for _, place := range index.members[index.starts[s]:index.starts[s+1]] {
		one := index.segments[place]
		distance, along := maths.NearestOnSegment(local, one.a, one.b)
		if !(distance <= held.radius) {
			continue
		}
		candidate := reach{one: one, distance: distance, nearestAt: along}
		if !found || candidate.nearer(best) {
			best, found = candidate, true
		}
	}
	return best, found
}

// acrossOf is the way a footprint's across grows at a point, as a unit
// vector of the surface's space lying in its tangent plane. A segment's is
// the stroke's facing turned to its direction, the same as footprintOf's
// sign; a stamp has no direction, so its across grows outward from its
// middle. It is zero where there is none.
func (index *strokeIndex) acrossOf(s int32, near reach, local, normal maths.Vec) maths.Vec {
	direction := near.one.b.Sub(near.one.a)
	across := index.strokes[s].facing.Cross(direction)
	if across.Len() < noDirection {
		across = local.Sub(near.one.a.Add(direction.Scale(near.nearestAt)))
	}
	flat := across.Sub(normal.Scale(across.Dot(normal)))
	if flat.Len() < noDirection {
		return maths.Vec{}
	}
	return flat.Unit()
}

// relief is what the strokes over a point raise, each weighted by its
// cover, before it is shared over the film's cover.
type relief struct {
	height float64   // scene units
	tilt   maths.Vec // the surface's space; cover times slope times across
}

// raise adds one stroke's mark: its height in radii becomes scene units by
// the stroke's radius and scale. Slope is a height per distance, both in
// radii, so it has no unit to scale. Both are times the stroke's relief.
func (r *relief) raise(laid mark, s *stroke, across maths.Vec) {
	scale := s.scale
	if scale == 0 {
		scale = 1
	}
	stands := s.relief
	if stands == 0 {
		stands = 1
	}
	r.height += laid.cover * laid.height * s.radius * scale * stands
	r.tilt = r.tilt.Add(across.Scale(laid.cover * laid.slope * stands))
}

// onto sets a film's height and normal from the relief. The film's cover is
// the one the strokes joined to, before the hand's cover scales it. The
// normal is the hit's outward normal in world space, tilted away from the
// side the paint rises toward, which is turned out of the surface's space
// through the hit's own. A flat relief, or a hit with no outward normal,
// leaves the normal zero, which the stack reads as unchanged.
func (r relief) onto(film *trace.Deposit, hit trace.SurfaceSample) {
	if film.Cover == 0 {
		return
	}
	film.Height = r.height / film.Cover
	if r.tilt == (maths.Vec{}) || hit.OutwardNormal == (maths.Vec{}) {
		return
	}
	tilt := hit.Space.Orientation.Out(r.tilt.Scale(1 / film.Cover))
	film.Normal = hit.OutwardNormal.Sub(tilt).Unit()
}

// footprintOf is where a point lies within a stroke, by the segment nearest
// it. Across is positive on the left of travel, seen from outside: the side
// the facing turned toward the path's direction points to.
func (index *strokeIndex) footprintOf(s int32, near reach, local maths.Vec) footprint {
	held := &index.strokes[s]
	direction := near.one.b.Sub(near.one.a)
	nearest := near.one.a.Add(direction.Scale(near.nearestAt))
	side := held.facing.Cross(direction).Dot(local.Sub(nearest))
	return footprint{
		along:  near.one.from + near.one.span*near.nearestAt,
		across: math.Copysign(near.distance/held.radius, side),
		length: index.lengths[s],
		local:  local,
		seed:   held.seed,
		shape:  held.shape,
	}
}

// treeFor is the tree of the surface a query hits, if the query is a hit
// of a surface with an object point and the hand paints at all.
func (index *strokeIndex) treeFor(query trace.HandQuery) (surfaceTree, bool) {
	if query.Hit.Kind != trace.HitSurface || index.cover == 0 ||
		query.Hit.Anchor.Kind != trace.AnchorObjectPoint {
		return surfaceTree{}, false
	}
	tree, found := index.surfaces[query.Hit.Anchor.SurfaceID]
	return tree, found
}

// deposit is the hand's sampler. It gathers the strokes covering the hit,
// lays them in draw order through the composer, and scales the film's cover
// by the hand's. It allocates nothing and writes only the overflow count,
// atomically, so workers share the index freely.
func (index *strokeIndex) deposit(query trace.HandQuery) trace.Deposit {
	tree, found := index.treeFor(query)
	if !found {
		return trace.Deposit{}
	}
	local, normal := query.Hit.Anchor.Local, query.Hit.LocalNormal
	covering := index.gather(tree, local, normal)
	if covering.dropped {
		index.overflow.Add(1)
		overflowTotal.Add(1)
	}
	if covering.count == 0 {
		return trace.Deposit{}
	}
	return index.lay(&covering, query.Hit)
}

// lay composes the gathered strokes, in draw order, over nothing, and
// gives the film their relief.
func (index *strokeIndex) lay(covering *gathered, hit trace.SurfaceSample) trace.Deposit {
	local, normal := hit.Anchor.Local, hit.LocalNormal
	slices.Sort(covering.ids[:covering.count])
	tooth := toothAt(local)
	var film trace.Deposit
	var raised relief
	for _, s := range covering.ids[:covering.count] {
		// The stroke was found covering the point, so it has a segment there.
		near, _ := index.nearest(s, local, normal)
		where := index.footprintOf(s, near, local)
		where.tooth = tooth
		laid := index.brush(where)
		laid.cover *= index.strokes[s].opacity
		film = index.compose(film, index.strokes[s].paint, laid)
		// A mark with no slope tilts nothing, so its across way is not
		// worked out: most strokes of most media have none.
		var across maths.Vec
		if laid.slope != 0 && laid.cover != 0 {
			across = index.acrossOf(s, near, local, normal)
		}
		raised.raise(laid, &index.strokes[s], across)
	}
	raised.onto(&film, hit)
	film.Cover *= index.cover
	return film
}

// overflowTotal counts, across every index in the process, the points
// where more than maxOverlap strokes met. One counter and one collector
// serve every frame and every hand, so nothing is registered per render
// and nothing has to be unregistered when a render ends.
var (
	overflowTotal    atomic.Uint64
	overflowObserved sync.Once
)

// observeOverflow reports overflowTotal as slayer_paint_overflow_total,
// read from the atomic at each scrape. Only its first call registers; a
// hand calls it each time it is prepared.
func observeOverflow() {
	overflowObserved.Do(func() {
		observability.RegisterCollector(func() []observability.Sample {
			return []observability.Sample{{Name: paintOverflowTotal,
				Value: float64(overflowTotal.Load())}}
		})
	})
}
