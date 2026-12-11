package gif

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	stdgif "image/gif"
	"os"
	"path/filepath"
	"testing"
)

func TestLoopingGIFKeepsFrameOrderAndDuration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loop.gif")
	size := image.Pt(5, 3)
	const rate = 24
	w, err := New(context.Background(), path, size, rate, rate)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Abort() })
	colors := [2]color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}}
	background := color.RGBA{R: 78, G: 83, B: 91, A: 255}
	for index := range rate {
		src := image.NewRGBA(image.Rect(3, 7, 3+size.X, 7+size.Y))
		draw.Draw(src, src.Bounds(), image.NewUniform(colors[index%2]), image.Point{}, draw.Src)
		src.SetRGBA(3, 7, background)
		if err := w.Frame(index, src); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	read, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	decoded, err := stdgif.DecodeAll(read)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.LoopCount != 0 || len(decoded.Image) != rate || decoded.Config.Width != size.X || decoded.Config.Height != size.Y {
		t.Fatalf("unexpected GIF metadata: %dx%d, %d frames, loop %d", decoded.Config.Width, decoded.Config.Height, len(decoded.Image), decoded.LoopCount)
	}
	elapsed := 0
	for index, frame := range decoded.Image {
		elapsed += decoded.Delay[index]
		if want := ((index+1)*100 + rate/2) / rate; elapsed != want {
			t.Fatalf("time after frame %d was %d cs, want %d cs", index, elapsed, want)
		}
		if got := color.RGBAModel.Convert(frame.At(4, 2)); got != colors[index%2] {
			t.Fatalf("frame %d colour %v, want %v", index, got, colors[index%2])
		}
		if got := color.RGBAModel.Convert(frame.At(0, 0)); got != background {
			t.Fatalf("flat background in frame %d: %v, want %v", index, got, background)
		}
	}
}

func TestLoopingGIFCancellationKeepsExistingOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "previous.gif")
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w, err := New(ctx, path, image.Pt(2, 2), 12, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Frame(0, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := w.Close(); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled close returned %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != "previous" {
		t.Fatalf("prior file = %q, %v", raw, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary files remain: %v, %v", entries, err)
	}
}
