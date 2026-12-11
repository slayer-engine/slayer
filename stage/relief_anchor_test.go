package stage

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

func TestReliefPatchRefusesARoundedAnchorEvenWhenVerticesRoundTrip(t *testing.T) {
	const (
		radius = 1e7
		west   = 90000
		north  = 0
		step   = 10
	)
	// Match the gnomonic sag at each sample so that every local vertex
	// has zero up. The tangent coordinates lie on axes without a large
	// translation, so checking just the vertices cannot see the loss.
	grid, err := terrain.BuildWindow(west, north, 2, 2, step, func(column, row int) (float64, error) {
		east := (west + float64(column)*step) / radius
		northing := (north - float64(row)*step) / radius
		tangentSquared := east*east + northing*northing
		return radius * tangentSquared / (1 + math.Sqrt(1+tangentSquared)), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data := fmt.Sprintf(`$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Rounded radial anchor
  seed: 1
  setting: space
  light: none
  film: {width: 16, height: 16, rays: 1, wide: 40}
  cameras:
    view:
      location: {at: [0, 0, 0]}
      orientation: {look_at: [1, 0, 0]}
  world:
    unit: 10000000000000
    bodies:
      rock:
        middle: [9000000000000, 0, 0]
        radius: 0.000001
        detail: 2
        generate:
          mass: 1
          makeup: {metal: 0.32, rock: 0.68, ice: 0, gas: 0}
          tilt: 0
          day: 24
          distance: 1
          sun: {mass: 1, luminosity: 1}
          age: 4.5e9
          seed: 1
    materials:
      soil: {colour: {srgb_linear: [0.3, 0.3, 0.3]}, source: eye}
    relief-patches:
      test-patch:
        body: rock
        material: soil
        radius: %g
        west: %d
        north: %d
        step: %d
        grid-sha256: "%x"
        heights: [[%.17g, %.17g], [%.17g, %.17g]]
        surface-frame: {up: [1, 0, 0], north: [0, 0, 1]}
        source: eye
`, float64(radius), west, north, step, terrain.ReliefGridDigest(grid),
		grid.At(0, 0), grid.At(1, 0), grid.At(0, 1), grid.At(1, 1))
	read, err := set.Read("rounded-anchor.yaml", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	world, _ := read.World()
	err = AddEpochCPUWorld(thing.NewWorld(), world, maths.Vec{})
	if err == nil || !strings.Contains(err.Error(), "anchor") {
		t.Fatalf("expected a loss-of-anchor-precision refusal, got %v", err)
	}
}
