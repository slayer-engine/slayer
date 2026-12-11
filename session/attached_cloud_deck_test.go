package session

import (
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/set"
)

const capricaCloudSet = "testdata/caprica-flock.yaml"

func TestAzureAttachedDeckSharesTheSystemAcrossCameraScales(t *testing.T) {
	data, err := os.ReadFile(capricaCloudSet)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(capricaCloudSet, data)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet = capricaCloudSet, &read
	var nearBase, nearEyeShift maths.Vec
	for _, camera := range []string{"azure-cloud-level", "transfer"} {
		t.Run(camera, func(t *testing.T) {
			given.camera = camera
			world, _, framed, err := staged(given)
			if err != nil {
				t.Fatal(err)
			}
			deckCount := 0
			if len(world.Things) == 0 || len(world.Lamps) < 3 {
				t.Fatalf("camera %s lost system geometry or binary lighting", camera)
			}
			for _, volume := range world.Volumes {
				if volume.Material.Name != "azure-cloud-bank" {
					continue
				}
				deckCount++
				pose := volume.At(0)
				if pose.Scale != 1e-6 || volume.Medium.Bounds().Max.Y != 1800 {
					t.Fatalf("world scale %g, local cloud bounds %v", pose.Scale, volume.Medium.Bounds())
				}
				if camera == "azure-cloud-level" {
					want := maths.V(-7500, -2525, 1400).Scale(1e-6)
					if framed.eye.Origin != (maths.Vec{}) || pose.Origin.Sub(want).Len() > 1e-9 {
						t.Fatalf("camera-relative eye %v, cloud base %v, want %v", framed.eye.Origin, pose.Origin, want)
					}
					nearBase = pose.Origin
					_, nearEyeShift, _, _ = read.FramedWorldShot(camera)
				} else if pose.Origin.Add(nearEyeShift).Sub(nearBase).Len() > 1e-9 {
					t.Fatalf("global cloud translated to %v, want %v", pose.Origin.Add(nearEyeShift), nearBase)
				}
			}
			if deckCount != 1 {
				t.Fatalf("staged %d copies of the deck", deckCount)
			}
		})
	}
	given.onGPU, given.said.renderer = true, true
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "requires the CPU renderer") {
		t.Fatalf("body-attached cloud asked for GPU: %v", err)
	}
}
