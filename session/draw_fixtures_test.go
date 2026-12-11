//go:build draw

package session

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/interfaces/file"
)

const (
	fixturePictures   = ".goldens/session-draw"
	drawFixtureWidth  = 96
	drawFixtureHeight = 64
)

var updateDrawFixtures = flag.Bool("update-draw-fixtures", false,
	"rewrite the reviewed session draw fixture PNGs")

type drawFixture struct {
	name, scene, camera string
	at                  int
	rays                int
	film                string
	metal               bool
}

var drawFixtures = []drawFixture{
	{name: "conifers", scene: "conifers.yaml", camera: "grove", metal: true},
	{name: "needles", scene: "needles.yaml", camera: "shoot"},
	{name: "materials", scene: "materials.yaml", camera: "front", metal: true},
	{name: "aperture", scene: "materials.yaml", camera: "front", rays: 4, film: ", aperture: 1.15, focus: 8"},
	{name: "fisheye", scene: "materials.yaml", camera: "wide", rays: 3},
	{name: "waterline", scene: "water.yaml", camera: "surface", metal: true},
	{name: "submerged", scene: "water.yaml", camera: "underwater", metal: true},
	{name: "volume", scene: "volume.yaml", camera: "front", metal: true},
	{name: "fire", scene: "fire.yaml", camera: "front", at: 1, rays: 1},
	{name: "terrain-mist", scene: "terrain.yaml", camera: "ridge", metal: true},
	{name: "orbit-before", scene: "widow.yaml", camera: "eye"},
	{name: "orbit-after", scene: "widow.yaml", camera: "eye", at: 1800},
}

func TestDrawFixtures(t *testing.T) {
	root := drawFixtureRoot(t)
	for _, fixture := range drawFixtures {
		t.Run(fixture.name, func(t *testing.T) {
			drawFixturePicture(t, root, fixture, "cpu")
		})
	}
}

// drawFixtureRoot resolves the companion collection once for a draw suite.
func drawFixtureRoot(t *testing.T) string {
	t.Helper()
	sets := os.Getenv("SLAYER_SETS")
	if sets == "" {
		if *updateDrawFixtures {
			t.Fatal("set SLAYER_SETS to the companion checkout to update draw goldens")
		}
		t.Skip("SLAYER_SETS is not set; draw goldens are in slayer-sets")
	}
	root, err := filepath.Abs(filepath.Join(sets, fixturePictures))
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(root); err != nil {
		t.Fatalf("open draw goldens in slayer-sets: %v", err)
	} else if !info.IsDir() {
		t.Fatalf("draw golden collection %s is not a directory", root)
	}
	return root
}

func drawFixturePicture(t *testing.T, root string, fixture drawFixture, renderer string) {
	t.Helper()
	prepareDrawFixture(t, root, fixture)
	path := filepath.Join(root, fixture.scene)
	settings := fmt.Sprintf("scene: {set: %q}\nfilm: {width: %d, height: %d, rays: %d%s}\n"+
		"camera: {name: %s}\nrenderer: %s\nat: {value: %d, unit: s}\n",
		path, drawFixtureWidth, drawFixtureHeight, fixture.samples(),
		fixture.film, fixture.camera, renderer, fixture.at)
	opened := opening(t, jobFrom(t, settings))
	drawn, err := opened.Frame(context.Background(), 0, Ask{})
	if err != nil {
		t.Fatal(err)
	}
	profile := drawn.Profile()
	if renderer == "gpu-native" && (profile.Device == "" || profile.Native.Queries == 0) {
		t.Fatalf("native Metal traversal was required, profile %+v", profile)
	}
	picture := opened.Tone().Develop(drawn.Light())
	if err := drawn.Overlay(picture); err != nil {
		t.Fatal(err)
	}
	checkDrawFixture(t, filepath.Join(root, renderer+"-"+fixture.name+".png"), picture)
}

func (fixture drawFixture) samples() int {
	if fixture.rays == 0 {
		return 2
	}
	return fixture.rays
}

func prepareDrawFixture(t *testing.T, root string, fixture drawFixture) {
	t.Helper()
	t.Setenv("SLAYER_CACHE", t.TempDir())
	shelf := ""
	if fixture.scene == "terrain.yaml" {
		shelf = root
	}
	t.Setenv("SLAYER_SHELF", shelf)
}

func checkDrawFixture(t *testing.T, path string, got image.Image) {
	t.Helper()
	if bounds := got.Bounds(); bounds != image.Rect(0, 0, drawFixtureWidth, drawFixtureHeight) {
		t.Fatalf("fixture bounds %v", bounds)
	}
	if *updateDrawFixtures {
		if err := file.PNG(path, got, 1); err != nil {
			t.Fatal(err)
		}
		return
	}
	reference, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reference.Close()
	want, err := png.Decode(reference)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds() != want.Bounds() {
		t.Fatalf("picture bounds %v, want %v", got.Bounds(), want.Bounds())
	}
	var changed int
	var first image.Point
	var firstGot, firstWant color.NRGBA
	for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
		for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
			actual := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)
			expected := color.NRGBAModel.Convert(want.At(x, y)).(color.NRGBA)
			if actual != expected {
				if changed == 0 {
					first, firstGot, firstWant = image.Pt(x, y), actual, expected
				}
				changed++
			}
		}
	}
	if changed > 0 {
		t.Fatalf("%d pixels moved; first %v: got %v, want %v (baseline %s)",
			changed, first, firstGot, firstWant, path)
	}
}
