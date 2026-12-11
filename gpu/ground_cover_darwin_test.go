package gpu

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

func TestGroundCoverPaintUsesTheStagedNormal(t *testing.T) {
	level, steep := maths.Grey(0.7), maths.Grey(0.1)
	cover := texture.NewCover(level, 0).Over(steep,
		texture.NewRange(math.Inf(-1), math.Inf(1), 0),
		texture.NewRange(0.6, math.Inf(1), 0.1))
	finish := finishing{paints: []painting{{paint: cover}}}
	record := []float32{0, 0, 0, 0, 1, 1, 1, 1, 0, 1, 0}
	if got := finish.painted(record); got != level {
		t.Fatalf("flat ground paint = %v, want %v", got, level)
	}
	record[8], record[9] = 1, 0
	if got := finish.painted(record); got != steep {
		t.Fatalf("steep ground paint = %v, want %v", got, steep)
	}
}
