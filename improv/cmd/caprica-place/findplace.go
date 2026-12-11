package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/scene/generate"
	"github.com/slayer-engine/slayer/scene/world"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

type cityPlan struct {
	Set       string             `json:"set_file"`
	Body      string             `json:"body"`
	Kind      string             `json:"city_kind"`
	Patch     cityPatch          `json:"patch"`
	Search    terrain.CitySearch `json:"search"`
	Platforms *cityPlatformPlan  `json:"platform_trial,omitempty"`
	Relief    *reliefTrialPlan   `json:"relief_trial,omitempty"`
}

type cityPatch struct {
	Latitude  float64 `json:"latitude_degrees"`
	Longitude float64 `json:"longitude_degrees"`
	Across    int     `json:"across"`
	Down      int     `json:"down"`
	Step      float64 `json:"step_m"`
	Amplitude float64 `json:"relief_amplitude_m"`
}

type cityTerrainAnchor struct {
	Rank      int        `json:"selection_rank"`
	Candidate int        `json:"draw"`
	BodyUp    [3]float64 `json:"unrotated_body_up_xyz"`
	Position  [3]float64 `json:"unrotated_body_xyz_m"`
	ModelSeed uint64     `json:"constructor_seed"`
}

type cityGridReceipt struct {
	West    float64     `json:"west_m"`
	North   float64     `json:"north_m"`
	Step    float64     `json:"step_m"`
	Heights [][]float64 `json:"heights_m_north_to_south_west_to_east"`
}

type cityExecutable struct {
	Build    string `json:"game_build,omitempty"`
	Revision string `json:"vcs_revision,omitempty"`
	Modified *bool  `json:"vcs_modified,omitempty"`
}

type cityPlanReport struct {
	Executable        cityExecutable         `json:"executable"`
	Grid              cityGridReceipt        `json:"terrain_window"`
	Plan              cityPlan               `json:"plan"`
	SourceDigest      string                 `json:"set_sha256"`
	WindowDigest      string                 `json:"terrain_window_sha256"`
	BodyRadius        float64                `json:"body_radius_m"`
	TerrainSeed       uint64                 `json:"terrain_seed,string"`
	SourceSceneSeed   uint64                 `json:"source_scene_seed,string"`
	NominalRadius     float64                `json:"nominal_city_grid_radius_m"`
	Attachment        string                 `json:"render_attachment"`
	TerrainDetail     int                    `json:"terrain_detail"`
	Sites             terrain.CitySiteReport `json:"sites"`
	TerrainAnchors    []cityTerrainAnchor    `json:"generated_terrain_anchors"`
	PlatformTrial     []cityPlatform         `json:"platform_trial,omitempty"`
	PlatformSetDigest string                 `json:"platform_set_sha256,omitempty"`
	platformDocument  []byte
	ReliefTrial       *reliefTrial `json:"relief_trial,omitempty"`
	ReliefSetDigest   string       `json:"relief_set_sha256,omitempty"`
	reliefDocument    []byte
}

// addFindplaceVerb registers the city site planning command and its output options.
func addFindplaceVerb(made *pzm.Tool, facts verb.Facts) {
	made.Verb("findplace", verb.NoShort, "report candidate city sites on a generated planet",
		"findplace PLAN.json [--format json|platform-set|relief-set]\n\nPlan city sites from a spherical terrain window. Opt in to export a derived set with artificial platforms or sampled relief.",
		"Example_findplace", facts, findplace,
		pzm.Value("format", verb.NoShort, "output JSON, an artificial platform set, or a sampled relief set"))
}

// findplace reads a city plan and writes its evaluated candidates and optional scene.
func findplace(call pzm.Call) error {
	args := call.Args()
	if len(args) != 1 {
		return fmt.Errorf("findplace requires one JSON plan")
	}
	input, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer input.Close()
	var plan cityPlan
	decoder := json.NewDecoder(io.LimitReader(input, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&plan); err != nil {
		return fmt.Errorf("read city plan: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("city plan must contain one JSON object")
	}
	report, err := planCitySites(plan, filepath.Dir(args[0]))
	if err != nil {
		return err
	}
	switch call.Value("format") {
	case "", "json":
		encoder := json.NewEncoder(call.Out())
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	case "platform-set":
		if report.platformDocument == nil {
			return fmt.Errorf("platform-set requires an explicit platform_trial in the plan")
		}
		_, err := call.Out().Write(report.platformDocument)
		return err
	case "relief-set":
		if report.reliefDocument == nil {
			return fmt.Errorf("relief-set requires an explicit relief_trial in the plan")
		}
		_, err := call.Out().Write(report.reliefDocument)
		return err
	default:
		return fmt.Errorf("--format takes json, platform-set or relief-set")
	}
}

// planCitySites checks the requested plan and applies the selected terrain and site methods.
func planCitySites(plan cityPlan, base string) (*cityPlanReport, error) {
	if plan.Platforms != nil && plan.Relief != nil {
		return nil, fmt.Errorf("choose either a platform trial or a relief trial")
	}
	if strings.TrimSpace(plan.Set) == "" || strings.TrimSpace(plan.Body) == "" {
		return nil, fmt.Errorf("city plan requires set_file and body")
	}
	path := plan.Set
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	read, err := set.Read(path, bytes)
	if err != nil {
		return nil, err
	}
	placed, has := read.World()
	if !has {
		return nil, fmt.Errorf("city plan names a set without a world")
	}
	if (plan.Platforms != nil || plan.Relief != nil) && !read.HasSeed() {
		return nil, fmt.Errorf("placement trials require the source set's explicit scene seed")
	}
	for _, body := range placed.Bodies() {
		if body.Name() == plan.Body {
			report, err := sampleCityTerrain(placed, body, plan, read.Seed())
			if err != nil {
				return nil, err
			}
			report.SourceDigest = fmt.Sprintf("%x", sha256.Sum256(bytes))
			if plan.Platforms != nil {
				report.platformDocument, err = platformSet(bytes, *report)
				if err != nil {
					return nil, err
				}
				report.PlatformSetDigest = fmt.Sprintf("%x", sha256.Sum256(report.platformDocument))
				if _, err := set.Read(path, report.platformDocument); err != nil {
					return nil, fmt.Errorf("generated platform set: %w", err)
				}
			}
			if plan.Relief != nil {
				report.reliefDocument, err = reliefSet(bytes, *report)
				if err != nil {
					return nil, err
				}
				report.ReliefSetDigest = fmt.Sprintf("%x", sha256.Sum256(report.reliefDocument))
				if _, err := set.Read(path, report.reliefDocument); err != nil {
					return nil, fmt.Errorf("generated relief set: %w", err)
				}
			}
			return report, nil
		}
	}
	return nil, fmt.Errorf("world has no body %q", plan.Body)
}

// sampleCityTerrain samples the authored body’s terrain for site evaluation.
func sampleCityTerrain(placed set.World, authored set.Body, plan cityPlan, sceneSeed uint64) (*cityPlanReport, error) {
	planet, generated := authored.Generated()
	if !generated {
		return nil, fmt.Errorf("city planning requires a generated rocky body")
	}
	if authored.Circles() != "" {
		resolved, _, err := placed.DropOrbit(authored, maths.Vec{})
		if err != nil {
			return nil, err
		}
		planet = resolved
	}
	body, err := generate.Make(planet)
	if err != nil {
		return nil, err
	}
	radius := body.Radius() * 1000
	if native, sized := authored.Radius(); sized {
		radius = native * placed.Unit()
	}
	patch := plan.Patch
	if err := patch.check(radius); err != nil {
		return nil, err
	}
	search, footprint, err := cityFootprintFor(plan)
	if err != nil {
		return nil, err
	}
	ground, err := body.World(authored.Detail())
	if err != nil {
		return nil, err
	}
	field, err := world.NewRelief(ground, radius, patch.Amplitude, patch.Step/radius)
	if err != nil {
		return nil, err
	}
	halfX := float64(patch.Across-1) * patch.Step / 2
	halfY := float64(patch.Down-1) * patch.Step / 2
	grid, err := terrain.BuildWindow(-halfX, halfY, patch.Across, patch.Down, patch.Step,
		func(column, row int) (float64, error) {
			return field.Height(patch.direction(radius, float64(column)*patch.Step-halfX, halfY-float64(row)*patch.Step))
		})
	if err != nil {
		return nil, err
	}
	report, err := terrain.FindCitySites(grid, search)
	if err != nil {
		return nil, err
	}
	made := cityPlanReport{Plan: plan, BodyRadius: radius, TerrainSeed: ground.Seed, SourceSceneSeed: sceneSeed,
		Executable: cityBuild(), Grid: cityWindow(grid, -halfX, halfY),
		TerrainDetail: authored.Detail(), WindowDigest: fmt.Sprintf("%x", sha256.Sum256(grid.Bytes())), Sites: report,
		NominalRadius:  footprint,
		Attachment:     "unsupported: terrain anchors use unrotated body axes; the renderer needs a pose and a displaced local terrain surface",
		TerrainAnchors: make([]cityTerrainAnchor, report.Selected)}
	for _, site := range report.Candidates {
		if site.Rank == 0 {
			continue
		}
		dir := patch.direction(radius, site.East, site.North)
		at := dir.Scale(radius + site.Elevation)
		made.TerrainAnchors[site.Rank-1] = cityTerrainAnchor{Rank: site.Rank, Candidate: site.Draw,
			BodyUp: [3]float64{dir.X, dir.Y, dir.Z}, Position: [3]float64{at.X, at.Y, at.Z}, ModelSeed: site.ModelSeed}
	}
	if plan.Platforms != nil {
		orientation, err := stage.EpochBodyOrientation(placed, authored, body)
		if err != nil {
			return nil, err
		}
		centre, err := placed.AttachmentBodyCentre(authored.Name())
		if err != nil {
			return nil, err
		}
		made.PlatformTrial, err = trialPlatforms(made, orientation, centre, placed.Unit(), sceneSeed)
		if err != nil {
			return nil, err
		}
	}
	if plan.Relief != nil {
		orientation, err := stage.EpochBodyOrientation(placed, authored, body)
		if err != nil {
			return nil, err
		}
		centre, err := placed.AttachmentBodyCentre(authored.Name())
		if err != nil {
			return nil, err
		}
		made.Attachment = "sampled relief staged at fixed scene time zero"
		if plan.Relief.GradeCity {
			made.Attachment = "generated city grounded on sampled relief with explicit cut/fill at fixed scene time zero"
		}
		made.ReliefTrial, err = planReliefTrial(made, orientation, centre, placed.Unit())
		if err != nil {
			return nil, err
		}
	}
	return &made, nil
}

// cityBuild records the executable build and module revision with the plan.
func cityBuild() cityExecutable {
	made := cityExecutable{Build: build}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				made.Revision = setting.Value
			case "vcs.modified":
				modified := setting.Value == "true"
				made.Modified = &modified
			}
		}
	}
	return made
}

// cityWindow records the sampled terrain window and its coordinate origin.
func cityWindow(window terrain.Window, west, north float64) cityGridReceipt {
	across, down, step := window.Size()
	made := cityGridReceipt{West: west, North: north, Step: step, Heights: make([][]float64, down)}
	for row := range down {
		made.Heights[row] = make([]float64, across)
		for column := range across {
			made.Heights[row][column] = window.At(column, row)
		}
	}
	return made
}

// The configured square footprint must fit the nominal clustered-city
// grid at any heading. It is not a surveyed boundary of generated lots.
func cityFootprintFor(plan cityPlan) (terrain.CitySearch, float64, error) {
	search := plan.Search
	if plan.Kind != "city-clustered-10000" {
		return search, 0, fmt.Errorf("findplace only supports city_kind city-clustered-10000")
	}
	grid := manufacture.DefaultClusteredCity().Grid
	block := grid.BlockLength.InMetres()
	radius := math.Hypot(float64(grid.BlocksX)*block/2, float64(grid.BlocksZ)*block/2)
	needed := int(math.Ceil(radius / plan.Patch.Step))
	if needed > 8 {
		return search, 0, fmt.Errorf("city grid requires %d footprint cells; increase the terrain step or use a smaller city model", needed)
	}
	if search.FootprintCells == 0 {
		search.FootprintCells = needed
	}
	if search.FootprintCells < needed {
		return search, 0, fmt.Errorf("city grid requires at least %d footprint cells at the declared terrain step", needed)
	}
	return search, radius, nil
}

// check bounds relief patch dimensions against the reference sphere.
func (patch cityPatch) check(radius float64) error {
	if patch.Across < 2 || patch.Down < 2 || patch.Across > 128 || patch.Down > 128 ||
		!(patch.Step >= 1 && patch.Step <= radius/100) || !(patch.Amplitude > 0 && patch.Amplitude <= radius/100) ||
		!(patch.Latitude >= -90 && patch.Latitude <= 90 && patch.Longitude >= -180 && patch.Longitude <= 180) ||
		float64(max(patch.Across, patch.Down)-1)*patch.Step > radius/100 {
		return fmt.Errorf("city patch requires finite geographic bounds, 2 to 128 samples per axis, and width and relief amplitude within one hundredth of the body radius")
	}
	return nil
}

// direction uses a gnomonic patch about a fixed body-space geographic anchor.
// Latitude zero and longitude zero are the body's +X axis.
func (patch cityPatch) direction(radius, easting, northing float64) maths.Vec {
	sinLat, cosLat := math.Sincos(patch.Latitude * maths.Degree)
	sinLon, cosLon := math.Sincos(patch.Longitude * maths.Degree)
	up := maths.V(cosLat*cosLon, sinLat, -cosLat*sinLon)
	east := maths.V(-sinLon, 0, -cosLon)
	north := maths.V(-sinLat*cosLon, cosLat, sinLat*sinLon)
	return up.Scale(radius).Add(east.Scale(easting)).Add(north.Scale(northing)).Unit()
}
