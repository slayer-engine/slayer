package set_test

import (
	"testing"
)

// meterMostOf is the meter's most of the film of a set that read.
func meterMostOf(t *testing.T, now string) float64 {
	t.Helper()
	read, err := filmRead(t, now)
	if err != nil {
		t.Fatal(err)
	}
	film, has := read.Film()
	if !has {
		t.Fatal("the set has no film")
	}
	return film.MeterMost()
}

// A film that says no meter has a most of nought, the meter's own, and
// one that says a most has the one it says.
func TestAFilmsMeterIsWhatItSays(t *testing.T) {
	for _, each := range []struct {
		now  string
		want float64
	}{{"    rays: 1\n", 0},
		{"    rays: 1\n    meter: {most: 2}\n", 2},
		{"    rays: 1\n    meter: {most: 16}\n", 16}} {
		if got := meterMostOf(t, each.now); got != each.want {
			t.Errorf("with %q the meter's most is %v, want %v", each.now,
				got, each.want)
		}
	}
}

// Anti: a most under one would have the meter darken a picture it was
// asked to brighten, and is refused, as is a word the meter does not
// know.
func TestAFilmsMeterRefusesAMostUnderOne(t *testing.T) {
	for _, now := range []string{"    rays: 1\n    meter: {most: 0.5}\n",
		"    rays: 1\n    meter: {least: 2}\n"} {
		if _, err := filmRead(t, now); err == nil {
			t.Errorf("a film whose meter says %q was read", now)
		}
	}
}
