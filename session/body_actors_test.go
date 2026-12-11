package session

import (
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

const capricaFlockSet = "testdata/caprica-flock.yaml"

func TestAzureFlockIsBodyAttachedFromBothCameraScales(t *testing.T) {
	data, err := os.ReadFile(capricaFlockSet)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(capricaFlockSet, data)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet = capricaFlockSet, &read
	given.camera = "azure-flock"
	near, _, framed, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	_, shift, _, err := read.FramedWorldShot(given.camera)
	if err != nil {
		t.Fatal(err)
	}
	if framed.eye.Origin != (maths.Vec{}) || near.RayOriginReference.Metres() != 1e-3 {
		t.Fatalf("local eye or ray-origin reference missing: %v, %g", framed.eye.Origin, near.RayOriginReference.Metres())
	}
	given.camera = "transfer"
	far, _, ordinary, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	if ordinary.eye.Origin == (maths.Vec{}) || far.RayOriginReference.Metres() != 0 {
		t.Fatal("ordinary view did not retain global coordinates")
	}
	if len(near.Things) != len(far.Things) || len(near.Volumes) != len(far.Volumes) ||
		len(near.Lamps) != len(far.Lamps) || len(near.Lamps) < 3 {
		t.Fatal("changing the camera changed system membership")
	}
	if len(framed.authoredOrigins) != 12 || len(ordinary.authoredOrigins) != 12 {
		t.Fatalf("actor counts: local %d, global %d", len(framed.authoredOrigins), len(ordinary.authoredOrigins))
	}
	for name, local := range framed.authoredOrigins {
		global, found := ordinary.authoredOrigins[name]
		if !found || global.Add(shift).Sub(local).Len() > 1e-9 {
			t.Fatalf("%s was displaced between cameras", name)
		}
	}
	first := framed.authoredOrigins["flyer-01"].Scale(1e6)
	if want := maths.V(-19, -6, 2); first.Sub(want).Len() > 1e-5 {
		t.Fatalf("first actor position in eye-relative metres: %v, want %v", first, want)
	}
	foundActors := make(map[string]bool)
	for _, part := range near.Things {
		authored, found := near.AuthorOf(part)
		if !found || authored.Collection != "scene.set.things" {
			continue
		}
		foundActors[authored.Name] = true
		if got := part.At(0).Scale; got != 1e-6 {
			t.Fatalf("%s has model scale %g, want 1e-6", authored.Name, got)
		}
	}
	if len(foundActors) != 12 {
		t.Fatalf("found geometry for %d authored flyers", len(foundActors))
	}
	given.said.renderer, given.onGPU = true, true
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "requires the CPU renderer") {
		t.Fatalf("body-attached flock asked for GPU: %v", err)
	}
}

func TestBodyAttachedFlockRefusesAnUnattachedPlacement(t *testing.T) {
	data, err := os.ReadFile(capricaFlockSet)
	if err != nil {
		t.Fatal(err)
	}
	source := strings.Replace(string(data), "flyer-01: {body: azure, recipe:", "flyer-01: {recipe:", 1)
	read, err := set.Read(capricaFlockSet, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet, given.camera = capricaFlockSet, &read, "azure-flock"
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "only body-attached things") {
		t.Fatalf("mixed attachment route: %v", err)
	}
}
