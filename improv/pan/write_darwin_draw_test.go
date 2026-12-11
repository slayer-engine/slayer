//go:build draw && darwin && cgo

package pan

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/interfaces/movie"
)

// the film is written at its size, rate and count, with the sound.
func TestWriteMakesTheFilm(t *testing.T) {
	cut, err := scripted(t, twoShots, "")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "cut.mp4")
	if err := cut.Write(context.Background(), path, io.Discard); err != nil {
		t.Fatal(err)
	}
	facts, err := movie.Probe(path)
	if err != nil {
		t.Fatal(err)
	}
	if facts.Width() != filmWidth || facts.Frames() != cut.Frames() ||
		int(facts.Rate()) != testRate || facts.AudioCodec() == "" {
		t.Errorf("the film is %dx%d, %d frames at %v, sound %q",
			facts.Width(), facts.Height(), facts.Frames(), facts.Rate(),
			facts.AudioCodec())
	}
}

// the anti-test: a cancelled context leaves no film.
func TestWriteCancelledLeavesNothing(t *testing.T) {
	cut, err := scripted(t, twoShots, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path := filepath.Join(t.TempDir(), "cut.mp4")
	if err := cut.Write(ctx, path, io.Discard); err == nil {
		t.Error("a cancelled film was written")
	}
	if _, err := movie.Probe(path); err == nil {
		t.Error("a cancelled film left a file")
	}
}

// counting is a Pacer that counts the units it begins and ends, and
// refuses a unit once it has begun as many as after, when fail is set.
type counting struct {
	began, idled, after int
	fail                error
}

// Begin counts a unit, or refuses it.
func (pace *counting) Begin() error {
	if pace.fail != nil && pace.began >= pace.after {
		return pace.fail
	}
	pace.began++
	return nil
}

// Idle counts a unit ended.
func (pace *counting) Idle(context.Context) error {
	pace.idled++
	return nil
}

// reading a script is paced too: the tune is a unit and so is each
// still, and a pacer that refuses the tune stops the reading with its
// error.
func TestReadingIsPacedByTheTuneAndEachStill(t *testing.T) {
	pace := &counting{}
	if _, err := scriptedUnder(t, pace, twoShots, ""); err != nil {
		t.Fatal(err)
	}
	const tuneAndTwoStills = 3
	if pace.began != tuneAndTwoStills || pace.idled != tuneAndTwoStills {
		t.Errorf("%d units begun, %d idled, of %d", pace.began, pace.idled,
			tuneAndTwoStills)
	}
	refused := errors.New("no more")
	_, err := scriptedUnder(t, &counting{fail: refused}, twoShots, "")
	if !errors.Is(err, refused) {
		t.Errorf("reading ended with %v, not the pacer's", err)
	}
}

// openingAndClosing is the two units a film has beside its frames.
const openingAndClosing = 2

// every frame is a unit: each is begun and idled for, once, and the film
// is the one Write makes.
func TestEveryFrameIsAPacedUnit(t *testing.T) {
	cut, err := scripted(t, twoShots, "")
	if err != nil {
		t.Fatal(err)
	}
	pace := &counting{}
	path := filepath.Join(t.TempDir(), "cut.mp4")
	if err := cut.WritePaced(context.Background(), pace, path,
		io.Discard); err != nil {
		t.Fatal(err)
	}
	units := cut.Frames() + openingAndClosing
	if pace.began != units || pace.idled != units {
		t.Errorf("%d units begun and %d idled for %d frames and the "+
			"opening and closing", pace.began, pace.idled, cut.Frames())
	}
	if facts, err := movie.Probe(path); err != nil ||
		facts.Frames() != cut.Frames() {
		t.Errorf("the paced film is %v: %v", facts, err)
	}
}

// the anti-test: a pacer that refuses a frame ends the film with its
// error and leaves no file.
func TestAPacerThatRefusesThrowsTheFilmAway(t *testing.T) {
	cut, err := scripted(t, twoShots, "")
	if err != nil {
		t.Fatal(err)
	}
	refused := errors.New("no more")
	pace := &counting{after: 2, fail: refused}
	path := filepath.Join(t.TempDir(), "cut.mp4")
	err = cut.WritePaced(context.Background(), pace, path, io.Discard)
	if !errors.Is(err, refused) {
		t.Errorf("the film ended with %v, not the pacer's", err)
	}
	if _, err := movie.Probe(path); err == nil {
		t.Error("a refused film left a file")
	}
}
