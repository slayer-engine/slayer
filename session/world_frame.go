package session

import (
	"fmt"

	"github.com/slayer-engine/slayer/set"
)

// Keep the camera-relative route limited to the world builders whose positions
// take the same translation. Features with their own placement or coordinate
// contracts need explicit support before joining this route.
func refuseBodyLocalWorld(read set.Set, world set.World, given asked) error {
	switch {
	case !read.InSpace():
		return fmt.Errorf("body-local camera requires scene.setting space")
	case given.cameraPath:
		return fmt.Errorf("body-local camera requires a fixed job camera")
	case read.Light() == "moon" || len(read.FlatAir()) != 0:
		return fmt.Errorf("body-local camera does not support session Moon lighting or flat air")
	}
	for _, key := range world.Order() {
		switch key {
		case "unit", "sky", "bodies", "binaries", "materials", "boxes",
			"spheres", "lamps", "spots", "suns", "floods", "wisps", "cloud-decks", "relief-patches":
		default:
			return fmt.Errorf("body-local camera does not support world.%s", key)
		}
	}
	return nil
}

// Body-attached decks are proved through CPU transport. The GPU's scene-wide
// float32 coordinates can collapse distant bounds in ordinary system views.
func refuseAttachedCloudDecks(read set.Set, given asked) error {
	world, has := read.World()
	if !has {
		return nil
	}
	for _, deck := range world.CloudDecks() {
		if deck.Body() == "" {
			continue
		}
		if !read.InSpace() || !worldOnly(read) {
			return fmt.Errorf("%s: cloud deck %s: body attachment requires a world-only space set", given.set, deck.Name())
		}
		if given.onGPU {
			return fmt.Errorf("%s: cloud deck %s: body attachment currently requires the CPU renderer", given.set, deck.Name())
		}
	}
	return nil
}

// refuseEpochAttachment enforces the fixed-epoch limits of body-attached views.
func refuseEpochAttachment(read set.Set, given asked) error {
	kind := ""
	if read.UsesOrbitingAttachment(given.camera) {
		kind = "orbiting body attachment"
	} else if read.UsesSurfaceFrame() {
		kind = "surface frame attachment"
	}
	world, _ := read.World()
	if len(world.ReliefPatches()) > 0 {
		if !read.InSpace() || !worldOnly(read) {
			return fmt.Errorf("%s: relief patches require a world-only space set", given.set)
		}
		kind = "relief patch attachment"
	}
	if kind == "" {
		return nil
	}
	switch {
	case given.at != 0 || given.movingClock || given.cameraPath:
		return fmt.Errorf("%s: %s requires a fixed still at scene time zero, without a shutter", given.set, kind)
	case given.onGPU:
		return fmt.Errorf("%s: %s currently requires the CPU renderer", given.set, kind)
	default:
		return nil
	}
}

// refuseAttachedBoxes checks which attached boxes the requested scene mode can stage.
func refuseAttachedBoxes(read set.Set, given asked) error {
	world, _ := read.World()
	for _, box := range world.Boxes() {
		if box.Body() == "" {
			continue
		}
		switch {
		case !read.InSpace() || !worldOnly(read):
			return fmt.Errorf("%s: box %s: body attachment requires a world-only space set", given.set, box.Name())
		case given.onGPU:
			return fmt.Errorf("%s: box %s: body attachment currently requires the CPU renderer", given.set, box.Name())
		}
	}
	return nil
}
