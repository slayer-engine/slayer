// This file packs a sea with no edge for the kernel: a field row whose
// bands the kernel sums at every point of the plane, as arid.Sea does.

package gpu

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/maths"
)

// seaBandsMost is how many bands a sea's row has room for: their sides
// are one row member of four numbers.
const seaBandsMost = 4

// seaGrids is how many grids a band keeps among the row's heights, in the
// order trace.metal's sea_heights to sea_stretch_yy name them: its heights,
// its slopes east and north, how far its water is carried east and north,
// and the carrying's stretch (xx, xy and yy).
const seaGrids = 8

// sea appends a sea with no edge as a field row the kernel tells from a
// height field by its bands: its placement, each band's heights, its slopes
// east and north, and how its water is carried (the push east and north and
// the stretch's three) after whatever is packed already, and the slab, step
// bound and tolerances arid.Sea.Hit searches by.
//
// The row's fourth number in `sea` is one when scrooge is asked for, and
// the kernel then takes the sea as its mean plane from where a pixel is as
// wide as the sea is tall; nought, it searches the whole way.
//
// It refuses a sea whose bands the row cannot hold or whose grids differ in
// size.
func (encoded *scene) sea(packed arid.SeaPacked, space maths.Subspace,
	material int, clear bool) error {
	if err := seaRefused(packed.Bands); err != nil {
		return err
	}
	first := len(encoded.heights.bytes) / wordBytes
	sides := make([]float64, 0, seaBandsMost)
	for _, band := range packed.Bands {
		// the band's eight grids, in the order the kernel's sea_heights to
		// sea_stretch_yy name them: its heights and its two slopes, and how
		// far its water is carried east and north and the carrying's three
		// gradients, which a band that says nothing of its carrying lacks
		// and is given as none
		cells := band.N * band.N
		for _, numbers := range seaGridsOf(band) {
			if len(numbers) != cells {
				numbers = make([]float64, cells)
			}
			encoded.heights.grid(numbers)
		}
		sides = append(sides, band.Extent)
	}
	given := placedAt(space)
	given["data"] = wholes(first, packed.Bands[0].N, material, flag(clear))
	given["size"] = []float64{0, -packed.Reach, packed.Reach,
		packed.Steepest}
	given["normal"] = wholes(0, 0, 0)
	given["sides"] = sides
	given["sea"] = []float64{packed.Touch, float64(packed.MostSteps),
		float64(len(packed.Bands)), float64(flag(encoded.scrooge))}
	given["slopes"] = packed.Slopes
	given["shown"] = []float64{packed.ShownWhole, packed.ShownNone}
	encoded.fields.row(fieldStruct, given)
	encoded.counts.fields++
	return nil
}

// seaRefused is why the kernel cannot hold a sea's bands, or nothing: none,
// more than its row has room for, or grids of different sizes, since the
// row carries one grid size for all.
func seaRefused(bands []*oceantex.Field) error {
	if len(bands) == 0 || len(bands) > seaBandsMost {
		return unsupported{fmt.Sprintf("a sea of %d bands; the kernel "+
			"holds one to %d", len(bands), seaBandsMost)}
	}
	for _, band := range bands {
		if band.N != bands[0].N {
			return unsupported{"a sea whose bands' grids differ in size"}
		}
	}
	return nil
}

// grid appends a grid of numbers as floats.
func (buffer *packer) grid(numbers []float64) {
	for _, number := range numbers {
		buffer.word(math.Float32bits(float32(number)))
	}
}

// seaGridsOf is a band's grids in the order the kernel reads them (seaGrids
// of them).
func seaGridsOf(band *oceantex.Field) [seaGrids][]float64 {
	return [seaGrids][]float64{band.Height, band.SlopeX, band.SlopeY,
		band.PushX, band.PushY, band.StretchXX, band.StretchXY, band.StretchYY}
}
