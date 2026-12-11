package finish

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/slayer-engine/slayer/job"
)

type plate struct {
	job.Plate
	pixels image.Image
}

// loadPlates validates fade ranges and decodes each PNG title plate.
func loadPlates(spec []job.Plate) ([]plate, error) {
	var plates []plate
	for _, p := range spec {
		a, b, c, d := p.Fade[0], p.Fade[1], p.Fade[2], p.Fade[3]
		if a < 0 || a >= b || b > c || c >= d {
			return nil, fmt.Errorf("finish: invalid plate fade %v for %s", p.Fade, p.File)
		}
		f, err := os.Open(p.File)
		if err != nil {
			return nil, err
		}
		pixels, err := png.Decode(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("finish: plate %s: %w", p.File, err)
		}
		plates = append(plates, plate{p, pixels})
	}
	return plates, nil
}

// draw composites the title plate onto dst at frame with its faded opacity.
func (p plate) draw(dst *image.RGBA, frame int) {
	a, b, c, d := p.Fade[0], p.Fade[1], p.Fade[2], p.Fade[3]
	if frame <= a || frame >= d {
		return
	}
	alpha := uint16(65535)
	if frame < b {
		alpha = opacity(frame-a, b-a)
	}
	if frame > c {
		alpha = opacity(d-frame, d-c)
	}
	src := p.pixels.Bounds()
	origin := dst.Bounds().Min.Add(image.Pt(p.X, p.Y))
	draw.DrawMask(dst, src.Sub(src.Min).Add(origin), p.pixels, src.Min, image.NewUniform(color.Alpha16{A: alpha}), image.Point{}, draw.Over)
}

// opacity scales part/whole into a 16-bit alpha value.
func opacity(part, whole int) uint16 {
	return uint16(65535*float64(part)/float64(whole) + 0.5)
}
