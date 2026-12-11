package hand

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"strconv"
	"strings"
)

// planVariable names the file a hand writes its plan to when it is
// prepared, for drawing the strokes over the picture before any paint
// goes down. Unset, nothing is written.
const planVariable = "SLAYER_PAINT_PLAN"

// writePlan writes a plan in reference pixels. The first line is the
// reference's size, "reference W H". Each stroke follows, one a line, in
// draw order: its order from one, its layer's radius in reference
// pixels, and its path as the planner grew it, x,y points joined by
// semicolons, from where it started to where it stopped. No field holds a
// space.
func writePlan(w io.Writer, size image.Point, strokes []stroke) error {
	if _, err := fmt.Fprintf(w, "reference %d %d\n", size.X, size.Y); err != nil {
		return err
	}
	for order, one := range strokes {
		points := make([]string, len(one.pixels))
		for i, at := range one.pixels {
			points[i] = strconv.Itoa(at.X) + "," + strconv.Itoa(at.Y)
		}
		_, err := fmt.Fprintf(w, "%d radius=%g path=%s\n", order+1, one.drawn,
			strings.Join(points, ";"))
		if err != nil {
			return err
		}
	}
	return nil
}

// planTo writes a plan to the file name, replacing what was there.
func planTo(name string, size image.Point, strokes []stroke) (err error) {
	file, err := os.Create(name)
	if err != nil {
		return fmt.Errorf("hand: plan file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return writePlan(file, size, strokes)
}
