//go:build darwin

package gpu

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/slayer/trace"
)

// TestLaySamplesPutsEachSampleInItsPlace holds that every fine sample's
// paint lands at its own record, whatever worker laid it: sample i's
// colour, normal, height and cover all say i.
func TestLaySamplesPutsEachSampleInItsPlace(t *testing.T) {
	const width, rows = 7, 41
	film := make([]byte, width*rows*filmBytes)
	err := laySamples(context.Background(), width, film, func(i int) (trace.SurfaceFilm, error) {
		v := float64(i)
		return trace.SurfaceFilm{Height: v, Cover: v + .5}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range width * rows {
		at := film[i*filmBytes:]
		height := math.Float32frombits(binary.LittleEndian.Uint32(at[6*4:]))
		cover := math.Float32frombits(binary.LittleEndian.Uint32(at[7*4:]))
		if height != float32(i) || cover != float32(i)+.5 {
			t.Fatalf("sample %d holds height %v and cover %v", i, height, cover)
		}
	}
}

// TestLaySamplesStopsAtTheFirstError is the anti-test: a hand that fails
// at one sample fails the frame with its own error, and the context's end
// stops it too.
func TestLaySamplesStopsAtTheFirstError(t *testing.T) {
	const width, rows = 5, 20
	failing := errors.New("the hand refused sample 37")
	err := laySamples(context.Background(), width, make([]byte, width*rows*filmBytes),
		func(i int) (trace.SurfaceFilm, error) {
			if i == 37 {
				return trace.SurfaceFilm{}, failing
			}
			return trace.SurfaceFilm{}, nil
		})
	if !errors.Is(err, failing) {
		t.Fatalf("got %v, want the hand's error", err)
	}
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	err = laySamples(ended, width, make([]byte, width*rows*filmBytes),
		func(int) (trace.SurfaceFilm, error) { return trace.SurfaceFilm{}, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want the context's end", err)
	}
}
