package trace

import (
	"testing"

	"github.com/slayer-engine/scrith/scene/shape"
)

// uncomparable is a shape whose value cannot be a map key.
type uncomparable struct {
	shape.Sphere
	tags []int
}

// TestUncomparableShapeIsNotKeyed checks that a shape that cannot be
// compared is cast as before, with castSolid's own answer, and is not
// cached. No cast type is uncomparable, so that answer is castSolid's
// refusal; the point is that nothing panics and nothing is kept.
func TestUncomparableShapeIsNotKeyed(t *testing.T) {
	odd := uncomparable{shape.Sphere{Radius: 1}, []int{1}}
	if _, ok := castKeyOf(odd, groveCell); ok {
		t.Fatal("an uncomparable shape was given a key")
	}
	if _, ok := castKeyOf(&odd, groveCell); !ok {
		t.Fatal("a pointer shape was refused a key")
	}
	w := &portalWorlds{}
	room, again := maxCastCells, maxCastCells
	_, want := castSolid(t.Context(), odd, groveCell, &room)
	_, got := w.solid(t.Context(), odd, groveCell, &again)
	if want == nil || got == nil || got.Error() != want.Error() || len(w.solids) != 0 || room != again {
		t.Fatalf("uncached cast %v, want %v; cached %d; room %d and %d", got, want, len(w.solids), room, again)
	}
}
