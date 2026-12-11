//go:build draw

package session

import (
	"bytes"
	"context"
	"image"
	"testing"
)

// TestAlfaGoldenDrawsDistinctWaterlineViews checks both developed frames
// in memory. Staging alone cannot catch failures during water tracing.
func TestAlfaGoldenDrawsDistinctWaterlineViews(t *testing.T) {
	t.Setenv("SLAYER_SHELF", "")
	const width, height = 96, 54
	ask, err := NewAsk(width, height, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	var images [2][]byte
	for index, view := range []string{"surface", "underwater"} {
		t.Run(view, func(t *testing.T) {
			opened := openAlfaGolden(t, view)
			drawn, err := opened.Frame(context.Background(), 0, ask)
			if err != nil {
				t.Fatal(err)
			}
			picture := opened.Tone().Develop(drawn.Light())
			if got := picture.Bounds(); got != image.Rect(0, 0, width, height) {
				t.Fatalf("picture bounds %v, want %d by %d", got, width, height)
			}
			images[index] = picture.Pix
			darkest, brightest := 255, 0
			for pixel := 0; pixel < len(picture.Pix); pixel += 4 {
				rgb := picture.Pix[pixel : pixel+3]
				light := (int(rgb[0]) + int(rgb[1]) + int(rgb[2])) / 3
				darkest = min(darkest, light)
				brightest = max(brightest, light)
			}
			if brightest < 32 || brightest-darkest < 16 {
				t.Errorf("picture has RGB mean range %d to %d", darkest, brightest)
			}
		})
	}
	if bytes.Equal(images[0], images[1]) {
		t.Error("surface and underwater cameras drew the same picture")
	}
}
