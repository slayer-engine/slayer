package trace

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAtMostOneHoldsAReflectanceToOne holds a channel over one to one,
// as the hands' background, so a film over a too-bright texture is white.
func TestAtMostOneHoldsAReflectanceToOne(t *testing.T) {
	if got := atMostOne(maths.RGB(1.26, 1.3, 1.43)); got != maths.Grey(1) {
		t.Fatalf("got %v, want white", got)
	}
}

// TestAtMostOneLeavesTheRestAlone is the anti-test: a channel at or under
// one is as it was, and a negative one too, so the paint still refuses it.
func TestAtMostOneLeavesTheRestAlone(t *testing.T) {
	for _, c := range []maths.Light{maths.RGB(.2, .5, 1), maths.Grey(0), maths.RGB(-.1, .3, .4)} {
		if got := atMostOne(c); got != c {
			t.Fatalf("%v became %v", c, got)
		}
	}
}
