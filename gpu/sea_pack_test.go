//go:build darwin

package gpu

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// tradeSea is a 7 m/s sea, fully developed and deep, running north: the
// fixture of arid's own sea tests.
var tradeSea = oceantex.Sea{Wind: 7, Fetch: 500000, Depth: 0, Toward: 1.5708}

// tradeSeed is the seed the trade sea's bands are made from. Chosen.
const tradeSeed = 7

// seaRowMember is where the `sea` member starts in a field row: after the
// eight members before it, sixteen bytes each.
const seaRowMember = 8 * 16

// sidesRowMember is where the `sides` member starts in a field row.
const sidesRowMember = 7 * 16

// float32Step is the gap between one and the next float32, as a share:
// how far a number may move when it is packed as a float. Defined by the
// format, 2 to the minus 23.
const float32Step = 1.1920929e-7

// newTradeSea is the trade sea at time nought.
func newTradeSea(t *testing.T) *arid.Sea {
	t.Helper()
	sea, err := arid.NewSea(tradeSea, 0, tradeSeed)
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// rowFloat is the float at a byte offset of a packed buffer.
func rowFloat(bytes []byte, at int) float64 {
	bits := binary.LittleEndian.Uint32(bytes[at:])
	return float64(math.Float32frombits(bits))
}

// A sea with no edge packs as one field row, its bands' eight grids each
// in the heights (heights, slopes, push and stretch), its bands' sides and
// its search's numbers in the row. The push and the stretch are what the
// kernel reads each shorter band where the longer bands' water came from
// by, and what it brings each band's slope back through, so each is held to
// the band's own, sample for sample, and not to zeros.
func TestASeaPacksItsBandsForMetal(t *testing.T) {
	sea := newTradeSea(t)
	packed := sea.Pack()
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: sea, Material: &thing.Material{Name: "sea"}})
	encoded, err := encode(world, maths.Local(), film.Pinhole{}, 0, 1, 1)
	if err != nil {
		t.Fatalf("encoded a sea: %v", err)
	}
	if got := len(encoded.fields.bytes); got != fieldStruct.size() {
		t.Fatalf("field rows are %d bytes, want one row of %d", got,
			fieldStruct.size())
	}
	words, carried := 0, false
	for index, band := range packed.Bands {
		cells := band.N * band.N
		first := words
		words += seaGrids * cells
		side := rowFloat(encoded.fields.bytes, sidesRowMember+4*index)
		if side != band.Extent {
			t.Errorf("band %d packed a side of %g, its side is %g", index,
				side, band.Extent)
		}
		for grid, numbers := range seaGridsOf(band) {
			if len(numbers) != cells {
				t.Fatalf("band %d grid %d has %d numbers, want %d", index,
					grid, len(numbers), cells)
			}
			for _, cell := range []int{0, cells / 3, cells / 2, cells - 1} {
				got := rowFloat(encoded.heights.bytes,
					wordBytes*(first+grid*cells+cell))
				if want := float64(float32(numbers[cell])); got != want {
					t.Errorf("band %d grid %d sample %d packed %g, want %g",
						index, grid, cell, got, want)
				}
				carried = carried || (grid >= 3 && numbers[cell] != 0)
			}
		}
	}
	if !carried {
		t.Error("the trade sea's bands carry nothing at the samples held, " +
			"so the push and stretch are not tested")
	}
	if got := len(encoded.heights.bytes) / wordBytes; got != words {
		t.Errorf("packed %d words of bands, want %d", got, words)
	}
	bands := rowFloat(encoded.fields.bytes, seaRowMember+8)
	if bands != float64(len(packed.Bands)) {
		t.Errorf("the row says %g bands, the sea has %d", bands,
			len(packed.Bands))
	}
}

// Anti-test: a height field's row says no bands, so the kernel never takes
// a height field for a sea.
func TestAHeightFieldPacksNoBands(t *testing.T) {
	field, err := shape.NewHeightField(
		[]float64{0, 0, 0, 0, 1, 0, 0, 0, 0}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: field, Material: &thing.Material{Name: "sea"}})
	encoded, err := encode(world, maths.Local(), film.Pinhole{}, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if bands := rowFloat(encoded.fields.bytes, seaRowMember+8); bands != 0 {
		t.Errorf("a height field's row says %g bands, want none", bands)
	}
}

// Anti-test: bands the row cannot hold are refused by name, not packed
// wrong: none, more than the row has room for, or grids of two sizes.
func TestASeaWhoseBandsTheRowCannotHoldIsRefused(t *testing.T) {
	small := &oceantex.Field{N: 2, Extent: 1}
	large := &oceantex.Field{N: 4, Extent: 1}
	for name, bands := range map[string][]*oceantex.Field{
		"no bands":   nil,
		"five bands": {small, small, small, small, small},
		"two sizes":  {small, large},
	} {
		var refused unsupported
		if err := seaRefused(bands); !errors.As(err, &refused) {
			t.Errorf("%s: refused with %v, want the kernel's refusal",
				name, err)
		}
	}
}

// A material's slope variance reaches its row, for Beckmann's lobe.
func TestASlopeVariancePacksForBeckmannsLobe(t *testing.T) {
	const variance = 0.0213 // a mean-square slope; any above nought
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: newTradeSea(t), Material: &thing.Material{
		Name: "sea", Gloss: 1, Index: 1.333, SlopeVariance: variance}})
	encoded, err := encode(world, maths.Local(), film.Pinhole{}, 0, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	glint := fieldOffset(materialStruct, "glint")
	got := rowFloat(encoded.materials.bytes, glint)
	if math.Abs(got-variance) > variance*float32Step {
		t.Errorf("packed a slope variance of %g, want %g", got, variance)
	}
}
