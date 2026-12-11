package session

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"

	gauges "github.com/slayer-engine/ninjafilm/film"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

const framedOpticsWorld = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Framed optics
  setting: space
  seed: 19
  light: none
  film: {width: 40, height: 30, wide: 37, rays: 1}
  world:
    unit: 1000000
    bodies:
      giant: {template: jupiter, middle: [4000000, 0, 0], detail: 3}
  cameras:
    deck:
      location: {body: giant, at: [100000000, 0, 0]}
      orientation: {look_at: [0, 0, 0]}
      optics: {projection: equidistant, gauge: super 35, focal_mm: 8}
`

func TestBodyLocalCameraRetainsItsNamedOptics(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path := filepath.Join(t.TempDir(), "world.yaml")
	if err := os.WriteFile(path, []byte(framedOpticsWorld), 0600); err != nil {
		t.Fatal(err)
	}
	job := jobFrom(t, "scene: {set: "+path+"}\nrenderer: cpu\ncamera: {name: deck}\n")
	opened, err := Open(context.Background(), job, Stamp{})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()

	view := opened.given
	const wantWide = (18.66 * 4 / 3) / 8 // square-pixel crop of the Super 35 gate
	lens, equidistant := lensFor(view).(gauges.Fisheye)
	if !equidistant || math.Abs(lens.Wide-wantWide) > 1e-12 {
		t.Fatalf("got lens %T %+v, want an equidistant lens at %g radians", lensFor(view), lens, wantWide)
	}
	if view.eye == nil {
		t.Fatal("expected the body-local eye")
	}
	centre := film.LookThrough(*view.eye, lens, 20, 15, -0.5, -0.5, 40, 30, maths.Band{})
	if centre.At != (maths.Vec{}) || centre.Dir.Sub(maths.V(-1, 0, 0)).Len() > 1e-12 {
		t.Fatalf("centre ray from reframed camera: %+v", centre)
	}
}
