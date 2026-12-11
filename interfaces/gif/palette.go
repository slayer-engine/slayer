package gif

import (
	"image"
	"image/color"
	"slices"
)

const paletteSize = 256

type colourBin struct {
	sums  [3]uint64
	count uint32
	index uint8
}

type colourSample struct {
	value [3]uint8
	count uint32
}

// quantizer groups nearby RGBs before fitting a palette to the frame.
// Each populated bin keeps its actual mean, including flat backgrounds.
type quantizer struct {
	bins    [1 << 15]colourBin
	samples []colourSample
}

// colourKey maps three eight-bit channels to a fifteen-bit histogram bin.
func colourKey(r, g, b uint8) int {
	return int(r>>3)<<10 | int(g>>3)<<5 | int(b>>3)
}

// draw builds the frame palette and quantizes the source image into it.
func (q *quantizer) draw(dst *image.Paletted, src *image.RGBA) {
	clear(q.bins[:])
	width, height := src.Rect.Dx(), src.Rect.Dy()
	for y := range height {
		start := y * src.Stride
		row := src.Pix[start : start+4*width]
		for x := range width {
			r, g, b := row[4*x], row[4*x+1], row[4*x+2]
			bin := &q.bins[colourKey(r, g, b)]
			bin.count++
			bin.sums[0] += uint64(r)
			bin.sums[1] += uint64(g)
			bin.sums[2] += uint64(b)
		}
	}
	q.samples = q.samples[:0]
	for _, bin := range &q.bins {
		if bin.count != 0 {
			q.samples = append(q.samples, colourSample{meanRGB(bin.sums, uint64(bin.count)), bin.count})
		}
	}
	dst.Palette = framePalette(q.samples)
	for i, bin := range &q.bins {
		if bin.count != 0 {
			rgb := meanRGB(bin.sums, uint64(bin.count))
			q.bins[i].index = uint8(dst.Palette.Index(color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}))
		}
	}
	for y := range height {
		start := y * src.Stride
		row := src.Pix[start : start+4*width]
		for x := range width {
			key := colourKey(row[4*x], row[4*x+1], row[4*x+2])
			dst.Pix[y*dst.Stride+x] = q.bins[key].index
		}
	}
}

// meanRGB rounds the sample-weighted mean of each colour channel.
func meanRGB(sums [3]uint64, count uint64) [3]uint8 {
	return [3]uint8{
		uint8((sums[0] + count/2) / count),
		uint8((sums[1] + count/2) / count),
		uint8((sums[2] + count/2) / count),
	}
}

type colourBox struct {
	samples []colourSample
	count   uint64
	channel int
	score   uint64
}

// boxOf measures the RGB range of the given histogram samples.
func boxOf(samples []colourSample) colourBox {
	low, high := [3]uint8{255, 255, 255}, [3]uint8{}
	box := colourBox{samples: samples}
	for _, sample := range samples {
		box.count += uint64(sample.count)
		for channel, value := range sample.value {
			low[channel], high[channel] = min(low[channel], value), max(high[channel], value)
		}
	}
	for channel, value := range high {
		span := uint64(value - low[channel])
		if score := span * span * box.count; score > box.score {
			box.channel, box.score = channel, score
		}
	}
	return box
}

// framePalette splits the box with the greatest weighted colour range
// at its population median. No dithering is needed on a flat region.
func framePalette(samples []colourSample) color.Palette {
	boxes := make([]colourBox, 1, paletteSize)
	boxes[0] = boxOf(samples)
	for len(boxes) < paletteSize {
		pick := 0
		for index := 1; index < len(boxes); index++ {
			if boxes[index].score > boxes[pick].score {
				pick = index
			}
		}
		box := boxes[pick]
		if box.score == 0 {
			break
		}
		slices.SortStableFunc(box.samples, func(a, b colourSample) int {
			return int(a.value[box.channel]) - int(b.value[box.channel])
		})
		split := 1
		for count := uint64(box.samples[0].count); split < len(box.samples)-1 && 2*count < box.count; split++ {
			count += uint64(box.samples[split].count)
		}
		boxes[pick] = boxOf(box.samples[:split])
		boxes = append(boxes, boxOf(box.samples[split:]))
	}
	palette := make(color.Palette, 0, len(boxes))
	for _, box := range boxes {
		var sums [3]uint64
		for _, sample := range box.samples {
			for channel, value := range sample.value {
				sums[channel] += uint64(value) * uint64(sample.count)
			}
		}
		rgb := meanRGB(sums, box.count)
		palette = append(palette, color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255})
	}
	return palette
}
