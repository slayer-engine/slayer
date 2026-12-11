package gpu

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

func TestGroundCoverEncodesSlopeAwarePaint(t *testing.T) {
	cover := texture.NewCover(maths.Grey(0.2), 0)
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Plane{},
		Material: &thing.Material{Name: "ground cover", Texture: cover}})
	if err := newScene().things(world, 0); err != nil {
		t.Fatalf("ground cover: %v", err)
	}
}

// Anti: another painted material is not refused for being painted.
func TestAnotherPaintedMaterialIsNotRefusedAsAGroundCover(t *testing.T) {
	world := thing.NewWorld()
	dark := maths.Grey(0.2)
	light := maths.Grey(0.8)
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: &thing.Material{
		Name: "checked", Texture: texture.Checker(1, dark,
			light)}})
	err := newScene().things(world, 0)
	if err != nil && strings.Contains(err.Error(), "ground cover") {
		t.Fatalf("a checkered plane was refused as a ground cover: %v", err)
	}
}
