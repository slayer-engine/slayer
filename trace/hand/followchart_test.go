package hand

// A tool, kept as a test until it is a verb: splabs that follow their
// thrust's shape, an aggregate of kinds and sizes. A thrust is cut into
// splabs by how it bends: a splab runs on until the path has turned
// splabTurn or it is splabLongest half widths long, so a straight run lays
// long splabs and a turn short ones. A splab is narrower the tighter its
// turn, and narrower still on the turn's inside, so it fans round as a
// wedge. Each splab is drawn in its kind's ink: a brick (straight), a
// pyramid (between) or a wedge (a turn), over a thin line of the path.
//
// PLANS lists plan files and NAMES their labels, by commas; RADIUS is the
// layer, the coarsest unless given; FOLLOW_OUT is the sheet: each plan's
// longest thrusts, a row of four, two rows a plan.

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths/noise"
)

const (
	followPerPlan = 8
	splabTurn     = 35 * math.Pi / 180 // the turn a splab carries before the next
	splabShortest = 0.8                // half widths
	splabLongest  = 4.0                // half widths
	brickRate     = 0.15               // radians a half width, below which a splab is a brick
	wedgeRate     = 0.45               // above which it is a wedge
	narrowing     = 1.2                // how a turn narrows a splab
	insideSqueeze = 0.5                // how much more the inside of a turn narrows
)

var (
	brickInk   = color.RGBA{38, 30, 26, 255}
	pyramidInk = color.RGBA{128, 74, 36, 255}
	wedgeInk   = color.RGBA{36, 50, 118, 255}
	pathInk    = color.RGBA{150, 150, 150, 255}
)

// followed is one splab of a thrust: where it ends along the path, how far
// it turns, signed, and how fast, in radians a half width.
type followed struct {
	end, turn, rate float64
}

func (f followed) ink() color.RGBA {
	switch {
	case f.rate < brickRate:
		return brickInk
	case f.rate > wedgeRate:
		return wedgeInk
	}
	return pyramidInk
}

func TestFollowingSplabs(t *testing.T) {
	list, out := os.Getenv("PLANS"), os.Getenv("FOLLOW_OUT")
	if list == "" || out == "" {
		t.Skip("PLANS, NAMES and FOLLOW_OUT name the plans, their labels and the sheet")
	}
	names := strings.Split(os.Getenv("NAMES"), ",")
	var plans [][]planned
	radius := 0.0
	for _, name := range strings.Split(list, ",") {
		_, strokes := readPlan(t, name)
		plans = append(plans, strokes)
		radius = max(radius, layerRadii(strokes)[0])
	}
	if text := os.Getenv("RADIUS"); text != "" {
		r, err := strconv.ParseFloat(text, 64)
		if err != nil {
			t.Fatalf("RADIUS %q", text)
		}
		radius = r
	}
	type pick struct {
		s     planned
		order int
		long  float64
	}
	var chosen [][]pick
	widest := 0.0
	for _, strokes := range plans {
		var list []pick
		for order, s := range strokes {
			if s.radius == radius {
				list = append(list, pick{s, order, pathLengthOf(s.path)})
			}
		}
		slices.SortFunc(list, func(a, b pick) int { return cmp.Compare(b.long, a.long) })
		list = list[:min(followPerPlan, len(list))]
		for _, p := range list {
			b := strokeBox([]planned{p.s}, 1, image.Rect(-1<<20, -1<<20, 1<<20, 1<<20))
			widest = max(widest, float64(max(b.Dx(), b.Dy()))+2*radius)
		}
		chosen = append(chosen, list)
	}
	zoom := float64(specimenCell-sheetLabel) / widest
	rowsPer := (followPerPlan + specimenColumns - 1) / specimenColumns
	sheet := whiteSheet(specimenColumns*specimenCell, len(plans)*rowsPer*specimenCell)
	for p, list := range chosen {
		name := strconv.Itoa(p + 1)
		if p < len(names) && names[p] != "" {
			name = names[p]
		}
		for i, k := range list {
			left := (i % specimenColumns) * specimenCell
			top := (p*rowsPer + i/specimenColumns) * specimenCell
			var cx, cy float64
			for _, q := range k.s.path {
				cx, cy = cx+q[0], cy+q[1]
			}
			cx, cy = cx/float64(len(k.s.path)), cy/float64(len(k.s.path))
			points := make([][2]float64, len(k.s.path))
			for j, q := range k.s.path {
				points[j] = [2]float64{float64(left) + specimenCell/2 + (q[0]-cx)*zoom,
					float64(top) + (specimenCell+sheetLabel)/2 + (q[1]-cy)*zoom}
			}
			splabs := followStroke(sheet, points, radius*zoom, uint64(k.order+1)*noise.Golden)
			kinds := map[color.RGBA]int{}
			for _, f := range splabs {
				kinds[f.ink()]++
			}
			writeChartLabel(sheet, name+", stroke "+strconv.Itoa(k.order+1)+": "+
				strconv.Itoa(kinds[brickInk])+" brick, "+strconv.Itoa(kinds[pyramidInk])+
				" pyramid, "+strconv.Itoa(kinds[wedgeInk])+" wedge", left+8, top+20)
		}
	}
	writePNG(t, out, sheet)
}

// cutByTurn cuts a path into splabs by how it bends, given its vertices'
// distances along it, and the half width that measures it.
func cutByTurn(points [][2]float64, lengths []float64, half float64) []followed {
	var splabs []followed
	start, turned := 0.0, 0.0
	for i := 1; i < len(points)-1; i++ {
		a, b, c := points[i-1], points[i], points[i+1]
		d1 := [2]float64{b[0] - a[0], b[1] - a[1]}
		d2 := [2]float64{c[0] - b[0], c[1] - b[1]}
		turned += math.Atan2(d1[0]*d2[1]-d1[1]*d2[0], d1[0]*d2[0]+d1[1]*d2[1])
		long := lengths[i] - start
		if (math.Abs(turned) >= splabTurn && long >= splabShortest*half) || long >= splabLongest*half {
			splabs = append(splabs, followed{end: lengths[i], turn: turned,
				rate: math.Abs(turned) / (long / half)})
			start, turned = lengths[i], 0
		}
	}
	total := lengths[len(lengths)-1]
	long := total - start
	if long < splabShortest*half/2 && len(splabs) > 0 {
		splabs[len(splabs)-1].end = total
		return splabs
	}
	return append(splabs, followed{end: total, turn: turned,
		rate: math.Abs(turned) / max(long/half, 1e-9)})
}

// How long a load lasts, how much a pivot presses, and what makes one.
const (
	loadLength  = 10.0               // half widths a load of the brush lasts
	loadJitter  = 0.2                // how far a lift wanders, of a load
	pivotTurn   = 70 * math.Pi / 180 // a turn this sharp is a new thrust
	pivotWindow = 1.0                // over this many half widths
	pivotSwell  = 0.3                // how much wider the brush presses there
	pivotReach  = 0.6                // half widths the press spreads either side
)

// loadsOf is where the brush touches down along a path, from nought, and
// last its end: a load lasts about loadLength half widths, then the brush
// lifts and touches down again. The last load is never a sliver.
func loadsOf(total, half float64, seed uint64) []float64 {
	marks := []float64{0}
	for k := int64(1); ; k++ {
		next := marks[len(marks)-1] + loadLength*half*(1+loadJitter*(2*noise.Hash(seed, 100+k)-1))
		if next > total-loadLength*half/2 {
			break
		}
		marks = append(marks, next)
	}
	return append(marks, total)
}

// pivotsOf is where along a path it turns more than pivotTurn within
// pivotWindow half widths: where one thrust ends and the next begins, and
// the brush pivots without lifting.
func pivotsOf(points [][2]float64, lengths []float64, half float64) []float64 {
	var pivots []float64
	for i := 1; i < len(points)-1; i++ {
		j := i
		for j < len(points)-1 && lengths[j]-lengths[i] < pivotWindow*half {
			j++
		}
		if j == i || j >= len(points) {
			continue
		}
		a := math.Atan2(points[i][1]-points[i-1][1], points[i][0]-points[i-1][0])
		b := math.Atan2(points[j][1]-points[j-1][1], points[j][0]-points[j-1][0])
		turn := math.Abs(math.Remainder(b-a, 2*math.Pi))
		if turn > pivotTurn && (len(pivots) == 0 || lengths[i]-pivots[len(pivots)-1] > 2*pivotWindow*half) {
			pivots = append(pivots, (lengths[i]+lengths[j])/2)
		}
	}
	return pivots
}

// narrowOf is how a splab's turn narrows the brush on one side of it: the
// tighter the turn the narrower, and the inside of the turn more.
func narrowOf(f followed, side float64) float64 {
	narrow := 1 / (1 + narrowing*f.rate)
	if f.turn != 0 && math.Signbit(f.turn) == math.Signbit(side) {
		narrow *= 1 - insideSqueeze*min(1, f.rate)
	}
	return narrow
}

// modulation is the brush's width at a place along the path, from the
// splabs' turns, without steps: each splab's narrowing holds at its
// middle and eases into the next splab's between their middles.
func modulation(splabs []followed, s, side float64) float64 {
	middle := func(k int) float64 {
		start := 0.0
		if k > 0 {
			start = splabs[k-1].end
		}
		return (start + splabs[k].end) / 2
	}
	if s <= middle(0) {
		return narrowOf(splabs[0], side)
	}
	for k := 0; k < len(splabs)-1; k++ {
		a, b := middle(k), middle(k+1)
		if s < b {
			share := smooth(a, b, s)
			return narrowOf(splabs[k], side)*(1-share) + narrowOf(splabs[k+1], side)*share
		}
	}
	return narrowOf(splabs[len(splabs)-1], side)
}

// pivotPress is how much wider the brush is at a place for pressing as it
// pivots: one away from a pivot, swelling to one and pivotSwell at one.
func pivotPress(pivots []float64, s, half float64) float64 {
	press := 1.0
	for _, p := range pivots {
		near := math.Abs(s-p) / (pivotReach * half)
		if near < 1 {
			press = max(press, 1+pivotSwell*(1-near*near))
		}
	}
	return press
}

// followStroke lays one path as splabs cut by its turns, and gives them.
// The splabs join; the brush pivots at a sharp turn and lifts only when a
// load runs out, touching down again full.
func followStroke(sheet *image.RGBA, points [][2]float64, half float64, seed uint64) []followed {
	if len(points) == 1 {
		points = append(points, [2]float64{points[0][0] + half*0.6, points[0][1] + half*0.2})
	}
	points = chaikin(points, 3)
	lengths := make([]float64, len(points))
	for i := 1; i < len(points); i++ {
		lengths[i] = lengths[i-1] + math.Hypot(points[i][0]-points[i-1][0], points[i][1]-points[i-1][1])
	}
	total := lengths[len(lengths)-1]
	splabs := cutByTurn(points, lengths, half)
	loads := loadsOf(total, half, seed)
	pivots := pivotsOf(points, lengths, half)
	reach := 1.5 * half
	lo, hi := [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for _, p := range points {
		lo = [2]float64{min(lo[0], p[0]-reach), min(lo[1], p[1]-reach)}
		hi = [2]float64{max(hi[0], p[0]+reach), max(hi[1], p[1]+reach)}
	}
	bounds := sheet.Bounds()
	for y := max(int(lo[1]), bounds.Min.Y); y < min(int(hi[1])+1, bounds.Max.Y); y++ {
		for x := max(int(lo[0]), bounds.Min.X); x < min(int(hi[0])+1, bounds.Max.X); x++ {
			s, d, side, past := nearestOnPath(points, lengths, [2]float64{float64(x), float64(y)})
			// t runs over the load this place is in: from the touch-down to
			// the lift, where the brush runs dry and leaves the paper
			l := 0
			for l < len(loads)-2 && s > loads[l+1] {
				l++
			}
			t := (s - loads[l]) / (loads[l+1] - loads[l])
			if past > 0 {
				tip := 0.5 + 0.5*noise.Gradient(seed+7, s/half*streakLength, side*bristles*d/half, 0.5)
				if tip < 0.72 || past > half*0.9*(tip-0.6) || d > half*pressure(1) {
					continue
				}
			}
			k := 0
			for k < len(splabs)-1 && s > splabs[k].end {
				k++
			}
			f := splabs[k]
			own := seed ^ uint64(k+1)*noise.Golden
			along := s / half
			edge := 1 + raggedEdge*noise.Gradient(own, along*1.5, side*3, 0.5) +
				raggedFine*noise.Gradient(own+1, along*6, side*7, 0.5)
			width := half * pressure(t) * edge * modulation(splabs, s, side) * pivotPress(pivots, s, half)
			if d > width {
				continue
			}
			u := d / width
			dry := 0.6*smooth(0.55, 1, t) + 0.2*u*u
			streak := 0.5 + 0.5*noise.Gradient(seed+7, along*streakLength, side*u*bristles, 0.5)
			if streak < dry {
				continue
			}
			load := 0.95 * (1 - 0.45*t) * (0.92 + 0.08*noise.Gradient(seed+9, along*3, side*u*5, 0.5))
			ink, under := f.ink(), sheet.RGBAAt(x, y)
			sheet.SetRGBA(x, y, color.RGBA{over(under.R, ink.R, load), over(under.G, ink.G, load),
				over(under.B, ink.B, load), 255})
		}
	}
	for i := 1; i < len(points); i++ {
		line(sheet, points[i-1], points[i], pathInk)
	}
	return splabs
}
