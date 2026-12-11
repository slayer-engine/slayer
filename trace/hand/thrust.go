package hand

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A thrust's shape is how its brush moves along the stroke's path: where
// it touches down and lifts, where it pivots, and the splabs it lays, each
// cut by how the path bends. It is worked out once, when the hand is
// prepared, in radii along the path, and read by the oil brush at every
// hit (doc/painting-review/splabs.md, "The brush in the hand").

// The numbers that cut a thrust into loads, pivots and splabs.
const (
	// thrustBend is the turn a splab carries before the next one starts.
	thrustBend = 35 * math.Pi / 180
	// thrustShortest and thrustLongest bound a splab, in radii.
	thrustShortest = 0.8
	thrustLongest  = 4.0
	// thrustLoad is how many radii a load of the brush lasts, and
	// thrustLoadWander how far a lift wanders, as a share of a load.
	thrustLoad       = 10.0
	thrustLoadWander = 0.2
	// thrustPivot is a turn this sharp, within thrustPivotSpan radii,
	// where one thrust ends and the next begins: the brush pivots.
	thrustPivot     = 70 * math.Pi / 180
	thrustPivotSpan = 1.0
	// thrustLoadIndex keeps the loads' noise apart from the splabs'.
	thrustLoadIndex = 100
)

// thrustShape is a stroke's brush movement, in radii along its path.
type thrustShape struct {
	length float64 // the path's length in radii
	// loads are where the brush touches down, from nought, and then the
	// path's length: a load runs from one to the next.
	loads []float64
	// pivots are where the brush pivots without lifting.
	pivots []float64
	// splabs are the splabs in order along the path.
	splabs []thrustSplab
}

// thrustSplab is one splab of a thrust: where it ends along the path, in
// radii, how far the path turns over it, signed by the stroke's facing,
// and how fast, in radians a radius.
type thrustSplab struct {
	end, turn, rate float64
}

// shapeOf works out a stroke's thrust shape from its path in its own space,
// its outward facing, its radius and its seed. A path of one point, a dab,
// is one splab and one load, a radius long.
func shapeOf(path []maths.Vec, facing maths.Vec, radius float64, seed uint64) *thrustShape {
	lengths := make([]float64, len(path))
	for i := 1; i < len(path); i++ {
		lengths[i] = lengths[i-1] + path[i].Sub(path[i-1]).Len()/radius
	}
	total := lengths[len(lengths)-1]
	if total == 0 {
		return &thrustShape{length: 1, loads: []float64{0, 1},
			splabs: []thrustSplab{{end: 1}}}
	}
	turns := make([]float64, len(path))
	for i := 1; i < len(path)-1; i++ {
		a, b := path[i].Sub(path[i-1]), path[i+1].Sub(path[i])
		turns[i] = math.Atan2(facing.Dot(a.Cross(b)), a.Dot(b))
	}
	return &thrustShape{length: total, loads: loadsAlong(total, seed),
		pivots: pivotsAlong(turns, lengths), splabs: splabsAlong(turns, lengths)}
}

// splabsAlong cuts a path into splabs by how it bends: a splab runs on
// until the path has turned thrustBend, once it is thrustShortest long, or
// until it is thrustLongest long. A last splab shorter than half the
// shortest joins the one before it.
func splabsAlong(turns, lengths []float64) []thrustSplab {
	var splabs []thrustSplab
	start, turned := 0.0, 0.0
	for i := 1; i < len(lengths)-1; i++ {
		turned += turns[i]
		long := lengths[i] - start
		if math.Abs(turned) >= thrustBend && long >= thrustShortest || long >= thrustLongest {
			splabs = append(splabs, thrustSplab{end: lengths[i], turn: turned,
				rate: math.Abs(turned) / long})
			start, turned = lengths[i], 0
		}
	}
	total := lengths[len(lengths)-1]
	long := total - start
	if long < thrustShortest/2 && len(splabs) > 0 {
		splabs[len(splabs)-1].end = total
		return splabs
	}
	return append(splabs, thrustSplab{end: total, turn: turned,
		rate: math.Abs(turned) / long})
}

// loadsAlong is where the brush touches down along a path of a length, in
// radii: every thrustLoad radii or so, wandering by the seed, and never
// leaving a last load shorter than half of one.
func loadsAlong(total float64, seed uint64) []float64 {
	loads := []float64{0}
	for k := int64(1); ; k++ {
		next := loads[len(loads)-1] +
			thrustLoad*(1+thrustLoadWander*(2*noise.Hash(seed, thrustLoadIndex+k)-1))
		if next > total-thrustLoad/2 {
			return append(loads, total)
		}
		loads = append(loads, next)
	}
}

// pivotsAlong is where a path turns more than thrustPivot within
// thrustPivotSpan radii, each at the middle of that span, and never two
// within twice the span.
func pivotsAlong(turns, lengths []float64) []float64 {
	var pivots []float64
	for i := 1; i < len(lengths)-1; i++ {
		turned, j := 0.0, i
		for j < len(lengths)-1 && lengths[j]-lengths[i] < thrustPivotSpan {
			turned += turns[j]
			j++
		}
		at := (lengths[i] + lengths[j]) / 2
		if math.Abs(turned) > thrustPivot &&
			(len(pivots) == 0 || at-pivots[len(pivots)-1] > 2*thrustPivotSpan) {
			pivots = append(pivots, at)
		}
	}
	return pivots
}

// loadAt is which load a place along the path is in, and how far through
// it, from nought at the touch-down to one at the lift.
func (shape *thrustShape) loadAt(s float64) (int, float64) {
	l := 0
	for l < len(shape.loads)-2 && s > shape.loads[l+1] {
		l++
	}
	from, to := shape.loads[l], shape.loads[l+1]
	return l, max(0, min(1, (s-from)/(to-from)))
}

// splabAt is which splab a place along the path is in.
func (shape *thrustShape) splabAt(s float64) int {
	k := 0
	for k < len(shape.splabs)-1 && s > shape.splabs[k].end {
		k++
	}
	return k
}
