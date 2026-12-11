package hand

// A tool, kept as a test until it is a verb: draws a hand's plan over its
// picture. PLAN is the plan file (SLAYER_PAINT_PLAN), PICTURE the drawn
// PNG, PLAN_OUT the sheet to write; GRANULARITY, splabs per brush width,
// is 0.7 unless given. Each layer is its own panel, cropped to the
// strokes and enlarged. A stroke is a dot where it starts, dashes along
// its path, a splab dot where each splab would go, and an arrowhead where
// it stops. A stroke of one point, a dab, is a ring.

import (
	"bufio"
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

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	sheetZoom    = 3
	sheetMargin  = 12
	sheetDash    = 7.0
	sheetGap     = 5.0
	sheetHead    = 9.0
	sheetLabel   = 30
	sheetDimming = 0.55
)

type planned struct {
	radius float64
	path   [][2]float64
}

func TestPlanSheet(t *testing.T) {
	planName, pictureName, out := os.Getenv("PLAN"), os.Getenv("PICTURE"), os.Getenv("PLAN_OUT")
	if planName == "" || pictureName == "" || out == "" {
		t.Skip("PLAN, PICTURE and PLAN_OUT name the plan, the picture and the sheet")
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
	file, err := os.Open(pictureName)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	scale := float64(picture.Bounds().Dx()) / float64(reference.X)
	box := strokeBox(strokes, scale, picture.Bounds())
	radii := layerRadii(strokes)
	panelW, panelH := box.Dx()*sheetZoom, box.Dy()*sheetZoom
	sheet := image.NewRGBA(image.Rect(0, 0, panelW*len(radii), panelH+sheetLabel))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{24, 24, 28, 255}), image.Point{}, draw.Src)
	for panel, radius := range radii {
		left := panel * panelW
		enlarge(sheet, picture, box, left, sheetLabel)
		count := 0
		for _, s := range strokes {
			if s.radius != radius {
				continue
			}
			count++
			points := make([][2]float64, len(s.path))
			for i, p := range s.path {
				points[i] = [2]float64{
					float64(left) + (p[0]*scale-float64(box.Min.X)+.5)*sheetZoom,
					float64(sheetLabel) + (p[1]*scale-float64(box.Min.Y)+.5)*sheetZoom,
				}
			}
			spacing := 2 * radius * scale * sheetZoom / granularity
			drawStroke(sheet, points, spacing, layerColour(panel),
				color.RGBA{255, 255, 255, 255})
		}
		writeLabel(sheet, "radius "+strconv.FormatFloat(radius, 'g', -1, 64)+
			" px, "+strconv.Itoa(count)+" strokes", left+8, 20)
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

func readPlan(t *testing.T, name string) (image.Point, []planned) {
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	var reference image.Point
	var strokes []planned
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 3 && fields[0] == "reference" {
			reference.X, _ = strconv.Atoi(fields[1])
			reference.Y, _ = strconv.Atoi(fields[2])
			continue
		}
		var s planned
		for _, field := range fields[1:] {
			key, value, _ := strings.Cut(field, "=")
			switch key {
			case "radius":
				s.radius, _ = strconv.ParseFloat(value, 64)
			case "path":
				for _, point := range strings.Split(value, ";") {
					xs, ys, _ := strings.Cut(point, ",")
					x, _ := strconv.Atoi(xs)
					y, _ := strconv.Atoi(ys)
					s.path = append(s.path, [2]float64{float64(x), float64(y)})
				}
			}
		}
		strokes = append(strokes, s)
	}
	if err := scanner.Err(); err != nil || reference.X == 0 {
		t.Fatalf("plan %s: %v, reference %v", name, err, reference)
	}
	return reference, strokes
}

func strokeBox(strokes []planned, scale float64, bounds image.Rectangle) image.Rectangle {
	box := image.Rectangle{Min: bounds.Max, Max: bounds.Min}
	for _, s := range strokes {
		for _, p := range s.path {
			x, y := int(p[0]*scale), int(p[1]*scale)
			box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
			box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
		}
	}
	return box.Inset(-sheetMargin).Intersect(bounds)
}

func layerRadii(strokes []planned) []float64 {
	var radii []float64
	for _, s := range strokes {
		if !slices.Contains(radii, s.radius) {
			radii = append(radii, s.radius)
		}
	}
	slices.SortFunc(radii, func(a, b float64) int { return cmp.Compare(b, a) })
	return radii
}

func layerColour(panel int) color.RGBA {
	return []color.RGBA{{255, 214, 70, 255}, {90, 225, 255, 255}, {255, 110, 210, 255}}[panel%3]
}

// enlarge puts the box of the picture, dimmed and enlarged by sheetZoom,
// at left, top of the sheet.
func enlarge(sheet *image.RGBA, picture image.Image, box image.Rectangle, left, top int) {
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			r, g, b, _ := picture.At(x, y).RGBA()
			c := color.RGBA{uint8(float64(r>>8) * sheetDimming), uint8(float64(g>>8) * sheetDimming),
				uint8(float64(b>>8) * sheetDimming), 255}
			for dy := range sheetZoom {
				for dx := range sheetZoom {
					sheet.SetRGBA(left+(x-box.Min.X)*sheetZoom+dx, top+(y-box.Min.Y)*sheetZoom+dy, c)
				}
			}
		}
	}
}

func drawStroke(sheet *image.RGBA, points [][2]float64, spacing float64, c, start color.RGBA) {
	if len(points) == 1 {
		dabRing(sheet, points[0], 5, c)
		return
	}
	disc(sheet, points[0], 3.5, start)
	travelled, nextSplab := 0.0, 0.0
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		length := math.Hypot(b[0]-a[0], b[1]-a[1])
		for step := 0.0; step < length; step += .5 {
			at := travelled + step
			p := [2]float64{a[0] + (b[0]-a[0])*step/length, a[1] + (b[1]-a[1])*step/length}
			if math.Mod(at, sheetDash+sheetGap) < sheetDash {
				dot(sheet, p, c)
			}
			if at >= nextSplab {
				if at > 0 {
					disc(sheet, p, 2.5, c)
				}
				nextSplab += spacing
			}
		}
		travelled += length
	}
	end, before := points[len(points)-1], points[len(points)-2]
	heading := math.Atan2(end[1]-before[1], end[0]-before[0])
	for _, side := range []float64{-1, 1} {
		turn := heading + math.Pi - side*math.Pi/6
		tip := [2]float64{end[0] + sheetHead*math.Cos(turn), end[1] + sheetHead*math.Sin(turn)}
		line(sheet, end, tip, c)
	}
}

func dot(sheet *image.RGBA, p [2]float64, c color.RGBA) {
	sheet.SetRGBA(int(p[0]), int(p[1]), c)
	sheet.SetRGBA(int(p[0])+1, int(p[1]), c)
	sheet.SetRGBA(int(p[0]), int(p[1])+1, c)
}

func line(sheet *image.RGBA, a, b [2]float64, c color.RGBA) {
	length := math.Hypot(b[0]-a[0], b[1]-a[1])
	for step := 0.0; step <= length; step += .5 {
		dot(sheet, [2]float64{a[0] + (b[0]-a[0])*step/length, a[1] + (b[1]-a[1])*step/length}, c)
	}
}

func disc(sheet *image.RGBA, p [2]float64, r float64, c color.RGBA) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				sheet.SetRGBA(int(p[0]+x), int(p[1]+y), c)
			}
		}
	}
}

func dabRing(sheet *image.RGBA, p [2]float64, r float64, c color.RGBA) {
	for a := 0.0; a < 2*math.Pi; a += .05 {
		sheet.SetRGBA(int(p[0]+r*math.Cos(a)), int(p[1]+r*math.Sin(a)), c)
	}
}

func writeLabel(sheet *image.RGBA, text string, x, baseline int) {
	writeLabelIn(sheet, text, x, baseline, color.RGBA{235, 235, 235, 255})
}

func writeLabelIn(sheet *image.RGBA, text string, x, baseline int, c color.RGBA) {
	d := font.Drawer{Dst: sheet, Src: image.NewUniform(c),
		Face: basicfont.Face7x13, Dot: fixed.P(x, baseline)}
	d.DrawString(text)
}
