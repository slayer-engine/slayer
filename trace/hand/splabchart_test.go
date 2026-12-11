package hand

// A tool, kept as a test until it is a verb: ragged splabs, after zenga's
// brush, drawn from plans on white. Each stroke is one thrust and one
// load, laid as COUNT splabs (3 unless given) sharing its depth: the
// brush presses in, carries and lifts, so its width swells and thins;
// each splab's edge is torn by its own noise; a ragged tear parts one
// splab from the next; the load runs dry along the thrust and at the
// brush's edges, in streaks along the bristles (kasure).
//
// PLANS lists plan files and NAMES their labels, by commas; RADIUS is the
// layer, the coarsest unless given. SPLABS_OUT is a sheet of every plan's
// layer side by side; SPECIMENS_OUT, if given, the first plan's longest
// thrusts drawn large, one to a cell.

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths/noise"
)

const (
	specimenCells   = 12
	specimenColumns = 4
	specimenCell    = 520
	raggedEdge      = 0.22 // how far the edge tears, of the half width
	raggedFine      = 0.10 // its finer tearing
	raggedTear      = 0.14 // the tear between splabs, of the half width
	raggedJitter    = 0.18 // how far a splab's end wanders, of its share
	bristles        = 9.0  // bristle streaks across the brush
	streakLength    = 0.6  // how slowly a streak changes along, per half width
	layerInk        = 0.3  // the ink of the layer sheet, thinned to show overlap
)

var sumi = color.RGBA{38, 30, 26, 255}

func TestRaggedSplabs(t *testing.T) {
	list, out := os.Getenv("PLANS"), os.Getenv("SPLABS_OUT")
	if list == "" || out == "" {
		t.Skip("PLANS, NAMES and SPLABS_OUT name the plans, their labels and the sheet")
	}
	names := strings.Split(os.Getenv("NAMES"), ",")
	count := 3
	if text := os.Getenv("COUNT"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 {
			t.Fatalf("COUNT %q", text)
		}
		count = n
	}
	var plans [][]planned
	var reference image.Point
	radius := 0.0
	for _, name := range strings.Split(list, ",") {
		size, strokes := readPlan(t, name)
		reference = size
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
	var every []planned
	for i, strokes := range plans {
		kept := strokes[:0:0]
		for _, s := range strokes {
			if s.radius == radius {
				kept = append(kept, s)
			}
		}
		plans[i] = kept
		every = append(every, kept...)
	}
	box := strokeBox(every, 1, image.Rectangle{Max: reference})
	panelW, panelH := box.Dx()*chartZoom, box.Dy()*chartZoom
	sheet := whiteSheet(panelW*len(plans), panelH+sheetLabel)
	inkCover = layerInk
	defer func() { inkCover, touched = 0.95, nil }()
	for column, strokes := range plans {
		left := column * panelW
		covered := map[int]int{}
		touched = func(x, y int) { covered[y*sheet.Bounds().Dx()+x]++ }
		for order, s := range strokes {
			points := make([][2]float64, len(s.path))
			for i, p := range s.path {
				points[i] = [2]float64{float64(left) + (p[0]-float64(box.Min.X)+.5)*chartZoom,
					float64(sheetLabel) + (p[1]-float64(box.Min.Y)+.5)*chartZoom}
			}
			raggedStroke(sheet, points, radius*chartZoom, count, uint64(order+1)*noise.Golden)
		}
		name := strconv.Itoa(column + 1)
		if column < len(names) && names[column] != "" {
			name = names[column]
		}
		layers := 0
		for _, n := range covered {
			layers += n
		}
		deep := float64(layers) / float64(max(1, len(covered)))
		writeChartLabel(sheet, name+", radius "+strconv.FormatFloat(radius, 'g', -1, 64)+
			" px, "+strconv.Itoa(count)+" splabs a thrust, ink at "+
			strconv.FormatFloat(layerInk, 'g', -1, 64)+"; each place painted "+
			strconv.FormatFloat(deep, 'f', 1, 64)+" times", left+8, 20)
	}
	writePNG(t, out, sheet)
	inkCover, touched = 0.95, nil
	if specimens := os.Getenv("SPECIMENS_OUT"); specimens != "" {
		writePNG(t, specimens, specimenSheet(plans[0], radius, count))
	}
}

// specimenSheet draws a plan's longest thrusts of one layer large, one to a
// cell, all at one zoom so their sizes compare.
func specimenSheet(strokes []planned, radius float64, count int) *image.RGBA {
	type kept struct {
		s     planned
		order int
		long  float64
	}
	var list []kept
	for order, s := range strokes {
		list = append(list, kept{s, order, pathLengthOf(s.path)})
	}
	slices.SortFunc(list, func(a, b kept) int { return cmp.Compare(b.long, a.long) })
	list = list[:min(specimenCells, len(list))]
	widest := 0.0
	for _, k := range list {
		b := strokeBox([]planned{k.s}, 1, image.Rect(-1<<20, -1<<20, 1<<20, 1<<20))
		widest = max(widest, float64(max(b.Dx(), b.Dy()))+2*radius)
	}
	zoom := float64(specimenCell-sheetLabel) / widest
	rows := (len(list) + specimenColumns - 1) / specimenColumns
	sheet := whiteSheet(specimenColumns*specimenCell, rows*specimenCell)
	for i, k := range list {
		left, top := (i%specimenColumns)*specimenCell, (i/specimenColumns)*specimenCell
		var cx, cy float64
		for _, p := range k.s.path {
			cx, cy = cx+p[0], cy+p[1]
		}
		cx, cy = cx/float64(len(k.s.path)), cy/float64(len(k.s.path))
		points := make([][2]float64, len(k.s.path))
		for j, p := range k.s.path {
			points[j] = [2]float64{float64(left) + specimenCell/2 + (p[0]-cx)*zoom,
				float64(top) + (specimenCell+sheetLabel)/2 + (p[1]-cy)*zoom}
		}
		raggedStroke(sheet, points, radius*zoom, count, uint64(k.order+1)*noise.Golden)
		writeChartLabel(sheet, "stroke "+strconv.Itoa(k.order+1)+", "+
			strconv.FormatFloat(k.long/radius, 'f', 1, 64)+" radii deep", left+8, top+20)
	}
	return sheet
}

func pathLengthOf(path [][2]float64) float64 {
	total := 0.0
	for i := 1; i < len(path); i++ {
		total += math.Hypot(path[i][0]-path[i-1][0], path[i][1]-path[i-1][1])
	}
	return total
}

func whiteSheet(w, h int) *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{255, 255, 255, 255}),
		image.Point{}, draw.Src)
	return sheet
}

func writePNG(t *testing.T, name string, sheet *image.RGBA) {
	t.Helper()
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, sheet); err != nil {
		t.Fatal(err)
	}
}

// pressure is the brush's width along its thrust, from entry at nought
// to lift at one: it swells as the brush presses in, holds, and thins as
// it lifts.
func pressure(t float64) float64 {
	press := 0.55 + 0.45*math.Sin(math.Pi/2*min(1, t/0.3))
	lift := 1 - 0.7*smooth(0.72, 1, t)
	return press * lift
}

func smooth(low, high, x float64) float64 {
	s := max(0, min(1, (x-low)/(high-low)))
	return s * s * (3 - 2*s)
}

// chaikin smooths a path by corner cutting, keeping its ends, so the
// planner's pixel steps do not show as lumps.
func chaikin(points [][2]float64, rounds int) [][2]float64 {
	for range rounds {
		if len(points) < 3 {
			return points
		}
		next := [][2]float64{points[0]}
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			next = append(next, [2]float64{.75*a[0] + .25*b[0], .75*a[1] + .25*b[1]},
				[2]float64{.25*a[0] + .75*b[0], .25*a[1] + .75*b[1]})
		}
		points = append(next, points[len(points)-1])
	}
	return points
}

// inkCover is how much one splab covers, and touched, if set, is told of
// every pixel a splab lays ink on.
var (
	inkCover = 0.95
	touched  func(x, y int)
)

// raggedStroke lays one thrust of a half width as count ragged splabs.
// Beyond where the brush lifts there is no cap: only the bristles that
// still hold ink run on a little, and fray.
func raggedStroke(sheet *image.RGBA, points [][2]float64, half float64, count int, seed uint64) {
	if len(points) == 1 {
		points = append(points, [2]float64{points[0][0] + half*0.6, points[0][1] + half*0.2})
	}
	points = chaikin(points, 3)
	lengths := make([]float64, len(points))
	for i := 1; i < len(points); i++ {
		lengths[i] = lengths[i-1] + math.Hypot(points[i][0]-points[i-1][0], points[i][1]-points[i-1][1])
	}
	total := lengths[len(lengths)-1]
	share := total / float64(count)
	ends := make([]float64, count+1)
	for k := range ends {
		ends[k] = float64(k) * share
		if k > 0 && k < count {
			ends[k] += raggedJitter * share * (2*noise.Hash(seed, int64(k)) - 1)
		}
	}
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
			t := s / total
			if past > 0 {
				// past the lift: a bristle with ink left runs on, and frays
				tip := 0.5 + 0.5*noise.Gradient(seed+7, s/half*streakLength, side*bristles*d/half, 0.5)
				if tip < 0.72 || past > half*0.9*(tip-0.6) || d > half*pressure(1) {
					continue
				}
			}
			k := 0
			for k < count-1 && s > ends[k+1] {
				k++
			}
			own := seed ^ uint64(k+1)*noise.Golden
			along := s / half
			edge := 1 + raggedEdge*noise.Gradient(own, along*1.5, side*3, 0.5) +
				raggedFine*noise.Gradient(own+1, along*6, side*7, 0.5)
			width := half * pressure(t) * edge
			if d > width {
				continue
			}
			u := d / width
			if k > 0 && math.Abs(s-ends[k]) < raggedTear*half*(0.6+noise.Gradient(own+2, u*4, 0.5, 0.5)) {
				continue
			}
			if k < count-1 && math.Abs(s-ends[k+1]) < raggedTear*half*(0.6+noise.Gradient(own+3, u*4, 0.5, 0.5)) {
				continue
			}
			dry := 0.85*smooth(0.35, 1, t) + 0.25*u*u
			streak := 0.5 + 0.5*noise.Gradient(seed+7, along*streakLength, side*u*bristles, 0.5)
			if streak < dry {
				continue
			}
			load := inkCover * (1 - 0.45*t) * (0.92 + 0.08*noise.Gradient(seed+9, along*3, side*u*5, 0.5))
			if touched != nil {
				touched(x, y)
			}
			under := sheet.RGBAAt(x, y)
			sheet.SetRGBA(x, y, color.RGBA{
				over(under.R, sumi.R, load), over(under.G, sumi.G, load),
				over(under.B, sumi.B, load), 255})
		}
	}
}

func over(under, ink uint8, cover float64) uint8 {
	return uint8(max(0, min(255, float64(under)*(1-cover)+float64(ink)*cover)))
}

// nearestOnPath is where on a path a point is nearest: the distance along
// the path, the distance from the path's line there, which side it is on,
// one or minus one, and how far past the path's last point it lies along
// the last step, nought if it does not.
func nearestOnPath(points [][2]float64, lengths []float64, p [2]float64) (float64, float64, float64, float64) {
	best, along, side, past := math.Inf(1), 0.0, 1.0, 0.0
	last := len(points) - 1
	for i := 1; i <= last; i++ {
		a, b := points[i-1], points[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		span := dx*dx + dy*dy
		raw := 0.0
		if span > 0 {
			raw = ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / span
		}
		share := max(0, min(1, raw))
		nx, ny := a[0]+dx*share, a[1]+dy*share
		d := math.Hypot(p[0]-nx, p[1]-ny)
		beyond := 0.0
		if i == last && raw > 1 {
			// measured across the last step's line, not to its end
			beyond = (raw - 1) * math.Sqrt(span)
			d = math.Abs(dx*(p[1]-a[1])-dy*(p[0]-a[0])) / math.Sqrt(span)
		}
		if d < best {
			best, along, past = d, lengths[i-1]+share*math.Sqrt(span), beyond
			side = 1
			if dx*(p[1]-a[1])-dy*(p[0]-a[0]) < 0 {
				side = -1
			}
		}
	}
	return along, best, side, past
}
