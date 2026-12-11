package session

import (
	"image"
	"image/color"
	"math"

	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/trace/extant"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/screen"
)

// sextantCellWidth and sextantCellHeight are a sextant cell on the lens, in
// output pixels: a terminal's character cell, as the seawall studies of
// 2026-12-06 drew it, so the runes read as runes.
const sextantCellWidth, sextantCellHeight = 10, 17

// styleSextants draws, over a traced frame, every part of the lens that
// asks for sextants: the whole frame when the film's screen does, and each
// lens region whose screen does. It is the stylizing interface drawn by
// composition (doc/painting-review/brief.md): each character cell's light
// is gathered into its six squares, trace/screen chooses which squares are
// the rune's, and the cell is drawn as that rune in two colours.
func styleSextants(pic *frame.Frame, paint trace.Paint) {
	whole := image.Rect(0, 0, pic.W, pic.H)
	if sextantScreen(paint.Screen) {
		styleArea(pic, whole)
	}
	for _, region := range paint.Regions {
		if sextantScreen(region.Start.Screen) {
			styleArea(pic, image.Rect(
				int(math.Round(region.Min.U*float64(pic.W))), int(math.Round(region.Min.V*float64(pic.H))),
				int(math.Round(region.Max.U*float64(pic.W))), int(math.Round(region.Max.V*float64(pic.H)))).Intersect(whole))
		}
	}
}

// sextantScreen reports whether a screen lays sextants.
func sextantScreen(spec *trace.ScreenSpec) bool {
	return spec != nil && spec.View == extant.Sextants
}

// styleArea draws an area of a frame as sextant cells from its top left;
// cells at its right and bottom edges are cut by the area.
func styleArea(pic *frame.Frame, area image.Rectangle) {
	for top := area.Min.Y; top < area.Max.Y; top += sextantCellHeight {
		for left := area.Min.X; left < area.Max.X; left += sextantCellWidth {
			styleCell(pic, image.Rect(left, top, left+sextantCellWidth, top+sextantCellHeight).Intersect(area))
		}
	}
}

// squaresOf is a cell's six squares, two across and three down, in the
// order trace/screen numbers them. A square may be empty where the cell is
// cut.
func squaresOf(cell image.Rectangle) [6]image.Rectangle {
	var out [6]image.Rectangle
	x := [3]int{cell.Min.X, cell.Min.X + sextantCellWidth/2, cell.Min.X + sextantCellWidth}
	y := [4]int{cell.Min.Y}
	for row := 1; row <= 3; row++ {
		y[row] = cell.Min.Y + int(math.Round(float64(row*sextantCellHeight)/3))
	}
	for i := range out {
		column, row := i%2, i/2
		out[i] = image.Rect(x[column], y[row], x[column+1], y[row+1]).Intersect(cell)
	}
	return out
}

// styleCell draws one cell as its rune. Each square's light is the mean of
// its pixels. trace/screen chooses the rune from the squares' display
// colours; the rune's squares then take the mean light of the squares it
// fills, and the rest the mean of the others, so no light is clipped.
func styleCell(pic *frame.Frame, cell image.Rectangle) {
	squares := squaresOf(cell)
	var light [6][3]float64
	shown := image.NewRGBA(image.Rect(0, 0, 2, 3))
	for i, square := range squares {
		if square.Empty() {
			continue
		}
		n := 0.0
		for y := square.Min.Y; y < square.Max.Y; y++ {
			for x := square.Min.X; x < square.Max.X; x++ {
				p := pic.At(x, y)
				light[i][0] += float64(p.R)
				light[i][1] += float64(p.G)
				light[i][2] += float64(p.B)
				n++
			}
		}
		for c := range light[i] {
			light[i][c] /= n
		}
		shown.SetRGBA(i%2, i/2, color.RGBA{byteOf(light[i][0]), byteOf(light[i][1]), byteOf(light[i][2]), 255})
	}
	pattern := screen.Chop(shown).At(0, 0).Pattern
	var sums [2][3]float64
	var counts [2]float64
	for i, square := range squares {
		if square.Empty() {
			continue
		}
		side := int(pattern >> i & 1)
		for c := range light[i] {
			sums[side][c] += light[i][c]
		}
		counts[side]++
	}
	for i, square := range squares {
		side := int(pattern >> i & 1)
		mean := sums[side]
		for c := range mean {
			mean[c] /= counts[side]
		}
		for y := square.Min.Y; y < square.Max.Y; y++ {
			for x := square.Min.X; x < square.Max.X; x++ {
				p := pic.At(x, y)
				p.R, p.G, p.B = float32(mean[0]), float32(mean[1]), float32(mean[2])
				pic.Set(x, y, p)
			}
		}
	}
}

// byteOf is linear light as a display byte, for choosing a rune; light
// above white is shown as white.
func byteOf(linear float64) uint8 {
	return uint8(math.Round(255 * max(0, min(1, srgb.FromLinear(linear)))))
}
