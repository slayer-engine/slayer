package set_test

import (
	"testing"
)

// bouncesOf is the bounces of the film of a set that read.
func bouncesOf(t *testing.T, now string) int {
	t.Helper()
	read, err := filmRead(t, now)
	if err != nil {
		t.Fatal(err)
	}
	film, has := read.Film()
	if !has {
		t.Fatal("the set has no film")
	}
	return film.Bounces()
}

// A film that says no bounces has none, so no picture is slower than it
// was unless its set asks; one that says some has what it says.
func TestAFilmsBouncesAreNoneUnlessItSaysSome(t *testing.T) {
	for _, each := range []struct {
		now  string
		want int
	}{{"    rays: 1\n", 0},
		{"    rays: 1\n    bounces: 0\n", 0},
		{"    rays: 1\n    bounces: 1\n", 1},
		{"    rays: 1\n    bounces: 2\n", 2}} {
		if got := bouncesOf(t, each.now); got != each.want {
			t.Errorf("with %q the film bounces %d times, want %d",
				each.now, got, each.want)
		}
	}
}

// Anti: a share of a bounce, and more bounces than the most, are
// refused, and not read as none.
func TestAFilmsBouncesAreWholeAndFew(t *testing.T) {
	for _, now := range []string{"    rays: 1\n    bounces: 1.5\n",
		"    rays: 1\n    bounces: 9\n"} {
		if _, err := filmRead(t, now); err == nil {
			t.Errorf("a film saying %q was read", now)
		}
	}
}
