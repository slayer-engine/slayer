package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	citylayout "github.com/slayer-engine/manufactory/manufacture/cities"
)

const (
	habitatEdge           = 20
	tileSize              = 10
	schoolRadius          = 3
	schoolHalfHeight      = 1
	surfaceGap            = 1
	floorGap              = 1
	schoolSeparation      = 9
	habitatCandidateCount = 32
	habitatSchoolCount    = 3
)

// Authored trial bathymetry in metres below the mean surface. Rows are
// south to north and columns west to east. The render uses these same tiles.
var habitatDepth = [4][4]int{
	{4, 5, 7, 6},
	{4, 8, 11, 8},
	{5, 9, 13, 10},
	{3, 6, 9, 8},
}

type habitatSite struct {
	Number     int      `json:"candidate"`
	East       int      `json:"east_m"`
	North      int      `json:"north_m"`
	Depth      int      `json:"depth_m"`
	Heading    int      `json:"heading_degrees"`
	ModelSeed  int      `json:"constructor_seed"`
	Shallowest *int     `json:"shallowest_floor_m,omitempty"`
	Nearest2   *int     `json:"nearest_selected_distance_squared_m2,omitempty"`
	Status     string   `json:"status"`
	Reasons    []string `json:"rejections,omitempty"`
}

type habitatReport struct {
	Version     int           `json:"version"`
	Seed        int           `json:"seed"`
	Floor       [4][4]int     `json:"floor_depth_m_south_to_north_west_to_east"`
	Constraints habitatBounds `json:"constraints"`
	Requested   int           `json:"requested_schools"`
	Selected    int           `json:"selected_schools"`
	Candidates  []habitatSite `json:"candidates"`
}

type habitatBounds struct {
	Edge       int `json:"region_half_width_m"`
	Radius     int `json:"school_horizontal_half_width_m"`
	HalfHeight int `json:"school_vertical_half_height_m"`
	SurfaceGap int `json:"surface_clearance_m"`
	FloorGap   int `json:"floor_clearance_m"`
	Separation int `json:"minimum_horizontal_school_separation_m"`
}

// addHabitatVerb registers the fish habitat planning command.
func addHabitatVerb(made *pzm.Tool, facts verb.Facts) {
	made.Verb("habitat", verb.NoShort, "print a fish habitat trial or its placement report",
		"habitat [--seed N] [--format yaml|json]\n\nOutputs a local scene or a labelled candidate record.",
		"Example_habitat", facts, habitat,
		pzm.Value("seed", verb.NoShort, "placement seed, default 381726"),
		pzm.Value("format", verb.NoShort, "output ecosystem YAML or JSON report"))
}

// habitat runs the seeded habitat planner and writes the requested output.
func habitat(call pzm.Call) error {
	if len(call.Args()) != 0 {
		return fmt.Errorf("habitat takes no positional arguments")
	}
	seed, err := bounded(call, "seed", defaultSeed, largestSeed)
	if err != nil {
		return err
	}
	report := planHabitat(seed)
	switch call.Value("format") {
	case "", "yaml":
		if report.Selected != report.Requested {
			return fmt.Errorf("only %d of %d schools fit seed %d; use --format json to inspect the candidates",
				report.Selected, report.Requested, seed)
		}
		_, err = io.WriteString(call.Out(), habitatScene(report))
		return err
	case "json":
		encoder := json.NewEncoder(call.Out())
		encoder.SetIndent("", "  ")
		return encoder.Encode(report)
	default:
		return fmt.Errorf("--format takes yaml or json")
	}
}

// planHabitat evaluates seeded school positions against the authored depth tiles.
func planHabitat(seed int) habitatReport {
	report := habitatReport{
		Version: 1, Seed: seed, Floor: habitatDepth,
		Constraints: habitatBounds{habitatEdge, schoolRadius, schoolHalfHeight,
			surfaceGap, floorGap, schoolSeparation},
		Requested: habitatSchoolCount,
	}
	selected := make([]habitatSite, 0, habitatSchoolCount)
	for number := range habitatCandidateCount {
		draw := citylayout.MemberStream(uint64(seed), number)
		site := habitatSite{
			Number:    number,
			East:      draw.IntN(2*habitatEdge+1) - habitatEdge,
			North:     draw.IntN(2*habitatEdge+1) - habitatEdge,
			Depth:     1 + draw.IntN(9),
			Heading:   draw.IntN(360),
			ModelSeed: 1 + draw.IntN(largestSeed),
		}
		site.check(selected)
		switch {
		case len(site.Reasons) != 0:
			site.Status = "rejected"
		case len(selected) < report.Requested:
			site.Status = "selected"
			selected = append(selected, site)
		default:
			site.Status = "eligible"
		}
		report.Candidates = append(report.Candidates, site)
	}
	report.Selected = len(selected)
	return report
}

// check reports where the school’s footprint conflicts with depth or another site.
func (site *habitatSite) check(selected []habitatSite) {
	west, east := site.East-schoolRadius, site.East+schoolRadius
	south, north := site.North-schoolRadius, site.North+schoolRadius
	if west < -habitatEdge || east >= habitatEdge || south < -habitatEdge || north >= habitatEdge {
		site.Reasons = append(site.Reasons, "outside_region")
	} else {
		// At six metres across, the footprint can touch at most two tiles
		// per axis. Its corners visit each tile it touches.
		shallowest := min(tileDepth(west, south), tileDepth(west, north),
			tileDepth(east, south), tileDepth(east, north))
		site.Shallowest = &shallowest
		if shallowest-site.Depth < schoolHalfHeight+floorGap {
			site.Reasons = append(site.Reasons, "floor_clearance")
		}
	}
	if site.Depth < schoolHalfHeight+surfaceGap {
		site.Reasons = append(site.Reasons, "surface_clearance")
	}
	if len(selected) != 0 {
		nearest := habitatEdge * habitatEdge * 8
		for _, accepted := range selected {
			dx, dy := site.East-accepted.East, site.North-accepted.North
			nearest = min(nearest, dx*dx+dy*dy)
		}
		site.Nearest2 = &nearest
		if nearest < schoolSeparation*schoolSeparation {
			site.Reasons = append(site.Reasons, "school_separation")
		}
	}
}

// tileDepth returns the authored depth for a habitat map coordinate.
func tileDepth(east, north int) int {
	return habitatDepth[(north+habitatEdge)/tileSize][(east+habitatEdge)/tileSize]
}

// habitatScene serializes the evaluated fish schools as a Slayer scene.
func habitatScene(report habitatReport) string {
	var out strings.Builder
	fmt.Fprintf(&out, `# Generated by game run caprica-place -- habitat --seed %d.
"$schema": https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Caprica local fish habitat placement
  seed: %d
  renderer: gpu-native
  setting: space
  light: none
  recipes:
    sardines: {animal: {family: fish,species: pacific-sardine, pose: swim, count: 200}}
  set:
    things:
`, report.Seed, report.Seed)
	for _, site := range report.Candidates {
		if site.Status != "selected" {
			continue
		}
		fmt.Fprintf(&out, `      candidate-%02d:
        recipe: sardines
        seed: %d
        position:
          east: {value: %d, unit: m}
          north: {value: %d, unit: m}
          up: {value: %d, unit: m}
        heading: {value: %d, unit: deg}
`, site.Number, site.ModelSeed, site.East, site.North, -site.Depth, site.Heading)
	}
	out.WriteString("  film: {width: 640, height: 360, rays: 1, wide: 64}\n  cameras:\n")
	camera(&out, "habitat-overview", point{0, -38, 52}, point{0, 0, -6}, 64)
	out.WriteString(`  world:
    unit: 1
    materials:
      shelf:
        colour: {srgb_linear: [0.37, 0.29, 0.18]}
        source: eye
      basin:
        colour: {srgb_linear: [0.09, 0.26, 0.23]}
        source: eye
      trench:
        colour: {srgb_linear: [0.11, 0.15, 0.26]}
        source: eye
    boxes:
`)
	for row, depths := range report.Floor {
		for column, depth := range depths {
			material := "shelf"
			if depth >= 10 {
				material = "trench"
			} else if depth >= 6 {
				material = "basin"
			}
			x := -habitatEdge + column*tileSize + tileSize/2
			y := -habitatEdge + row*tileSize + tileSize/2
			z := -float64(depth+16) / 2
			fmt.Fprintf(&out, `      tile-%d-%d:
        material: %s
        middle: [%d, %d, %g]
        size: [%d, %d, %d]
        source: eye
`, row, column, material, x, y, z, tileSize, tileSize, 16-depth)
		}
	}
	out.WriteString(`    sky:
      horizon: {srgb_linear: [0.16, 0.25, 0.31]}
      zenith: {srgb_linear: [0.24, 0.41, 0.52]}
      ground: {srgb_linear: [0.05, 0.12, 0.15]}
      source: eye
    suns:
      survey-key:
        toward: [-3, -4, 8]
        colour: {srgb_linear: [3, 3, 2.9]}
        source: "diagnostic cutaway lighting"
`)
	return out.String()
}
