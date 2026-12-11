package hand

// A tool, kept as a test until it is a verb: sets plans of one picture side
// by side on white, one layer of each. PLANS lists the plan files and
// NAMES their labels, both separated by commas; RADIUS is the layer, the
// coarsest unless given; GRANULARITY, splabs per brush width, is 0.4
// unless given; CHART_OUT is the sheet. Each plan is a column, cropped
// alike: its strokes on top, the splabs they would lay below.

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestPlanCompare(t *testing.T) {
	list, out := os.Getenv("PLANS"), os.Getenv("CHART_OUT")
	if list == "" || out == "" {
		t.Skip("PLANS, NAMES and CHART_OUT name the plans, their labels and the chart")
	}
	names := strings.Split(os.Getenv("NAMES"), ",")
	granularity := 0.4
	if text := os.Getenv("GRANULARITY"); text != "" {
		g, err := strconv.ParseFloat(text, 64)
		if err != nil || !(g > 0) {
			t.Fatalf("GRANULARITY %q", text)
		}
		granularity = g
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
	rowH := panelH + sheetLabel
	sheet := image.NewRGBA(image.Rect(0, 0, panelW*len(plans), 2*rowH))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{255, 255, 255, 255}),
		image.Point{}, draw.Src)
	colour, black := chartColour(0), color.RGBA{20, 20, 20, 255}
	spacing := 2 * radius * chartZoom / granularity
	for column, strokes := range plans {
		left := column * panelW
		place := func(p [2]float64, top int) [2]float64 {
			return [2]float64{float64(left) + (p[0]-float64(box.Min.X)+.5)*chartZoom,
				float64(top) + (p[1]-float64(box.Min.Y)+.5)*chartZoom}
		}
		for _, s := range strokes {
			top, bottom := make([][2]float64, len(s.path)), make([][2]float64, len(s.path))
			for i, p := range s.path {
				top[i], bottom[i] = place(p, sheetLabel), place(p, rowH+sheetLabel)
			}
			drawStroke(sheet, top, spacing, colour, black)
			for _, centre := range splabCentres(bottom, spacing) {
				splab(sheet, centre, radius*chartZoom, colour)
			}
		}
		name := strconv.Itoa(column + 1)
		if column < len(names) && names[column] != "" {
			name = names[column]
		}
		writeChartLabel(sheet, name+", radius "+strconv.FormatFloat(radius, 'g', -1, 64)+
			" px, "+strconv.Itoa(len(strokes))+" strokes", left+8, 20)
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
