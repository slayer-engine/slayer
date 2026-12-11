package session

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

const capricaCitySet = "testdata/caprica-city-epoch.yaml"

func TestOrbitingRegionSharesItsAnchorAcrossViews(t *testing.T) {
	data, err := os.ReadFile(capricaCitySet)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(capricaCitySet, data)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet = capricaCitySet, &read
	given.camera = "caprica-city-epoch"
	near, _, local, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	_, shift, _, err := read.FramedWorldShot(given.camera)
	if err != nil {
		t.Fatal(err)
	}
	given.camera = "transfer"
	far, _, global, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	if len(near.Things) != len(far.Things) || len(near.Volumes) != len(far.Volumes) ||
		len(near.Lamps) != len(far.Lamps) || len(local.authoredOrigins) != 13 {
		t.Fatal("changing the camera changed system membership")
	}
	const tolerance = 0.001 // metres
	nearCity := local.authoredOrigins["caprica-city-01"]
	farCity := global.authoredOrigins["caprica-city-01"]
	if nearCity.Scale(1e6).Sub(maths.V(-4050, -3200, -4600)).Len() > tolerance ||
		farCity.Add(shift).Sub(nearCity).Len()*1e6 > tolerance {
		t.Fatalf("city anchor inconsistent: local %v global %v shift %v", nearCity, farCity, shift)
	}
	var foundPad bool
	for _, part := range near.Things {
		author, ok := near.AuthorOf(part)
		if ok && author.Collection == "scene.world.boxes" && author.Name == "caprica-city-pad" {
			foundPad = true
			if offset := part.At(0).Origin.Sub(nearCity).Scale(1e6); offset.Sub(maths.V(0, -2.1, 0)).Len() > tolerance {
				t.Fatalf("pad offset in metres is %v", offset)
			}
		}
	}
	if !foundPad {
		t.Fatal("the region has no body-attached pad")
	}

	assertCapricaSightline(t, near, local.eye.Origin, nearCity)
	assertCapricaSightline(t, far, global.eye.Origin, farCity)

	given.at = time.Second
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "time zero") {
		t.Fatalf("nonzero scene time: %v", err)
	}
	given.at, given.movingClock = 0, true
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "without a shutter") {
		t.Fatalf("moving clock: %v", err)
	}
}

// The exact solid sphere must leave the authored sightline to the elevated
// city clear in both camera frames. A ray from behind must hit it first.
func assertCapricaSightline(t *testing.T, world *thing.World, eye, city maths.Vec) {
	t.Helper()
	for _, part := range world.Things {
		if part.Material == nil || part.Material.Name != "caprica" {
			continue
		}
		surface, ok := part.Shape.(shape.Hitter)
		if !ok {
			t.Fatal("Caprica no longer stages an exact solid sphere")
		}
		pose := part.At(0)
		blocked := func(from maths.Vec) bool {
			a, b := pose.In(from), pose.In(city)
			path := b.Sub(a)
			_, hit := surface.Hit(maths.Ray{At: a, Dir: path.Unit()}, 0, path.Len())
			return hit
		}
		if blocked(eye) {
			t.Fatal("Caprica blocks the sightline from the authored eye to the city")
		}
		behind := pose.Origin.Sub(city.Sub(pose.Origin).Scale(3))
		if !blocked(behind) {
			t.Fatal("Caprica did not block the sightline from the opposite side")
		}
		return
	}
	t.Fatal("could not find Caprica in the staged world")
}
