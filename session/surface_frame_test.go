package session

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

func TestFixedCentreSurfaceFrameRefusesNonzeroTime(t *testing.T) {
	source := `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Fixed-centre platform frame
  seed: 18
  setting: space
  light: none
  cameras:
    view:
      location: {at: [0, 5, 0]}
      orientation: {look_at: [0, 0, 0]}
  film: {width: 32, height: 24, wide: 40, rays: 1}
  world:
    bodies:
      planet: {template: jupiter, middle: [0, 0, 0], detail: 2}
    materials:
      pad: {colour: {srgb_linear: [0.3, 0.3, 0.3]}, source: eye}
    boxes:
      test-pad:
        body: planet
        surface-frame: {up: [0, 0, 1], north: [0, 1, 0]}
        material: pad
        middle: [0, 0, 100000000]
        size: [2, 2, 2]
        source: eye
`
	read, err := set.Read("fixed-surface.yaml", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if err := refuseEpochAttachment(read, asked{at: time.Second}); err == nil || !strings.Contains(err.Error(), "surface frame attachment") {
		t.Fatalf("nonzero scene time got: %v", err)
	}
}

func TestCapricaPlatformCitiesContactTheirAuthoredPads(t *testing.T) {
	const scenePath = "testdata/caprica-platforms.yaml"
	bytes, err := os.ReadFile(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(scenePath, bytes)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet = scenePath, &read
	given.camera = "site-platform-01-view"
	world, _, framed, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"caprica-city-01", "flyer-12"} {
		if _, has := framed.authoredOrigins[old]; !has {
			t.Fatalf("original participant %s missing: %v", old, framed.authoredOrigins)
		}
	}
	for _, named := range []string{"site-platform-01", "site-platform-02"} {
		var pad *thing.Thing
		var parts []*thing.Thing
		for _, part := range world.Things {
			author, _ := world.AuthorOf(part)
			switch author.Name {
			case named + "-pad":
				pad = part
			case named + "-city":
				parts = append(parts, part)
			}
		}
		if pad == nil || len(parts) == 0 {
			t.Fatalf("%s not built as both a city and a platform", named)
		}
		pose := pad.At(0)
		limits := pad.Shape.Bounds()
		lowest := math.Inf(1)
		across, deep := 0.0, 0.0
		const tolerance = 2e-8 // 2 cm in the system's million-metre units.
		for _, part := range parts {
			partPose := part.At(0)
			if partPose.Orientation.Out(maths.YAxis).Sub(pose.Orientation.Out(maths.YAxis)).Len() > 1e-10 {
				t.Fatalf("%s has a city part with the wrong up", named)
			}
			bounds := part.Shape.Bounds()
			for _, x := range []float64{bounds.Min.X, bounds.Max.X} {
				for _, y := range []float64{bounds.Min.Y, bounds.Max.Y} {
					for _, z := range []float64{bounds.Min.Z, bounds.Max.Z} {
						at := pose.In(partPose.Out(maths.V(x, y, z)))
						lowest = min(lowest, at.Y)
						across, deep = max(across, math.Abs(at.X)), max(deep, math.Abs(at.Z))
						if at.X < limits.Min.X-tolerance || at.X > limits.Max.X+tolerance ||
							at.Z < limits.Min.Z-tolerance || at.Z > limits.Max.Z+tolerance {
							t.Fatalf("%s model geometry exceeds its pad", named)
						}
					}
				}
			}
		}
		const margin = 20e-6 // 20 m in the system's units.
		if math.Abs(limits.Max.X-across-margin) > tolerance || math.Abs(limits.Max.Z-deep-margin) > tolerance {
			t.Fatalf("%s pad margin does not match actual constructor bounds", named)
		}
		if math.Abs(lowest-limits.Max.Y) > tolerance {
			t.Fatalf("%s city base misses platform top by %g m", named, 1e6*(lowest-limits.Max.Y))
		}
	}
}
