package hand

// A tool, kept as a test until it is a verb: draws a hand's plan as a
// chart on white, with no picture under it. PLAN is the plan file
// (SLAYER_PAINT_PLAN), CHART_OUT the sheet to write; GRANULARITY, splabs
// per brush width, is 0.7 unless given. The top row is the strokes, as
// the plan sheet draws them; the bottom row is the splabs they would lay,
// each a lit mound about as wide as its stroke's radius, centred one
// spacing apart along the path from its start, laid over those before.
// Each row
// has a panel a layer, coarse to fine, and one of every layer together.

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strconv"
	"testing"
)

const (
	chartZoom  = 5
	splabReach = 1.6 // of the stroke's radius
)

func TestPlanChart(t *testing.T) {
	planName, out := os.Getenv("PLAN"), os.Getenv("CHART_OUT")
	if planName == "" || out == "" {
		t.Skip("PLAN and CHART_OUT name the plan and the chart")
	}
	granularity := 0.7
	if text := os.Getenv("GRANULARITY"); text != "" {
		g, err := strconv.ParseFloat(text, 64)
		if err != nil || !(g > 0) {
			t.Fatalf("GRANULARITY %q", text)
		}
		granularity = g
	}
	reference, strokes := readPlan(t, planName)
	box := strokeBox(strokes, 1, image.Rectangle{Max: reference})
	radii := layerRadii(strokes)
	panelW, panelH := box.Dx()*chartZoom, box.Dy()*chartZoom
	rowH := panelH + sheetLabel
	sheet := image.NewRGBA(image.Rect(0, 0, panelW*(len(radii)+1), 2*rowH))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{255, 255, 255, 255}),
		image.Point{}, draw.Src)
	black := color.RGBA{20, 20, 20, 255}
	place := func(p [2]float64, left, top int) [2]float64 {
		return [2]float64{float64(left) + (p[0]-float64(box.Min.X)+.5)*chartZoom,
			float64(top) + (p[1]-float64(box.Min.Y)+.5)*chartZoom}
	}
	for panel := range len(radii) + 1 {
		left := panel * panelW
		count := 0
		for layer, radius := range radii {
			if panel < len(radii) && layer != panel {
				continue
			}
			colour := chartColour(layer)
			spacing := 2 * radius * chartZoom / granularity
			for _, s := range strokes {
				if s.radius != radius {
					continue
				}
				count++
				top, bottom := make([][2]float64, len(s.path)), make([][2]float64, len(s.path))
				for i, p := range s.path {
					top[i] = place(p, left, sheetLabel)
					bottom[i] = place(p, left, rowH+sheetLabel)
				}
				drawStroke(sheet, top, spacing, colour, black)
				for _, centre := range splabCentres(bottom, spacing) {
					splab(sheet, centre, radius*chartZoom, colour)
				}
			}
		}
		name := "every layer"
		if panel < len(radii) {
			name = "radius " + strconv.FormatFloat(radii[panel], 'g', -1, 64) + " px"
		}
		writeChartLabel(sheet, name+", "+strconv.Itoa(count)+" strokes", left+8, 20)
		writeChartLabel(sheet, name+", splabs at granularity "+
			strconv.FormatFloat(granularity, 'g', -1, 64), left+8, rowH+20)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, sheet); err != nil {
		t.Fatal(err)
	}
}

func chartColour(layer int) color.RGBA {
	return []color.RGBA{{196, 128, 16, 255}, {16, 128, 168, 255}, {196, 40, 136, 255}}[layer%3]
}

// splabCentres are the places along a path, one spacing apart from its
// start, where its splabs sit. A path of one point is one splab.
func splabCentres(points [][2]float64, spacing float64) [][2]float64 {
	centres := [][2]float64{points[0]}
	travelled, next := 0.0, spacing
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		length := math.Hypot(b[0]-a[0], b[1]-a[1])
		for next <= travelled+length {
			share := (next - travelled) / length
			centres = append(centres, [2]float64{a[0] + (b[0]-a[0])*share,
				a[1] + (b[1]-a[1])*share})
			next += spacing
		}
		travelled += length
	}
	return centres
}

// Splabs with body: a super-Gaussian mound, flat on top, whose shoulder
// steepens with hardness, lit from the upper left so its relief shows.
const (
	splabHardness = 0.6  // oil's default
	splabPower    = 2.0  // the Gaussian's power at hardness nought
	splabSteepen  = 6.0  // how much a full hardness adds to it
	splabWidth    = 0.75 // the mound's width, of the stroke's radius
	splabCover    = 1.25 // how soon the mound's cover is full
	splabHeight   = 0.5  // the mound's height, of its width
	splabAmbient  = 0.55 // the shade of a face turned from the light
	splabLit      = 0.6  // how much facing the light adds
)

// splabLight is the way to the light: up and to the left, and above.
var splabLight = func() [3]float64 {
	x, y, z := -0.6, -0.7, 0.9
	n := math.Sqrt(x*x + y*y + z*z)
	return [3]float64{x / n, y / n, z / n}
}()

// splab lays one splab of a radius at a centre over the sheet.
func splab(sheet *image.RGBA, centre [2]float64, radius float64, c color.RGBA) {
	sigma := splabWidth * radius
	power := splabPower + splabSteepen*splabHardness
	reach := splabReach * radius
	for y := centre[1] - reach; y <= centre[1]+reach; y++ {
		for x := centre[0] - reach; x <= centre[0]+reach; x++ {
			px, py := int(x), int(y)
			if !(image.Point{px, py}.In(sheet.Bounds())) {
				continue
			}
			dx, dy := x-centre[0], y-centre[1]
			d := math.Hypot(dx, dy)
			r := d / sigma
			h := math.Exp(-math.Pow(r, power))
			a := min(1, splabCover*h)
			if a < 1.0/255 {
				continue
			}
			normal := [3]float64{0, 0, 1}
			if d > 0 {
				slope := splabHeight * sigma * power * math.Pow(r, power-1) / sigma * h
				nx, ny := slope*dx/d, slope*dy/d
				n := math.Sqrt(nx*nx + ny*ny + 1)
				normal = [3]float64{nx / n, ny / n, 1 / n}
			}
			facing := normal[0]*splabLight[0] + normal[1]*splabLight[1] + normal[2]*splabLight[2]
			shade := splabAmbient + splabLit*max(0, facing)
			under := sheet.RGBAAt(px, py)
			sheet.SetRGBA(px, py, color.RGBA{
				blend(under.R, c.R, shade, a), blend(under.G, c.G, shade, a),
				blend(under.B, c.B, shade, a), 255})
		}
	}
}

// blend lays a channel of paint, shaded, over what is under it by a cover.
// A shade above one lightens the paint toward white.
func blend(under, paint uint8, shade, cover float64) uint8 {
	lit := float64(paint) * shade
	if shade > 1 {
		lit = float64(paint) + (255-float64(paint))*(shade-1)
	}
	return uint8(max(0, min(255, float64(under)*(1-cover)+lit*cover)))
}

func writeChartLabel(sheet *image.RGBA, text string, x, baseline int) {
	for dy := -14; dy <= 6; dy++ {
		for dx := -4; dx < 7*len(text)+4; dx++ {
			sheet.SetRGBA(x+dx, baseline+dy, color.RGBA{255, 255, 255, 255})
		}
	}
	writeLabelIn(sheet, text, x, baseline, color.RGBA{20, 20, 20, 255})
}
