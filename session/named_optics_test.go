package session

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gauges "github.com/slayer-engine/ninjafilm/film"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

const namedOpticsWorld = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Optics test
  setting: space
  light: none
  film: {width: 160, height: 120, rays: 1, wide: 37}
  cameras:
    plain:
      location: {at: [1, 0, 0]}
      orientation: {look_at: [0, 0, 0]}
    limb:
      location: {at: [1, 0, 0]}
      orientation: {look_at: [0, 0, 0]}
      optics: {projection: rectilinear, gauge: imax, focal_mm: 55}
    down:
      location: {at: [1, 0, 0]}
      orientation: {look_at: [0, 0, 0]}
      optics: {projection: equidistant, gauge: super 35, focal_mm: 8}
  world:
    unit: 1
    sky: {stars: {seed: 29, share: 0.06, size: 0.5, bright: 0.9}, source: eye}
`

func TestNamedCameraOpticsStageWithSquarePixelGateCrop(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path := filepath.Join(t.TempDir(), "world.yaml")
	if err := os.WriteFile(path, []byte(namedOpticsWorld), 0600); err != nil {
		t.Fatal(err)
	}
	for _, each := range []struct {
		name, renderer, extra, rejection string
		radians                          float64
	}{
		{name: "limb", renderer: "cpu", radians: 2 * math.Atan((52.63*4/3)/(2*55))},
		{name: "down", renderer: "cpu", radians: 24.88 / 8},
		{name: "plain", renderer: "cpu", radians: 37 * maths.Degree},
		{name: "down", renderer: "gpu-native", rejection: "requires the CPU renderer"},
		{name: "limb", renderer: "cpu", extra: "film: {wide: 40}\n", rejection: "omit the job's field of view"},
	} {
		t.Run(each.name+"/"+each.renderer+"/"+each.rejection, func(t *testing.T) {
			body := "scene: {set: " + path + "}\nrenderer: " + each.renderer +
				"\ncamera: {name: " + each.name + "}\n" + each.extra
			session, err := Open(context.Background(), jobFrom(t, body), Stamp{})
			if each.rejection != "" {
				if err == nil {
					session.Close()
					t.Fatalf("expected %q", each.rejection)
				}
				if !strings.Contains(err.Error(), each.rejection) {
					t.Fatalf("got %v, want %q", err, each.rejection)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			given := session.given
			switch sensor := lensFor(given).(type) {
			case gauges.Fisheye:
				if each.name != "down" || math.Abs(sensor.Wide-each.radians) > 1e-12 {
					t.Errorf("unexpected equidistant lens %+v", sensor)
				}
			case film.Pinhole:
				if each.name == "down" || math.Abs(sensor.Wide-each.radians) > 1e-12 {
					t.Errorf("unexpected rectilinear lens %+v", sensor)
				}
			default:
				t.Fatalf("unexpected lens %T", sensor)
			}
		})
	}
}
