package session

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestFlatTextStagesGlyphsAndPublishesItsBaseline(t *testing.T) {
	read := readPositionSet(t, `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: letters
  setting: space
  light: none
  film: {width: 80, height: 60, rays: 1}
  cameras: {front: {location: {at: [0,-6,2]}, orientation: {look_at: [0,0,1]}}}
  set:
    texts:
      sign: {words: TIDE, font: go, size: 0.8, depth: 0.1, east: 2, north: 4, up: 1}
  world: {unit: 2}
`)
	done := stagedWorld(read, asked{})
	if done.err != nil || len(done.world.Things) != 4 {
		t.Fatalf("world-only lettering: %+v", done)
	}
	stage := &staging{world: thing.NewWorld(), places: map[string]maths.Vec{}}
	if err := stage.afloat(read); err != nil {
		t.Fatal(err)
	}
	if len(stage.world.Things) != 4 || stage.places["sign"] != maths.V(2, 1, -4) {
		t.Fatal("the flat stage lost the glyphs or their baseline")
	}
}
