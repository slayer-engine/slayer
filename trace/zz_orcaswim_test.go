package trace

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/whales"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
)

// TestZZOrcaSwim draws the orca swimming in place through one stroke of
// its rig, on a blue sky, from the side and a little above: one frame a
// twelfth of a second, as orca-NNN.png in the folder ORCA_SWIM names.
func TestZZOrcaSwim(t *testing.T) {
	out := os.Getenv("ORCA_SWIM")
	if out == "" {
		t.Skip("ORCA_SWIM names the folder")
	}
	profile, ok := whales.Default().Get("orca")
	if !ok {
		t.Fatal("no orca in the whales' book")
	}
	const perSecond = 12
	frames := int(profile.Cycle * perSecond)
	eye := lookingAt(maths.V(-.6, 2.2, 8.5), maths.V(-.3, 0, 0))
	var swum time.Duration
	for i := range frames {
		at := time.Duration(i) * time.Second / perSecond
		began := time.Now()
		parts, err := profile.SwimAtTime(at, maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		swum += time.Since(began)
		world := thing.NewWorld()
		for _, p := range parts {
			if p.Shape != nil && !p.Hidden() {
				world.Add(p)
			}
		}
		world.Sky = even(maths.RGB(.2, .42, .7))
		world.Lamp(film.Sun{Toward: maths.V(-.4, 1, .6), Strength: maths.RGB(1.6, 1.5, 1.35)})
		req := PaintRequest{World: world, Eye: eye, Lens: film.Pinhole{Wide: 50 * maths.Degree}, At: at,
			Size: image.Pt(960, 540), RaysPerSide: 2}
		got, err := RenderPaint(t.Context(), req, Paint{})
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(filepath.Join(out, fmt.Sprintf("orca-%03d.png", i)))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, colour.Develop(got, 1))
		if closed := file.Close(); err != nil || closed != nil {
			t.Fatal(err, closed)
		}
	}
	t.Logf("%d frames over %.1f s; the rig posed each in %v", frames, profile.Cycle, swum/time.Duration(frames))
}
