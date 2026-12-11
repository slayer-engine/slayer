package set_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/sources"
)

func TestTidalBasinSceneReadsWithPinnedTerrain(t *testing.T) {
	file := movedSet(t, "tidal-basin/spring.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := set.Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	ground, found := scene.Ground()
	if !found || ground.From() != "dcgis-tidal-basin-dtm-2024" {
		t.Fatal("missing the Tidal Basin lidar pin")
	}
	requireScenePins(t, filepath.Join(filepath.Dir(file), "sources.yaml"), ground.From())
	_, layers, covered := ground.Cover()
	if !covered || len(layers) != 3 || layers[1].Mottle().ReliefM <= 0 || len(layers[2].Strips()) < 300 {
		t.Fatal("missing the authored turf relief or the dirt path strips")
	}
	kinds := make(map[string]int)
	for _, placed := range scene.Things() {
		kinds[placed.Kind()]++
	}
	if kinds["jefferson-memorial"] != 1 || kinds["mlk-memorial"] != 1 || kinds["washington-monument"] != 1 ||
		kinds["yoshino-cherry"] != 1515 || kinds["basin-meadow"] < 50 || kinds["american-elm"] < 90 || kinds["basin-fine-turf"] < 400 || kinds["fallen-cherry-petals"] < 500 {
		t.Fatalf("missing parts of the scene: %v", kinds)
	}
}

// requireScenePins checks a moved scene's manifest without fetching its datasets.
func requireScenePins(t *testing.T, manifest string, keys ...string) {
	t.Helper()
	catalogue, err := sources.Read(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if entry, found := catalogue.Find(key); !found || !entry.Pinned() {
			t.Errorf("%s does not pin %s", manifest, key)
		}
	}
}
