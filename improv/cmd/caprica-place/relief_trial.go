package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/session/placement"
)

const reliefName = "site-trial-sampled-relief"

type reliefTrialPlan struct {
	GradeCity  bool `json:"grade_city,omitempty"`
	PreviewKey bool `json:"preview_key,omitempty"`
}

type reliefTrial struct {
	Grid          cityGridReceipt         `json:"rendered_grid"`
	Stats         terrain.ReliefMeshStats `json:"mesh"`
	GridDigest    string                  `json:"rendered_grid_sha256"`
	EpochSeconds  int                     `json:"scene_time_seconds"`
	BodyCentre    [3]float64              `json:"epoch_body_centre_map_native"`
	MetresPerUnit float64                 `json:"metres_per_native_unit"`
	Frame         platformFrame           `json:"epoch_patch_frame"`
	CandidateDraw int                     `json:"camera_target_candidate"`
	Grade         *reliefGrade            `json:"cut_fill,omitempty"`
	CameraAt      [3]float64              `json:"camera_at_epoch_map_offset_m"`
	CameraLook    [3]float64              `json:"camera_look_epoch_map_offset_m"`
	CameraUp      [3]float64              `json:"camera_up_epoch_map"`
	Key           *platformSpotYAML       `json:"artistic_preview_key,omitempty"`
}

type reliefGrade struct {
	West             int           `json:"first_vertex_column"`
	North            int           `json:"first_vertex_row"`
	East             int           `json:"last_vertex_column"`
	South            int           `json:"last_vertex_row"`
	CandidateDraw    int           `json:"candidate_draw"`
	CityAt           [3]float64    `json:"city_epoch_map_offset_m"`
	CityFrame        platformFrame `json:"city_epoch_surface_frame"`
	ObjectSeed       uint64        `json:"object_seed"`
	ConstructionSeed uint64        `json:"effective_constructor_seed,string"`
	MaximumCut       float64       `json:"maximum_cut_m"`
	MaximumFill      float64       `json:"maximum_fill_m"`
	Changes          []reliefDelta `json:"changed_vertices"`
}

type reliefDelta struct {
	Column   int     `json:"column"`
	Row      int     `json:"row"`
	Original float64 `json:"before_m"`
	Graded   float64 `json:"after_m"`
}

// planReliefTrial fits relief patches and grades for the selected sites.
func planReliefTrial(report cityPlanReport, epoch maths.Orientation, centre maths.Vec, unit float64) (*reliefTrial, error) {
	if report.Sites.Selected == 0 || report.Sites.Selected != report.Plan.Search.Requested {
		return nil, fmt.Errorf("relief trial needs its requested generated sites")
	}
	var chosen terrain.CityCandidate
	for _, site := range report.Sites.Candidates {
		if site.Rank == 1 {
			chosen = site
			break
		}
	}
	radius := report.BodyRadius
	anchor := report.Plan.Patch.direction(radius, 0, 0)
	patchBasis, err := geographicBasis(anchor)
	if err != nil {
		return nil, err
	}
	siteUp := report.Plan.Patch.direction(radius, chosen.East, chosen.North)
	siteBasis, err := geographicBasis(siteUp)
	if err != nil {
		return nil, err
	}
	plottedBasis := epoch.Then(patchBasis)
	plottedSite := epoch.Then(siteBasis)
	aim := plottedSite.Y.Scale(radius + chosen.Elevation)
	camera := aim.Add(plottedSite.X.Scale(4200)).Add(plottedSite.Z.Scale(5600)).Add(plottedSite.Y.Scale(1850))
	made := &reliefTrial{Grid: report.Grid, Frame: toPlatformFrame(plottedBasis), BodyCentre: mapAxes(centre), MetresPerUnit: unit,
		CandidateDraw: chosen.Draw, CameraAt: mapAxes(camera), CameraLook: mapAxes(aim), CameraUp: reliefMapDirection(plottedSite.Y)}

	stats, digest, err := reliefStats(made.Grid, radius)
	if err != nil {
		return nil, err
	}
	if report.Plan.Relief.GradeCity {
		if report.Sites.Selected != 1 {
			return nil, fmt.Errorf("cut/fill trial supports exactly one generated city")
		}
		made.Grid.Heights = slices.Clone(made.Grid.Heights)
		for row, heights := range made.Grid.Heights {
			made.Grid.Heights[row] = slices.Clone(heights)
		}
		made.Grade, err = gradeCityTerrain(report, made.Grid, chosen, patchBasis, siteBasis, epoch, stats.Clearance)
		if err != nil {
			return nil, err
		}
		stats, digest, err = reliefStats(made.Grid, radius)
		if err != nil {
			return nil, err
		}
	}
	made.Stats, made.GridDigest = stats, digest
	if report.Plan.Relief.PreviewKey {
		light := camera.Add(plottedSite.Y.Scale(900))
		way := aim.Sub(light)
		distance := way.Len() / unit
		made.Key = &platformSpotYAML{At: mapAxes(centre.Add(light.Scale(1 / unit))),
			Aim: mapAxes(way.Unit()), Cone: 43, Soft: 12, Temperature: 5700, Strength: 65 * distance * distance, Source: "eye"}
	}
	return made, nil
}

// reliefStats measures the terrain relief and returns its sample identity.
func reliefStats(grid cityGridReceipt, radius float64) (terrain.ReliefMeshStats, string, error) {
	window, err := terrain.BuildWindow(grid.West, grid.North, len(grid.Heights[0]), len(grid.Heights), grid.Step,
		func(column, row int) (float64, error) { return grid.Heights[row][column], nil })
	if err != nil {
		return terrain.ReliefMeshStats{}, "", err
	}
	_, stats, err := terrain.ReliefLandMesh(window, radius)
	return stats, fmt.Sprintf("%x", terrain.ReliefGridDigest(window)), err
}

// geographicBasis constructs a local frame from an outward direction.
func geographicBasis(up maths.Vec) (maths.Orientation, error) {
	east := maths.Up.Cross(up)
	if east.Len() < 1e-8 {
		return maths.Orientation{}, fmt.Errorf("relief trial does not support a tangent basis at a pole")
	}
	east = east.Unit()
	return maths.Orientation{X: east, Y: up, Z: east.Cross(up)}, nil
}

// toPlatformFrame encodes an orientation using the platform scene’s coordinate order.
func toPlatformFrame(basis maths.Orientation) platformFrame {
	return platformFrame{Up: reliefMapDirection(basis.Y), North: reliefMapDirection(basis.Z.Neg())}
}

// Orthonormal transforms can round a unit component a ULP beyond one.
func reliefMapDirection(direction maths.Vec) [3]float64 {
	mapped := mapAxes(direction)
	for i, value := range mapped {
		mapped[i] = min(1, max(-1, value))
	}
	return mapped
}

// Grade the full rectangle of cells enclosing the projected rigid city
// footprint. Perspective division is positive there; coordinate extrema
// of the projected convex footprint occur at corners. Giving every
// vertex of every covered cell the same tangent plane means both mesh
// triangles of every cell share that plane, with no untested edges.
func gradeCityTerrain(report cityPlanReport, grid cityGridReceipt, site terrain.CityCandidate,
	patchBasis, siteBasis, epoch maths.Orientation, minimum float64) (*reliefGrade, error) {
	constructor, err := manufacture.KindNamed(report.Plan.Kind)
	if err != nil {
		return nil, err
	}
	seed := placement.Seed(report.SourceSceneSeed, int(site.ModelSeed))
	bounds, err := manufacture.ExtentOf(constructor, manufacture.Sow(seed))
	if err != nil {
		return nil, err
	}
	radius := report.BodyRadius
	base := siteBasis.Y.Scale(radius + site.Elevation)
	city := epoch.Out(base.Add(siteBasis.Y.Scale(-bounds.Min.Y)))
	grade := &reliefGrade{CandidateDraw: site.Draw, CityAt: mapAxes(city), CityFrame: toPlatformFrame(epoch.Then(siteBasis)),
		ObjectSeed: site.ModelSeed, ConstructionSeed: seed}
	if err := coverGrade(grade, grid, bounds, base, patchBasis, siteBasis, radius); err != nil {
		return nil, err
	}
	if err := cutAndFill(grade, report.Plan.Patch, grid, radius, site.Elevation, siteBasis.Y, minimum); err != nil {
		return nil, err
	}
	return grade, nil
}

// coverGrade measures the terrain cover over the requested platform grade.
func coverGrade(grade *reliefGrade, grid cityGridReceipt, bounds maths.Box,
	base maths.Vec, patch, site maths.Orientation, radius float64) error {
	minimum, maximum := maths.V(math.Inf(1), 0, math.Inf(1)), maths.V(math.Inf(-1), 0, math.Inf(-1))
	const margin = 20
	for _, x := range []float64{bounds.Min.X - margin, bounds.Max.X + margin} {
		for _, z := range []float64{bounds.Min.Z - margin, bounds.Max.Z + margin} {
			radial := patch.In(base.Add(site.X.Scale(x)).Add(site.Z.Scale(z)))
			if radial.Y <= 0 {
				return fmt.Errorf("cut/fill footprint leaves its tangent hemisphere")
			}
			east, south := radius*radial.X/radial.Y, radius*radial.Z/radial.Y
			minimum.X, maximum.X = min(minimum.X, east), max(maximum.X, east)
			minimum.Z, maximum.Z = min(minimum.Z, south), max(maximum.Z, south)
		}
	}
	const boundaryGuard = 1e-6
	grade.West = int(math.Floor((minimum.X - grid.West - boundaryGuard) / grid.Step))
	grade.East = int(math.Ceil((maximum.X - grid.West + boundaryGuard) / grid.Step))
	grade.North = int(math.Floor((minimum.Z + grid.North - boundaryGuard) / grid.Step))
	grade.South = int(math.Ceil((maximum.Z + grid.North + boundaryGuard) / grid.Step))
	if grade.West < 1 || grade.North < 1 || grade.East >= len(grid.Heights[0])-1 || grade.South >= len(grid.Heights)-1 {
		return fmt.Errorf("cut/fill footprint must leave the outermost grid sample rows and columns untouched")
	}
	return nil
}

// cutAndFill estimates material above and below the proposed pad elevation.
func cutAndFill(grade *reliefGrade, patch cityPatch, grid cityGridReceipt, radius, altitude float64,
	up maths.Vec, minimum float64) error {
	const maximumChange = 100
	for row := grade.North; row <= grade.South; row++ {
		north := grid.North - float64(row)*grid.Step
		for column := grade.West; column <= grade.East; column++ {
			east := grid.West + float64(column)*grid.Step
			dot := patch.direction(radius, east, north).Dot(up)
			if dot <= 0 {
				return fmt.Errorf("cut/fill cell leaves its tangent hemisphere")
			}
			height := (altitude + radius*(1-dot)) / dot
			before := grid.Heights[row][column]
			if before < minimum || height < minimum {
				return fmt.Errorf("cut/fill footprint meets a hole or the reference sphere at column %d row %d", column, row)
			}
			delta := height - before
			if math.Abs(delta) > maximumChange {
				return fmt.Errorf("cut/fill exceeds %d m at column %d row %d", maximumChange, column, row)
			}
			grid.Heights[row][column] = height
			if height != before {
				grade.Changes = append(grade.Changes, reliefDelta{column, row, before, height})
			}
			grade.MaximumCut, grade.MaximumFill = max(grade.MaximumCut, -delta), max(grade.MaximumFill, delta)
		}
	}
	return nil
}
