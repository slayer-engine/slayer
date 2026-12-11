package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/slayer/session/placement"
)

func TestFindplaceCityFootprint(t *testing.T) {
	plan := cityPlan{Kind: "city-clustered-10000", Patch: cityPatch{Step: 2000}}
	search, radius, err := cityFootprintFor(plan)
	if err != nil || radius <= 2000 || search.FootprintCells < 2 {
		t.Fatalf("constructor footprint: radius %g, %+v: %v", radius, search, err)
	}
	plan.Search = terrain.CitySearch{FootprintCells: 1}
	if _, _, err := cityFootprintFor(plan); err == nil || !strings.Contains(err.Error(), "at least") {
		t.Fatalf("undersized footprint: %v", err)
	}
	plan.Kind = "cobble"
	if _, _, err := cityFootprintFor(plan); err == nil || !strings.Contains(err.Error(), "city_kind") {
		t.Fatalf("unsupported constructor: %v", err)
	}
}

func TestFindplaceSamplesTheCapricaPlan(t *testing.T) {
	const file = "../../../testdata/caprica-binary/caprica-city-site-plan.json"
	bytes, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var plan cityPlan
	if err := json.Unmarshal(bytes, &plan); err != nil {
		t.Fatal(err)
	}
	made, err := planCitySites(plan, filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	if made.Sites.Selected != plan.Search.Requested || len(made.Sites.Assigned) != 1 ||
		made.Sites.Assigned[0].East != -7369 || len(made.TerrainAnchors) != plan.Search.Requested {
		t.Fatalf("selected %d, assigned %+v, anchors %d", made.Sites.Selected, made.Sites.Assigned, len(made.TerrainAnchors))
	}
	if len(made.Grid.Heights) != plan.Patch.Down || len(made.Grid.Heights[0]) != plan.Patch.Across ||
		made.SourceDigest == "" || made.WindowDigest == "" || !strings.HasPrefix(made.Attachment, "unsupported:") {
		t.Fatal("planner omitted the reproducibility data or misidentified its anchors")
	}
}

func TestFindplaceReceiptUsesDecimalTextForFullWidthSeeds(t *testing.T) {
	const (
		searchSeed    = 18446744073709551615
		effectiveSeed = 11821375773251489540
	)
	search := terrain.CitySearch{Seed: searchSeed}
	report := cityPlanReport{
		Plan:            cityPlan{Search: search},
		Sites:           terrain.CitySiteReport{Settings: search},
		TerrainSeed:     searchSeed,
		SourceSceneSeed: 271,
		PlatformTrial:   []cityPlatform{{ObjectSeed: 307442700, ConstructionSeed: effectiveSeed}},
		ReliefTrial:     &reliefTrial{Grade: &reliefGrade{ObjectSeed: 307442700, ConstructionSeed: effectiveSeed}},
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var read struct {
		Plan            struct{ Search map[string]any }
		Sites           struct{ Settings map[string]any }
		TerrainSeed     any              `json:"terrain_seed"`
		SourceSceneSeed any              `json:"source_scene_seed"`
		PlatformTrial   []map[string]any `json:"platform_trial"`
		ReliefTrial     struct {
			CutFill map[string]any `json:"cut_fill"`
		} `json:"relief_trial"`
	}
	if err := json.Unmarshal(raw, &read); err != nil {
		t.Fatal(err)
	}
	if read.Plan.Search["seed"] != "18446744073709551615" ||
		read.Sites.Settings["seed"] != "18446744073709551615" ||
		read.TerrainSeed != "18446744073709551615" || read.SourceSceneSeed != "271" ||
		len(read.PlatformTrial) != 1 ||
		read.PlatformTrial[0]["effective_constructor_seed"] != "11821375773251489540" ||
		read.PlatformTrial[0]["object_seed"] != float64(307442700) ||
		read.ReliefTrial.CutFill["effective_constructor_seed"] != "11821375773251489540" ||
		read.ReliefTrial.CutFill["object_seed"] != float64(307442700) {
		t.Fatalf("receipt does not preserve the full-width seeds as decimal text: %s", raw)
	}
}

func TestFindplacePlatformPlanReproducesTheSharedSystem(t *testing.T) {
	const folder = "../../../testdata/caprica-binary"
	planBytes, err := os.ReadFile(filepath.Join(folder, "caprica-city-platform-plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(folder, "working-system-city-platforms.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var plan cityPlan
	if err := json.Unmarshal(planBytes, &plan); err != nil {
		t.Fatal(err)
	}
	made, err := planCitySites(plan, folder)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(made.platformDocument, want) || made.PlatformSetDigest != fmt.Sprintf("%x", sha256.Sum256(want)) {
		t.Fatal("the trial plan did not reproduce the committed set and digest")
	}
	if len(made.PlatformTrial) != 2 {
		t.Fatalf("made %d platforms, want two", len(made.PlatformTrial))
	}
	explicit := made.PlatformTrial[1]
	if explicit.Assigned != "author-town" || explicit.Site.East != -7369 || explicit.Site.North != 69 ||
		explicit.Elevation != 38.5 || !slices.Contains(explicit.Warnings, "wet_footprint") {
		t.Fatalf("lost the exact wet-warning assignment: %+v", explicit)
	}
	for _, city := range made.PlatformTrial {
		if want := placement.Seed(made.SourceSceneSeed, int(city.ObjectSeed)); city.ConstructionSeed != want {
			t.Fatalf("effective constructor seed: got %d, want %d", city.ConstructionSeed, want)
		}
	}
	if made.PlatformTrial[0].Candidate == nil || made.PlatformTrial[0].Frame.Up == ([3]float64{}) {
		t.Fatalf("missing generated site provenance: %+v", made.PlatformTrial[0])
	}
}
