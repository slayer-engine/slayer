package hand

import (
	"fmt"
	"io"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// writeStrokes writes the stroke list of a proof, one stroke a line, in
// draw order. A line is the stroke's order from one, its surface, its
// pigment, its radius and scale, its opacity, its seed in hexadecimal,
// and its path of object-local points, each as x,y,z. The fields are
// separated by a space, and no field holds one. The proof test calls it;
// nothing else does.
func writeStrokes(w io.Writer, strokes []stroke) error {
	for order, one := range strokes {
		_, err := fmt.Fprintf(w, "%d surface=%d pigment=%s radius=%g "+
			"scale=%g opacity=%g seed=%x path=%s\n", order+1, one.surface,
			pigmentName(one.mix), one.radius, one.scale, one.opacity,
			one.seed, pathText(one.path))
		if err != nil {
			return err
		}
	}
	return nil
}

// pigmentName is the name of a mix's pigments, joined by a plus sign
// where it has more than one, so a name holds no space.
func pigmentName(mix pigment.Mix) string {
	names := make([]string, len(mix.Parts))
	for i, part := range mix.Parts {
		names[i] = strings.ReplaceAll(part.Name, " ", "-")
	}
	return strings.Join(names, "+")
}

// pathText is a path as its points, x,y,z, separated by a semicolon.
func pathText(path []maths.Vec) string {
	points := make([]string, len(path))
	for i, point := range path {
		points[i] = fmt.Sprintf("%g,%g,%g", point.X, point.Y, point.Z)
	}
	return strings.Join(points, ";")
}
