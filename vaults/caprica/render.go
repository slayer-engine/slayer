package caprica

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/slayer/set"
)

// checkRenderSource limits rendering to the staging route whose authored
// inputs can be supplied by the virtual tree. Other routes can open their
// own files during staging, after the set and its recipes have been read.
func checkRenderSource(scene set.Set, camera string, native bool) error {
	_, there := scene.World()
	_, ground := scene.Ground()
	_, planet := scene.Planet()
	_, air := scene.GroundlessAir()
	if native && !scene.InSpace() {
		if !there || scene.InSpace() || !ground || planet || air || scene.Light() != "sun" {
			return fmt.Errorf("native Vaults view needs terrain and a local daylight world")
		}
	} else if !there || !scene.InSpace() || ground || planet || air || scene.Light() != "none" {
		return fmt.Errorf("draw with Vaults requires a space world with light: none and no terrain, separate planet or groundless air")
	}
	if _, hud := scene.HudOf(); hud || len(scene.Texts()) > 0 || len(scene.Stands()) > 0 {
		return fmt.Errorf("draw with Vaults does not support HUD themes, set text or stands")
	}
	attached, local := false, false
	for _, actor := range scene.Things() {
		attached = attached || actor.Body() != ""
		local = local || actor.Body() == ""
		recipe, _ := scene.Recipe(actor.Recipe())
		if recipe.Script() != "" {
			return fmt.Errorf("draw with Vaults does not support scripted recipe %q", actor.Recipe())
		}
	}
	if scene.InSpace() && attached && local {
		return fmt.Errorf("draw with Vaults cannot mix body-attached and local things")
	}
	if !slices.Contains(scene.Cameras(), camera) {
		return fmt.Errorf("draw with Vaults view refers to absent set camera %q", camera)
	}
	return nil
}
