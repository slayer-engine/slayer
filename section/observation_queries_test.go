package section

import (
	"context"
	"errors"
	"image"
	"testing"

	gauges "github.com/slayer-engine/ninjafilm/film"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

func TestObservationTilesCoverTheFilmWithTheEyesPixel(t *testing.T) {
	eye := maths.Subspace{Origin: maths.V(3, 4, 5)}
	frame := FrameObservation{Width: 65, Height: 33, Eye: eye, Straight: true}
	want := []image.Rectangle{
		image.Rect(0, 0, 32, 32), image.Rect(32, 0, 64, 32),
		image.Rect(64, 0, 65, 32), image.Rect(0, 32, 32, 33),
		image.Rect(32, 32, 64, 33), image.Rect(64, 32, 65, 33),
	}
	i := 0
	err := frame.EachTile(context.Background(), func(box image.Rectangle, at scrooge.Footprint) error {
		if i >= len(want) || box != want[i] {
			t.Fatalf("tile %d rectangle %v", i, box)
		}
		if at.From != eye.Origin || at.Width != 0 || !(at.Spread > 0 && at.Spread < 0.1) {
			t.Fatalf("tile %d footprint %+v", i, at)
		}
		i++
		return nil
	})
	if err != nil || i != len(want) {
		t.Fatalf("visited %d tiles: %v", i, err)
	}
}

func TestObservationTilesNeedAFilmAndAVisitor(t *testing.T) {
	visit := func(image.Rectangle, scrooge.Footprint) error { return nil }
	if err := (FrameObservation{Height: 1}).EachTile(context.Background(), visit); err == nil {
		t.Fatal("a film with no width was visited")
	}
	if err := (FrameObservation{Width: 1, Height: 1}).EachTile(context.Background(), nil); err == nil {
		t.Fatal("a nil visitor was accepted")
	}
}

func TestObservationSeesTheRaysOfTheTileAndNoMore(t *testing.T) {
	frame := FrameObservation{Width: 65, Height: 33, Straight: true}
	tile := image.Rect(0, 0, 32, 32)
	behind := maths.NewBox(maths.V(-1, -1, 9), maths.V(1, 1, 11))
	aside := maths.NewBox(maths.V(500, 0, -1), maths.V(501, 1, 0))
	if !frame.Sees(tile, maths.NewBox(maths.V(-3, -3, -10), maths.V(0, 0, -9))) {
		t.Fatal("a tile did not see a box on its rays")
	}
	if frame.Sees(tile, behind) || frame.Sees(tile, aside) {
		t.Fatal("a tile saw a box behind it or far off to the side")
	}
}

func TestObservationSeesEveryRayOfALensedCamera(t *testing.T) {
	origin := maths.V(40, 17, 12)
	eye := maths.Subspace{Origin: origin, Orientation: maths.LookAt(origin, maths.V(1, 2, 3))}
	sensor := film.Pinhole{Wide: 110 * maths.Degree, Pixel: 1.4}
	frame := FrameObservation{Width: 77, Height: 53, Eye: eye, Sensor: sensor, Straight: true}
	err := frame.EachTile(context.Background(), func(box image.Rectangle, _ scrooge.Footprint) error {
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				dir := eye.Orientation.Out(sensor.RayThrough(x, y, .5, -.5, frame.Width, frame.Height, maths.Band{}).Dir)
				for _, length := range []float64{1e-8, 10, 10_000} {
					point := origin.Add(dir.Scale(length))
					if !frame.Sees(box, maths.NewBox(point, point)) {
						t.Fatalf("tile %v excluded ray point %v at (%d,%d)", box, point, x, y)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestObservationDoesNotCullWithoutAStraightCamera(t *testing.T) {
	away := maths.NewBox(maths.V(500, 0, 9), maths.V(501, 1, 10))
	tile := image.Rect(0, 0, 1, 1)
	for name, frame := range map[string]FrameObservation{
		"bent path": {Width: 1, Height: 1},
		"fisheye":   {Width: 1, Height: 1, Sensor: gauges.Fisheye{}},
	} {
		if !frame.Sees(tile, away) {
			t.Fatalf("%s: a box was culled without a straight camera", name)
		}
	}
}

func TestObservationStopsBeforeFurtherTiles(t *testing.T) {
	frame := FrameObservation{Width: 64, Height: 64}
	ctx, cancel := context.WithCancel(context.Background())
	first := true
	err := frame.EachTile(ctx, func(image.Rectangle, scrooge.Footprint) error {
		if !first {
			t.Fatal("visited another tile after cancellation")
		}
		first = false
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || first {
		t.Fatalf("cancellation: first %t, error %v", first, err)
	}
}
