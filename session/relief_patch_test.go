package session

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
)

func TestReliefStagesTheCityAndExistingActors(t *testing.T) {
	const path = "testdata/caprica-relief.yaml"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := set.Read(path, data)
	if err != nil {
		t.Fatal(err)
	}
	given := usualAsked()
	given.set, given.preparedSet, given.camera = path, &read, "site-trial-relief-view"
	world, _, framed, err := staged(given)
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"caprica-city-01", "flyer-12", "site-trial-graded-city"} {
		if _, has := framed.authoredOrigins[old]; !has {
			t.Fatalf("original or new actor %q missing from staged scene", old)
		}
	}
	var relief *thing.Thing
	var city []*thing.Thing
	for _, part := range world.Things {
		author, _ := world.AuthorOf(part)
		switch author.Name {
		case "site-trial-sampled-relief":
			relief = part
		case "site-trial-graded-city":
			city = append(city, part)
		}
	}
	if relief == nil || len(city) == 0 {
		t.Fatal("sampled mesh or city geometry missing")
	}
	land := relief.Shape.(*mesh.Mesh)
	lowest := math.Inf(1)
	for _, part := range city {
		pose, bounds := part.At(0), part.Shape.Bounds()
		up := pose.Orientation.Out(maths.YAxis)
		for _, x := range []float64{bounds.Min.X, bounds.Max.X} {
			for _, z := range []float64{bounds.Min.Z, bounds.Max.Z} {
				base := pose.Out(maths.V(x, bounds.Min.Y, z))
				ray := relief.At(0).RayIn(maths.NewRay(base.Add(up.Scale(.001)), up.Neg()))
				distance, has := land.Hit(ray, 0, 2000)
				if !has {
					t.Fatal("the staged city extends over a hole in the sampled relief")
				}
				gap := distance - 1000 // metre mesh, million-metre scene.
				if gap < -.02 {
					t.Fatalf("a city part extends below its grade by %.5f m", -gap)
				}
				lowest = min(lowest, gap)
			}
		}
	}
	if math.Abs(lowest) > .02 {
		t.Fatalf("the city base misses its grade by %.5f m", lowest)
	}
	given.at = time.Second
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "scene time zero") {
		t.Fatalf("nonzero time returned %v", err)
	}
	given.at, given.onGPU = 0, true
	if _, _, _, err := staged(given); err == nil || !strings.Contains(err.Error(), "CPU renderer") {
		t.Fatalf("GPU returned %v", err)
	}
}
