package section

import (
	"context"
	"fmt"
	"image"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

const observationTileSide = 32

// FrameObservation describes the actual film and camera used for a staging
// observation. Screening applies only to straight camera rays. Set Straight
// only if the camera pose is fixed for this instant and every camera path
// before the observed payload stays straight in the stated coordinate frame.
type FrameObservation struct {
	Width, Height int
	Eye           maths.Subspace
	Sensor        film.Sensor
	Straight      bool
}

// EachTile visits each 32 by 32 pixel tile of the film, in rows, with the
// footprint scrooge judges a node by there: the cone of one pixel at the
// middle of the tile, from the eye. Tiles at the edge are the pixels that
// remain. The visitor owns any budget and any assembly of what it asks.
func (frame FrameObservation) EachTile(ctx context.Context,
	visit func(image.Rectangle, scrooge.Footprint) error) error {
	if frame.Width <= 0 || frame.Height <= 0 || visit == nil {
		return fmt.Errorf("observation staging requires a positive film size and a visitor")
	}
	for box := range rectangles(frame.Width, frame.Height, observationTileSide) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := visit(box, frame.pixelAt(box)); err != nil {
			return err
		}
	}
	return nil
}

// Sees reports whether the camera's rays through a tile can meet a box in
// the eye's own space. A false result proves they cannot. Without a
// straight camera every box may be met.
func (frame FrameObservation) Sees(tile image.Rectangle, bounds maths.Box) bool {
	if !frame.Straight {
		return true
	}
	return ballMeets(SightOf(frame.look, tile), bounds, maths.Local())
}

// pixelAt is the footprint of the pixel in the middle of a tile.
func (frame FrameObservation) pixelAt(tile image.Rectangle) scrooge.Footprint {
	x, y := middleOf(tile.Min.X, tile.Max.X), middleOf(tile.Min.Y, tile.Max.Y)
	here, next := frame.look(x, y), frame.look(x+nudge, y)
	return scrooge.Footprint{From: here.At, Spread: between(here.Dir, next.Dir)}
}

// look is the ray through a pixel, placed where the eye is. A missing
// sensor is a pinhole of sixty degrees.
func (frame FrameObservation) look(x, y int) maths.Ray {
	sensor := frame.Sensor
	if sensor == nil {
		sensor = film.Pinhole{}
	}
	local := sensor.Ray(x, y, frame.Width, frame.Height, maths.Band{})
	return maths.Ray{At: frame.Eye.Out(local.At), Dir: frame.Eye.Orientation.Out(local.Dir)}
}
