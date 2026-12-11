package named

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/hanauma"
)

func TestReefVentStartsOnOutcropAndRises(t *testing.T) {
	bed, err := hanauma.SurveyedBed()
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	empty := func(time.Duration) ([]thing.Thing, error) { return nil, nil }
	if _, err = stageReefShoulder(world, bed, empty); err != nil {
		t.Fatal(err)
	}
	mouth, err := reefVentMouth(world.Things)
	if err != nil {
		t.Fatal(err)
	}
	floor, err := shelfRoot(bed, shelfSite{x: mouth.X, z: mouth.Z})
	if err != nil {
		t.Fatal(err)
	}
	if mouth.Y <= floor.Y || mouth.Y >= -8 {
		t.Fatalf("vent mouth %v, floor %v", mouth, floor)
	}
	move, err := stageReefVent(world.Things, empty)
	if err != nil {
		t.Fatal(err)
	}
	a, err := move(0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := move(time.Second / 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 1 || len(b) != 1 || a[0].At(0).Origin != mouth || b[0].At(0).Origin != mouth || a[0].Material.Through != 0 {
		t.Fatal("vent anchor or optical contract changed")
	}
	heights := map[float64]float64{}
	for _, v := range a[0].Shape.(*shape.MeshGroup).Members() {
		heights[v.Space.Scale] = v.Space.Origin.Y
	}
	rising := 0
	for _, v := range b[0].Shape.(*shape.MeshGroup).Members() {
		y, found := heights[v.Space.Scale]
		if !found {
			t.Fatal("lost bubble radius class")
		}
		if v.Space.Origin.Y > y {
			rising++
		}
	}
	// A bubble that reaches the top re-enters at the vent mouth.
	if rising*10 < 9*len(heights) {
		t.Fatalf("only %d of %d bubbles rose", rising, len(heights))
	}
	t.Logf("vent mouth %v; floor elevation %.3f m; %d of %d bubbles rose in 250 ms", mouth, floor.Y, rising, len(heights))
}
