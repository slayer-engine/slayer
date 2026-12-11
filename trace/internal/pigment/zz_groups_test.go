package pigment

// TEMPORARY, never committed: draws the colour groups of each picture as
// a bar. Each segment is one group (greys by lightness, then hue in 30°
// steps), as wide as its share of the picture, filled top to bottom with
// that group's own pixels from light to dark. GROUPS lists the pictures,
// GROUPS_OUT the PNG to write.

import (
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/janearc/libtheme-css/spaces/srgb"
)

type groupPixel struct {
	l float64
	c color.RGBA
}

const (
	thumbWidth = 360
	barWidth   = 1500
	rowHeight  = 340
	barHeight  = 200
	margin     = 24
)

func TestZZGroups(t *testing.T) {
	list, out := os.Getenv("GROUPS"), os.Getenv("GROUPS_OUT")
	if list == "" || out == "" {
		t.Skip("GROUPS and GROUPS_OUT not set")
	}
	paths := strings.Split(list, ",")
	sheet := image.NewRGBA(image.Rect(0, 0, 2*margin+thumbWidth+margin+barWidth,
		margin+len(paths)*(rowHeight+margin)))
	paper := color.RGBA{246, 244, 240, 255}
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
	for row, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		picture, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		top := margin + row*(rowHeight+margin)
		drawRow(sheet, picture, filepath.Base(path), top)
	}
	file, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, sheet); err != nil {
		t.Fatal(err)
	}
}

func drawRow(sheet *image.RGBA, picture image.Image, name string, top int) {
	bounds := picture.Bounds()
	thumbW, thumbH := thumbWidth, thumbWidth*bounds.Dy()/bounds.Dx()
	if room := rowHeight - 30; thumbH > room {
		thumbW, thumbH = room*bounds.Dx()/bounds.Dy(), room
	}
	thumb := image.Rect(margin, top+24, margin+thumbW, top+24+thumbH)
	draw.ApproxBiLinear.Scale(sheet, thumb, picture, bounds, draw.Src, nil)
	label(sheet, name, margin, top+16, 2)

	groups := make([][]groupPixel, 5+12)
	stride := max(1, bounds.Dx()*bounds.Dy()/1_000_000)
	index := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			index++
			if index%stride != 0 {
				continue
			}
			r16, g16, b16, _ := picture.At(x, y).RGBA()
			r, g, b := float64(r16)/65535, float64(g16)/65535, float64(b16)/65535
			lab := ok.FromSwatch(srgb.FromLight(srgb.ToLinear(r), srgb.ToLinear(g), srgb.ToLinear(b)))
			lch := lab.Polar()
			pixel := groupPixel{lch.L, color.RGBA{uint8(r16 >> 8), uint8(g16 >> 8), uint8(b16 >> 8), 255}}
			if lch.C < .02 {
				groups[min(4, int(lch.L*5))] = append(groups[min(4, int(lch.L*5))], pixel)
				continue
			}
			bin := 5 + int(lch.H/30)%12
			groups[bin] = append(groups[bin], pixel)
		}
	}
	total := 0
	for _, group := range groups {
		total += len(group)
	}
	left := 2*margin + thumbWidth
	barTop := top + 24
	ink := color.RGBA{40, 38, 36, 255}
	x := float64(left)
	labelled := 0
	for number, group := range groups {
		share := float64(len(group)) / float64(total)
		if share < .002 {
			continue
		}
		width := share * barWidth
		from, to := int(x), int(x+width)
		slices.SortFunc(group, func(a, b groupPixel) int {
			switch {
			case a.l > b.l:
				return -1
			case a.l < b.l:
				return 1
			}
			return 0
		})
		for y := 0; y < barHeight; y++ {
			c := group[y*len(group)/barHeight].c
			for column := from; column < max(from+1, to-1); column++ {
				sheet.SetRGBA(column, barTop+y, c)
			}
		}
		if width >= 20 {
			name := []string{"black", "dark", "grey", "pale", "white"}[min(number, 4)]
			if number >= 5 {
				name = []string{"rose", "coral", "sand", "olive", "green", "jade",
					"teal", "sky", "blue", "slate", "violet", "pink"}[number-5]
			}
			drop := 48 * (labelled % 2)
			label(sheet, name, from+2, barTop+barHeight+28+drop, 2)
			label(sheet, percent(share), from+2, barTop+barHeight+50+drop, 2)
			labelled++
		}
		x += width
	}
	_ = ink
}

func percent(share float64) string {
	tenths := int(share*1000 + .5)
	whole, part := tenths/10, tenths%10
	return itoa(whole) + "." + itoa(part) + "%"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for ; n > 0; n /= 10 {
		digits = string(rune('0'+n%10)) + digits
	}
	return digits
}

// label draws text at scale times basicfont's size, by drawing it small
// and scaling it up with nearest neighbour.
func label(sheet *image.RGBA, text string, x, baseline, scale int) {
	face := basicfont.Face7x13
	small := image.NewRGBA(image.Rect(0, 0, 7*len(text), 13))
	drawer := font.Drawer{Dst: small, Src: image.NewUniform(color.RGBA{40, 38, 36, 255}),
		Face: face, Dot: fixed.P(0, 10)}
	drawer.DrawString(text)
	at := image.Rect(x, baseline-13*scale, x+7*len(text)*scale, baseline)
	draw.NearestNeighbor.Scale(sheet, at, small, small.Bounds(), draw.Over, nil)
}
