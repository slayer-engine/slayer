package pan

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/slayer-engine/slayer/interfaces/movie"
)

// sound is the tune under the film: the piece from the first bar's
// start to the last bar's end, faded over its last moment.
func (made Cut) sound() (movie.Sound, error) {
	rate := made.piece.Rate
	first := sampleAt(rate, made.barStart(made.first)-
		made.barStart(one))
	count := sampleAt(rate, made.Length())
	last := min(first+count, len(made.piece.Left))
	if first >= last {
		return movie.Sound{}, fmt.Errorf("bars %d to %d hold no sound",
			made.first, made.last)
	}
	fading := sampleAt(rate, tail)
	samples := make([]float32, nothing, (last-first)*stereo)
	for i := first; i < last; i++ {
		gain := float32(min(whole, float64(last-one-i)/float64(fading)))
		samples = append(samples, made.piece.Left[i]*gain,
			made.piece.Right[i]*gain)
	}
	return movie.NewSound(rate, samples)
}

// Write writes the film to path, an mp4, frame by frame with its sound,
// and says how far it is on said every second of film. A cancelled
// context or a failed frame throws the movie away.
func (made Cut) Write(ctx context.Context, path string,
	said io.Writer) error {
	return made.WritePaced(ctx, nil, path, said)
}

// Pacer holds work to a share of the machine: Begin starts a unit of
// work and Idle, called when it is done, waits out the rest of the unit's
// share, or gives up with the context. puzzlemouth's share.Idler is one.
type Pacer interface {
	Begin() error
	Idle(ctx context.Context) error
}

// unpaced is the Pacer of work that takes the machine: it never waits.
type unpaced struct{}

// Begin starts no wait.
func (unpaced) Begin() error { return nil }

// Idle waits for nothing.
func (unpaced) Idle(context.Context) error { return nil }

// WritePaced is Write with its work held to a share. The units are the
// film's opening, which cuts the sound and starts the encoder, each
// frame, made and handed to the writer, and its closing, where the
// encoder finishes; each is begun before and idled for after. A nil
// pacer is none, as Write has it.
func (made Cut) WritePaced(ctx context.Context, pace Pacer, path string,
	said io.Writer) error {
	if pace == nil {
		pace = unpaced{}
	}
	var writer *movie.Writer
	err := unit(ctx, pace, func() (err error) {
		writer, err = made.opened(ctx, path)
		return err
	})
	if err != nil {
		return err
	}
	for index := range made.Frames() {
		if err := made.pacedFrame(ctx, pace, writer, index,
			said); err != nil {
			return errors.Join(err, writer.Abort())
		}
	}
	if err := unit(ctx, pace, writer.Close); err != nil {
		return err
	}
	_, err = fmt.Fprintf(said, "wrote %s: %d frames, %.2f s\n", path,
		made.Frames(), made.Length().Seconds())
	return err
}

// opened is the writer of the film at path, with its sound cut.
func (made Cut) opened(ctx context.Context, path string) (*movie.Writer,
	error) {
	sound, err := made.sound()
	if err != nil {
		return nil, err
	}
	settings, err := movie.NewSettings(movie.Request{Path: path,
		Width: made.size.X, Height: made.size.Y, Rate: made.rate,
		Frames: made.Frames(), Sound: sound, Pad: true, Replace: true})
	if err != nil {
		return nil, err
	}
	return movie.New(ctx, settings)
}

// pacedFrame is frameInto as one unit of the pacer's: a frame that
// failed ends its unit as well, and its own error is the one given.
func (made Cut) pacedFrame(ctx context.Context, pace Pacer,
	writer *movie.Writer, index int, said io.Writer) error {
	return unit(ctx, pace, func() error {
		return made.frameInto(ctx, writer, index, said)
	})
}

// frameInto hands frame index to the writer, and says each second.
func (made Cut) frameInto(ctx context.Context, writer *movie.Writer,
	index int, said io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	picture, err := made.picture(index)
	if err != nil {
		return err
	}
	if err := writer.Frame(index, picture); err != nil {
		return err
	}
	if (index+one)%made.rate != nothing {
		return nil
	}
	_, err = fmt.Fprintf(said, "frame %d of %d\n", index+one,
		made.Frames())
	return err
}

// sampleAt is the sample a duration in falls on, at rate.
func sampleAt(rate int, at interface{ Seconds() float64 }) int {
	return int(at.Seconds() * float64(rate))
}
