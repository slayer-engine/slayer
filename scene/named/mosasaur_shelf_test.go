package named

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/hanauma"
)

func TestMosasaurShelfAnchorsAndAnimatesKelp(t *testing.T) {
	bed, err := hanauma.SurveyedBed()
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	move, err := stageReefBed(world, bed, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(world.Things) != len(shelfRubble)+1 {
		t.Fatalf("expected surveyed bed and %d stones, got %d things",
			len(shelfRubble), len(world.Things))
	}
	first, err := move(0)
	if err != nil {
		t.Fatal(err)
	}
	next, err := move(time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) == 0 || len(first) != len(next) {
		t.Fatalf("kelp parts changed from %d to %d", len(first), len(next))
	}
	changed := false
	for index, part := range first {
		root := part.At(0).Origin
		if root != next[index].At(0).Origin {
			t.Fatalf("part %d moved its root", index)
		}
		bottom, err := shelfRoot(bed, shelfSite{x: root.X, z: root.Z})
		if err != nil || root.Sub(bottom).Len() > .03 {
			t.Fatalf("part %d at %v has bed %v (%v)", index, root, bottom, err)
		}
		changed = changed || part.Shape.Bounds() != next[index].Shape.Bounds()
	}
	if !changed {
		t.Fatal("kelp envelope did not move over one second")
	}
}

func TestMosasaurShelfWaveClockAndFlatControl(t *testing.T) {
	probe := maths.V(2.75, 0, -1.8)
	for _, flat := range []bool{false, true} {
		water := reefWaveState{flat: flat, earth: true}
		first, err := water.surface(0)
		if err != nil {
			t.Fatal(err)
		}
		next, err := water.surface(time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if equal := first.Normal(probe) == next.Normal(probe); equal != flat {
			t.Fatalf("flat=%v has normals %v then %v", flat, first.Normal(probe), next.Normal(probe))
		}
	}
}

func TestMosasaurFishSwimAlongTheirRoutes(t *testing.T) {
	check := func(name string, centre func(float64) (maths.Vec, maths.Orientation)) {
		t.Helper()
		for _, at := range []float64{.15, .9, 1.8, 2.7} {
			const step = .0001
			before, _ := centre(at - step)
			after, _ := centre(at + step)
			_, heading := centre(at)
			want := after.Sub(before).Unit()
			if got := heading.Out(maths.XAxis); got.Dot(want) < .99999 {
				t.Errorf("%s at %.2f s: facing %v along tangent %v", name, at, got, want)
			}
		}
	}
	check("pilot shoal", reefPilotSchoolRoute)
	for _, school := range shelfSchools {
		check(school.species, func(at float64) (maths.Vec, maths.Orientation) {
			place := school.placement(at)
			return place.Origin, place.Orientation
		})
	}
}
