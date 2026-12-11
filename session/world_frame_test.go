package session

import (
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

const capricaWorkingSet = "testdata/caprica-working.yaml"

func azureOrbitLocal(t *testing.T, changes ...string) set.Set {
	t.Helper()
	data, err := os.ReadFile(capricaWorkingSet)
	if err != nil {
		t.Fatal(err)
	}
	source := strings.NewReplacer(
		"at: [-3830600, 2213848.79561, 60]", "body: azure, at: [149613070, 0, 60000000]",
		"look_at: [-3830749.61307, 2213848.79561, 0]", "look_at: [0, 0, 0]",
	).Replace(string(data))
	source = strings.NewReplacer(changes...).Replace(source)
	read, err := set.Read(capricaWorkingSet, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	return read
}

func TestBodyLocalAzureCameraTranslatesTheCompleteWorld(t *testing.T) {
	data, err := os.ReadFile(capricaWorkingSet)
	if err != nil {
		t.Fatal(err)
	}
	original, err := set.Read(capricaWorkingSet, data)
	if err != nil {
		t.Fatal(err)
	}
	given := asked{set: capricaWorkingSet, camera: "azure-orbit", width: 1280, height: 800, samples: 2}
	// Identical fields of view keep the existing star-disc pixel floor identical.
	given.said.wide, given.wide = true, 40
	before := stagedWorld(original, given)
	after := stagedWorld(azureOrbitLocal(t), given)
	if before.err != nil || after.err != nil {
		t.Fatalf("global staging: %v, local staging: %v", before.err, after.err)
	}
	if after.given.eye.Origin != (maths.Vec{}) {
		t.Fatalf("local eye: %v", after.given.eye.Origin)
	}
	assertPoint := func(label string, got, want maths.Vec) {
		t.Helper()
		if got.Sub(want).Len() > 1e-8 {
			t.Fatalf("%s: got %v, want %v", label, got, want)
		}
	}
	eye := before.given.eye.Origin
	assertPoint("forward direction", after.given.eye.Orientation.Out(maths.ZAxis),
		before.given.eye.Orientation.Out(maths.ZAxis))
	if len(before.world.Things) != len(after.world.Things) ||
		len(before.world.Volumes) != len(after.world.Volumes) ||
		len(before.world.Lamps) != len(after.world.Lamps) {
		t.Fatal("local staging changed world membership")
	}
	for index, object := range before.world.Things {
		reframed := after.world.Things[index]
		oldAt, newAt := object.At(0), reframed.At(0)
		assertPoint("surface", newAt.Origin, oldAt.Origin.Sub(eye))
		for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
			assertPoint("surface orientation", newAt.Orientation.Out(axis), oldAt.Orientation.Out(axis))
		}
		if newAt.Scale != oldAt.Scale ||
			reframed.Material.Name != object.Material.Name {
			t.Fatalf("surface %d changed its orientation, scale or material", index)
		}
	}
	for index, volume := range before.world.Volumes {
		reframed := after.world.Volumes[index]
		oldAt, newAt := volume.At(0), reframed.At(0)
		assertPoint("volume", newAt.Origin, oldAt.Origin.Sub(eye))
		for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
			assertPoint("volume orientation", newAt.Orientation.Out(axis), oldAt.Orientation.Out(axis))
		}
		if newAt.Scale != oldAt.Scale {
			t.Fatalf("volume %d changed its orientation or scale", index)
		}
	}
	points := 0
	for index, lamp := range before.world.Lamps {
		switch lamp := lamp.(type) {
		case emit.Lit:
			reframed := after.world.Lamps[index].(emit.Lit)
			assertPoint("point source", reframed.At, lamp.At.Sub(eye))
			if reframed.Strength != lamp.Strength || reframed.Beyond != lamp.Beyond {
				t.Fatalf("point source %d changed its strength or emitting radius", index)
			}
			points++
		case film.Spot:
			reframed := after.world.Lamps[index].(film.Spot)
			assertPoint("spot source", reframed.At, lamp.At.Sub(eye))
			assertPoint("spot aim", reframed.Aim, lamp.Aim)
		default:
			t.Fatalf("add a translation check for %T", lamp)
		}
	}
	if points < 3 {
		t.Fatal("expected both binary stars and Fresno to contribute point lights")
	}
	given.camera = "transfer"
	global := stagedWorld(azureOrbitLocal(t), given)
	if global.err != nil || global.given.eye.Origin == (maths.Vec{}) {
		t.Fatalf("same set lost its global view: %v", global.err)
	}
}

func TestBodyLocalCameraRefusesUnsupportedFrames(t *testing.T) {
	given := asked{set: capricaWorkingSet, camera: "azure-orbit"}
	tests := []struct {
		name, from, to, want string
	}{
		{"unknown body", "body: azure", "body: missing", "world has no body"},
		{"world feature", "    unit: 1000000", "    unit: 1000000\n    motions: {}", "does not support world.motions"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := stagedWorld(azureOrbitLocal(t, test.from, test.to), given)
			if got.err == nil || !strings.Contains(got.err.Error(), test.want) {
				t.Fatalf("got %v, want %q", got.err, test.want)
			}
		})
	}
	given.cameraPath = true
	got := stagedWorld(azureOrbitLocal(t), given)
	if got.err == nil || !strings.Contains(got.err.Error(), "fixed job camera") {
		t.Fatalf("moving job camera got %v", got.err)
	}
}
