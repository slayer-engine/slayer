//go:build draw

package stage

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/trace"
)

// The same metre-authored density and distance must produce the same
// attenuation in a metre world and in a million-metres-per-unit world.
// A black cloud over a white sky isolates Beer–Lambert attenuation.
func TestAttachedCloudDeckKeepsMetreOpticalDepth(t *testing.T) {
	const source = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Cloud transmission
  setting: space
  seed: 1
  light: none
  film: {width: 32, height: 24, wide: 40, rays: 1}
  cameras:
    near:
      location: {at: [0, -20, 5]}
      orientation: {look_at: [0, 0, 5]}
  world:
    unit: %d
    %scloud-decks:
      test-deck:
        %sbase: [0, 0, 0]
        size: [20, 20, 20]
        colour: {srgb_linear: [0, 0, 0]}
        coverage: 1
        extinction: 0.04
        scale: 4
        seed: 8
        source: eye
`
	fixtures := []struct {
		unit         int
		body, anchor string
		shift        maths.Vec
	}{
		{unit: 1},
		{unit: 1000000,
			body:   "bodies:\n      giant: {template: jupiter, middle: [4000000, 0, 0], radius: 1, detail: 3}\n    ",
			anchor: "body: giant\n        ", shift: maths.V(-4000000, 0, 0)},
	}
	var baseline float64
	for _, fixture := range fixtures {
		read, err := set.Read("cloud.yaml", []byte(fmt.Sprintf(source, fixture.unit, fixture.body, fixture.anchor)))
		if err != nil {
			t.Fatal(err)
		}
		said, _ := read.World()
		world := thing.NewWorld()
		if err := localCloudDecks(world, said, nil, fixture.shift); err != nil {
			t.Fatal(err)
		}
		world.Sky = sky.Gradient{Horizon: maths.Grey(1), Zenith: maths.Grey(1), Ground: maths.Grey(1)}
		eye := maths.Subspace{Origin: maths.V(0, 5, 20).Scale(1 / float64(fixture.unit))}
		drawn, err := trace.Render(world, eye, film.Pinhole{}, 0, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		got := float64(drawn.Pix[0].R)
		if fixture.unit == 1 {
			// Sum the sampled extinction in local metres independently
			// of the world transform and apply Beer–Lambert once.
			const cuts = 48
			const step = 20.0 / cuts
			shift := trace.MarchShift(0, 0)
			var depth float64
			for i := 0; i < cuts; i++ {
				z := 10 - (float64(i)+shift)*step
				depth += world.Volumes[0].Medium.Density(maths.V(0, 5, z)) * step
			}
			baseline = math.Exp(-depth)
		}
		if !(got > 0 && got < 1) || math.Abs(got-baseline) > 5e-8 {
			t.Errorf("unit %d: transmission %g, want %g", fixture.unit, got, baseline)
		}
	}
	unanchored, err := set.Read("cloud.yaml", []byte(fmt.Sprintf(source, 1000000, "", "")))
	if err != nil {
		t.Fatal(err)
	}
	said, _ := unanchored.World()
	if err := localCloudDecks(thing.NewWorld(), said, nil, maths.Vec{}); err == nil ||
		!strings.Contains(err.Error(), "cloud-decks require metre world units") {
		t.Fatalf("unanchored deck in million-metre units: %v", err)
	}
}
