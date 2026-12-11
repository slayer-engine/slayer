//go:build draw && darwin

package gpu

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/metal"
)

// exactDigests are the sha256 of the exact (software traversal) picture of
// crowd(40) and crowd(5) at 64 by 36, one ray a pixel, drawn by the
// tree at origin/rc-v0.1.3 (73623e49) BEFORE any restir code existed.
// They are recorded, not computed here: a change that makes the exact
// path draw anything else fails this test.
//
// The 40 was recorded again on 2026-12-07. A crowd of more than lampsEvery
// lamps is picked from by a tree since eb9145013 (the tracer's, 3c1013bf3),
// where before it was priced lamp by lamp, so its exact picture moved on
// purpose, at that commit and no other (bisected). Its mean is the
// tracer's, which is held where the two are compared: the gap between them
// halves as the rays a side double (TestPicksAmongLampsOfOneColourAgreeInTheMean).
// The 5 is the guard of what this test is for, that the exact path is
// untouched by restir: a crowd within lampsEvery has no tree, and its
// picture is still, byte for byte, the one the tree at 73623e49 drew
// before any restir code existed. Two runs agreed for the 40.
var exactDigests = map[int]string{
	5:  "b783762aec3c9062317d72cf1c0277dcfe3a6a3fb093ebbdb41360fb1f8862cc",
	40: "67536c3140ff5f3f4ae516bab3549b1e3d9bc47f024c2dd5ee99f4594d79bf10",
}

func TestExactPathIsByteIdenticalWithRestirPresent(t *testing.T) {
	for lamps, want := range exactDigests {
		world, eye := crowd(t, lamps)
		lens := film.Pinhole{Wide: 50 * maths.Degree}
		picture, err := Sampled(world, eye, lens, 0, 64, 36, 1)
		if errors.Is(err, metal.ErrNoDevice) {
			t.Skip("no gpu here")
		}
		if err != nil {
			t.Fatal(err)
		}
		got := digest(picture, 64, 36)
		t.Logf("lamps %d digest %s", lamps, got)
		if got != want {
			t.Errorf("exact picture of %d lamps changed: %s, want %s",
				lamps, got, want)
		}
	}
}
