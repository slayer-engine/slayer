//go:build draw

package door

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// demoChannels is defined by image.Color.RGBA as four returned
// components.
const demoChannels = 4

// demoDistinct is defined as the smallest count proving colour
// variation.
const demoDistinct = 2

// demoWide is the horizontal pixels in the actual demo PNG fixture:
// deliberately small, with visible variation required. Picked
// 2026-11-07.
const demoWide = 16

// demoHigh is the vertical pixels in the actual demo PNG fixture,
// picked as demoWide is.
const demoHigh = 12

func TestDemoSmokeAndNamedSceneProduceActualPNGs(test *testing.T) {
	for _, selector := range []string{"1", "orbital"} {
		directory := test.TempDir()
		got := demoRun("show", selector, "--width", strconv.Itoa(demoWide),
			"--height", strconv.Itoa(demoHigh), "--rays", "1", "--out",
			directory)
		if got.code != nothing {
			test.Fatal(got.said, got.wrongSaid)
		}
		name := selector
		if selector == "1" {
			name = "smoke-1"
		}
		readDemoPNG(test, filepath.Join(directory, name+".png"),
			demoWide, demoHigh)
	}
}

func readDemoPNG(test *testing.T, path string, width, height int) {
	test.Helper()
	file, err := os.Open(path)
	if err != nil {
		test.Fatal(err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil || picture.Bounds().Dx() != width ||
		picture.Bounds().Dy() != height {
		test.Fatalf("bad PNG %s: %v", path, err)
	}
	colours := map[[demoChannels]uint32]bool{}
	for y := range height {
		for x := range width {
			red, green, blue, alpha := picture.At(x, y).RGBA()
			colours[[demoChannels]uint32{red, green, blue, alpha}] = true
		}
	}
	if len(colours) < demoDistinct {
		test.Fatal("render contains no visible scene variation")
	}
}

func TestDemoTerminalPreviewAlsoKeepsThePNG(test *testing.T) {
	directory := test.TempDir()
	got := demoRun("show", "1", "--width", strconv.Itoa(demoWide),
		"--height", strconv.Itoa(demoHigh), "--terminal", "--cells", "8x4",
		"--out", directory)
	if got.code != nothing ||
		!bytes.Contains([]byte(got.said), []byte("\x1b[38;2;")) {
		test.Fatal(got.code, got.said, got.wrongSaid)
	}
	readDemoPNG(test, filepath.Join(directory, "smoke-1.png"),
		demoWide, demoHigh)
}
