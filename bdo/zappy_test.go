package bdo_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bdo/lantern"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/bdo"
)

// zappy is the lantern we like, read through the settings file as slayer
// reads it. A settings file that does not name the assets repository, or
// files that are not there, fail the test with the refusal: no test that
// needs zappy is skipped.
func zappy(t *testing.T) lantern.Design {
	t.Helper()
	design, err := bdo.Zappy()
	if err != nil {
		t.Fatal(err)
	}
	return design
}

// farView is zappy as the orbital's far view has it: the numbers
// zappy.yaml must give back, and the values the lantern's code fixed
// until they became data.
var farView = lantern.Beamed{Radius: 9, Kelvin: 9000, Green: 6000,
	Orbits: 12, Panels: 4, Turn: time.Minute,
	Fastest: 15 * time.Second, Tumble: 40 * time.Second, Wide: 9,
	Narrowest: 2, Spread: 1.2, Wear: 1, Glass: 2.2, Glare: 30,
	Axis: maths.V(0.3, 1, 0.2),
	Beams: lantern.Beams{Width: 6, Soft: 4, Offset: 15, Tilt: 50,
		Cone: 35, Spin: 1500 * time.Millisecond,
		Precess: 5 * time.Second},
	Shell: 6, LiningGap: 0.02, Beyond: 1.02,
	Materials: lantern.Materials{
		Metal: lantern.Paint{Colour: maths.RGB(0.55, 0.45, 0.25),
			Gloss: 0.55},
		MetalIndex: 6,
		Glass: lantern.Paint{Colour: maths.RGB(0.01, 0.018, 0.06),
			Gloss: 1}}}

// Zappy as defined is the far view's zappy, value for value, with the
// lantern's old fixed values, and its channels are all there.
func TestZappyIsTheFarViewsZappy(t *testing.T) {
	got := zappy(t)
	if got.Beamed != farView {
		t.Errorf("zappy is %+v, want %+v", got.Beamed, farView)
	}
	if len(got.Channels) != 13 {
		t.Errorf("zappy has %d channel lines, want 13", len(got.Channels))
	}
}

// anti-tests: each call is a copy of its own; changing one changes no
// other.
func TestZappyIsACopy(t *testing.T) {
	changed := zappy(t)
	changed.Orbits = once
	changed.Channels[0].Name = "changed"
	again := zappy(t)
	if again.Orbits == once || again.Channels[0].Name == "changed" {
		t.Error("changing one zappy changed the definition")
	}
}

// the angles the beams are given as, in degrees, and the radians Go
// makes of each written as a constant: what the beams must be built at
const (
	offsetDegrees = 15
	offsetRadians = offsetDegrees * maths.Degree
	once          = 1
)

// The beams are built at the radians Go makes of their degrees as a
// constant: 15 degrees multiplied at run time lands a bit away, and the
// far view's picture would move.
func TestTheBeamsAreAtTheConstantsRadians(t *testing.T) {
	made, err := zappy(t).Lantern(new(time.Duration))
	if err != nil {
		t.Fatal(err)
	}
	if made.Beams.Offset != offsetRadians {
		t.Errorf("the offset is %v radians, want %v", made.Beams.Offset,
			float64(offsetRadians))
	}
}

// anti-tests: zappy with no clock is refused: its beams could not be told
// the time, and nothing is placed.
func TestZappyWithNoClockIsRefused(t *testing.T) {
	world := thing.NewWorld()
	if _, err := zappy(t).Place(world, nil); err == nil ||
		len(world.Things) != 0 {
		t.Errorf("zappy with no clock: %v, %d things", err,
			len(world.Things))
	}
}

// settingsNaming points SLAYER_CONFIG at a settings file holding text
// and gives its path.
func settingsNaming(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", path)
	return path
}

// anti-tests: a settings file with no assets key, and no settings file at
// all, are each refused with a refusal that names the key and the file.
func TestNoAssetsKeyIsRefusedByNameAndFile(t *testing.T) {
	t.Setenv("SLAYER_ASSETS", "")
	path := settingsNaming(t, "sets /srv/roots/sets\n")
	if _, err := bdo.Zappy(); !errors.Is(err, bdo.ErrNoAssets) ||
		!strings.Contains(err.Error(), "assets key") ||
		!strings.Contains(err.Error(), path) {
		t.Errorf("a file with no assets line: %v", err)
	}
	absent := filepath.Join(t.TempDir(), "absent")
	t.Setenv("SLAYER_CONFIG", absent)
	if _, err := bdo.Zappy(); !errors.Is(err, bdo.ErrNoAssets) ||
		!strings.Contains(err.Error(), absent) {
		t.Errorf("no settings file: %v", err)
	}
}

// anti-test: an assets key that points at a folder with no lantern in it
// is refused, naming the key, the settings file and the folder it looked in.
func TestAssetsWithNoLanternAreRefused(t *testing.T) {
	assets := t.TempDir()
	_, err := bdo.ZappyFrom(slayerconfig.Settings{Assets: assets},
		"/srv/roots/config")
	want := filepath.Join(assets, "models", "bdo", "lantern")
	if !errors.Is(err, bdo.ErrNoAssets) ||
		!strings.Contains(err.Error(), "/srv/roots/config") ||
		!strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want a refusal naming the file and %s", err, want)
	}
}

// anti-test: a lantern whose numbers lack one is refused by the number's
// name, and nothing is made from the rest.
func TestAMissingNumberIsRefusedByName(t *testing.T) {
	assets := t.TempDir()
	folder := filepath.Join(assets, "models", "bdo", "lantern")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	numbers := "numbers:\n  - name: radius\n    value: 9\n    says: s\n" +
		"    kind: picked\n    by: a test\n"
	for name, text := range map[string]string{"zappy.yaml": numbers,
		"zappy-channels.yaml": "channels: []\n"} {
		err := os.WriteFile(filepath.Join(folder, name), []byte(text),
			0o600)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := bdo.ZappyFrom(slayerconfig.Settings{Assets: assets},
		"/srv/roots/config")
	if err == nil || !strings.Contains(err.Error(), "kelvin") {
		t.Errorf("got %v, want a refusal naming kelvin", err)
	}
}
