package caprica

import (
	"os"
	"slices"
	"testing"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults/authoring"
)

func TestTidalBasinBundleSelectsTheNativeViews(t *testing.T) {
	file, err := os.Open(movedSet(t, "tidal-basin/tidal-basin.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	type view struct {
		name, camera string
		asset        authoring.AssetPath
	}
	views := []view{
		{"spring-afternoon", "washington-across", "spring-afternoon.yaml"},
		{"autumn-grove", "cherry-bower", "autumn.yaml"},
		{"winter-washington-lights", "washington-lights", "winter.yaml"},
		{"winter-washington-recess", "washington-recess", "winter.yaml"},
		{"spring-washington-recess", "washington-recess", "spring.yaml"},
		{"winter-jefferson-reflection", "jefferson-reflection", "winter.yaml"},
		{"winter-jefferson-west", "jefferson-west-water", "winter.yaml"},
		{"dusk-jefferson-reflection", "jefferson-reflection", "winter-dusk.yaml"},
		{"dusk-jefferson-west", "jefferson-west-water", "winter-dusk.yaml"},
	}
	for season, asset := range map[string]authoring.AssetPath{
		"spring": "spring.yaml", "fall": "autumn.yaml", "winter": "winter.yaml",
	} {
		for name, camera := range map[string]string{
			"seawall": "seawall-arbor", "grove": "grove-footpath",
			"elm": "elm-study", "lawn": "fine-turf", "fisheye": "seawall-fisheye",
			"across": "washington-across", "bower": "cherry-bower", "memorial": "north-portico",
		} {
			views = append(views, view{season + "-" + name, camera, asset})
		}
	}
	scenes := make(map[authoring.AssetPath]set.Set)
	for _, view := range views {
		entry := doc.Cameras[view.name]
		if entry.Name != view.camera || entry.Scene != view.asset {
			t.Fatalf("%s does not select %s in %s", view.name, view.camera, view.asset)
		}
		scene, loaded := scenes[view.asset]
		if !loaded {
			var err error
			scene, _, _, err = RenderSource(doc, view.name)
			if err != nil {
				t.Fatal(err)
			}
			ground, exists := scene.Ground()
			if !exists || len(ground.Catalogue()) == 0 || len(scene.ImportSources()) != 1 {
				t.Fatalf("%s did not retain its terrain pin and masonry", view.name)
			}
			found := false
			for _, actor := range scene.Things() {
				if actor.Name() == "Washington Monument" {
					angle, set := actor.Heading()
					found = set && angle == 0
					break
				}
			}
			if !found {
				t.Fatalf("%s has no grid-aligned monument", view.name)
			}
			if view.asset == "winter.yaml" || view.asset == "winter-dusk.yaml" {
				sun, has := scene.Sunlit()
				if !has || !sun.Down() {
					t.Fatalf("%s stages direct sunlight in a night study", view.name)
				}
			}
			scenes[view.asset] = scene
		}
		if !slices.Contains(scene.Cameras(), view.camera) {
			t.Fatalf("%s did not retain its native camera", view.name)
		}
	}
}

func TestTidalBasinJeffersonSeasonsSelectEveningScenes(t *testing.T) {
	file, err := os.Open(movedSet(t, "tidal-basin/jefferson-seasons.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, season := range []string{"spring", "fall"} {
		for _, phase := range []string{"blue-hour", "night"} {
			asset := authoring.AssetPath(season + "-" + phase + ".yaml")
			views := map[string]string{"blue-hour": "jefferson-reflection"}
			if phase == "night" {
				views = map[string]string{
					"reflection": "jefferson-reflection", "portico": "north-portico", "west": "jefferson-west-water",
				}
			}
			var scene set.Set
			var loaded bool
			for name, native := range views {
				alias := season + "-" + name
				entry := doc.Cameras[alias]
				if entry.Scene != asset || entry.Name != native {
					t.Fatalf("%s did not retain its scene and camera", alias)
				}
				if !loaded {
					scene, _, _, err = RenderSource(doc, alias)
					if err != nil {
						t.Fatal(err)
					}
					loaded = true
				}
				if !slices.Contains(scene.Cameras(), native) {
					t.Fatalf("%s did not retain its native camera", alias)
				}
			}
			sun, hasSun := scene.Sunlit()
			world, hasWorld := scene.World()
			if !hasSun || !sun.Down() || !hasWorld || len(world.Spots()) == 0 {
				t.Fatalf("%s did not retain its after-sunset lighting", asset)
			}
		}
	}
}

func TestTidalBasinGoldenHourRetainsTheViewsAndLowSun(t *testing.T) {
	file, err := os.Open(movedSet(t, "tidal-basin/tidal-basin-golden-hour.yaz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	doc, err := decodeOpen(file)
	if err != nil {
		t.Fatal(err)
	}
	scene, _, _, err := RenderSource(doc, "morning-fisheye")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"seawall": "seawall-arbor", "grove": "grove-footpath", "elm": "elm-study", "lawn": "fine-turf",
		"fisheye": "seawall-fisheye", "across": "washington-across", "bower": "cherry-bower", "memorial": "north-portico",
		"jefferson-reflection": "jefferson-reflection", "jefferson-west": "jefferson-west-water",
	}
	for shot, camera := range want {
		view := doc.Cameras["morning-"+shot]
		if view.Scene != doc.Scene || view.Name != camera || !slices.Contains(scene.Cameras(), camera) {
			t.Fatalf("golden hour did not retain %s as %s", shot, camera)
		}
	}
	sun, has := scene.Sunlit()
	_, altitude := sun.Where()
	if !has || !(altitude > 0 && altitude < 10) {
		t.Fatalf("golden-hour sun altitude is %g degrees", altitude)
	}
	world, _ := scene.World()
	sky, _ := world.Sky()
	if len(sky.Clouds()) < 25 {
		t.Fatal("golden-hour scene lost its cloud banks")
	}
}
