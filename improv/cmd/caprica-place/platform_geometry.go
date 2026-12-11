package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/session/placement"
)

// The trial uses deliberately artificial foundations fitted to the city
// constructor. It does not render the relief used to choose the sites.
type cityPlatformPlan struct {
	Assigned    []string `json:"include_assigned"`
	PreviewKeys bool     `json:"preview_keys,omitempty"`
}

type cityPlatform struct {
	Name             string            `json:"name"`
	Source           string            `json:"origin"`
	Assigned         string            `json:"assignment_name,omitempty"`
	Candidate        *int              `json:"candidate_draw,omitempty"`
	Warnings         []string          `json:"preserved_assignment_warnings,omitempty"`
	Site             terrain.CityPoint `json:"tangent_site"`
	Elevation        float64           `json:"requested_elevation_m"`
	ObjectSeed       uint64            `json:"object_seed"`
	ConstructionSeed uint64            `json:"effective_constructor_seed,string"`
	CityOrigin       [3]float64        `json:"city_epoch_map_offset_m"`
	PlatformMiddle   [3]float64        `json:"platform_epoch_map_offset_m"`
	PlatformSize     [3]float64        `json:"platform_east_north_height_m"`
	Frame            platformFrame     `json:"surface_frame"`
	CityBase         float64           `json:"city_base_local_height_m"`
	CameraAt         [3]float64        `json:"camera_at_epoch_map_offset_m"`
	PreviewKey       *platformSpotYAML `json:"artistic_preview_key,omitempty"`
}

const platformMaterial = "site-trial-artificial-platform"

type platformSite struct {
	point     terrain.CityPoint
	elevation float64
	name      string
	candidate *int
	warnings  []string
	seed      uint64
}

// trialPlatforms places platform geometry in the body-fixed frame for the selected sites.
func trialPlatforms(report cityPlanReport, epoch maths.Orientation, centre maths.Vec, unit float64, sceneSeed uint64) ([]cityPlatform, error) {
	plan := report.Plan
	const maxPlatforms = 4
	if report.Sites.Selected != plan.Search.Requested {
		return nil, fmt.Errorf("platform trial requires all %d generated sites; only %d fit", plan.Search.Requested, report.Sites.Selected)
	}
	count := report.Sites.Selected + len(plan.Platforms.Assigned)
	if count < 1 || count > maxPlatforms {
		return nil, fmt.Errorf("platform trial supports 1 to %d sites", maxPlatforms)
	}

	sites, err := platformSites(report, count)
	if err != nil {
		return nil, err
	}
	constructor, err := manufacture.KindNamed(plan.Kind)
	if err != nil {
		return nil, err
	}
	platforms := make([]cityPlatform, 0, count)
	for number, site := range sites {
		constructionSeed := placement.Seed(sceneSeed, int(site.seed))
		bounds, err := manufacture.ExtentOf(constructor, manufacture.Sow(constructionSeed))
		if err != nil {
			return nil, err
		}
		platform, err := platformAt(plan.Patch, report.BodyRadius, epoch, site, bounds, number)
		if err != nil {
			return nil, err
		}
		for _, previous := range platforms {
			a := maths.V(platform.PlatformSize[0], platform.PlatformSize[1], platform.PlatformSize[2]).Len() / 2
			b := maths.V(previous.PlatformSize[0], previous.PlatformSize[1], previous.PlatformSize[2]).Len() / 2
			if vectorOfMap(platform.PlatformMiddle).Sub(vectorOfMap(previous.PlatformMiddle)).Len() <= a+b {
				return nil, fmt.Errorf("platform footprints for %s and %s are too close", platform.Name, previous.Name)
			}
		}
		platform.ConstructionSeed = constructionSeed
		if report.Plan.Platforms.PreviewKeys {
			platform.PreviewKey = platformKey(*platform, centre, unit)
		}
		platforms = append(platforms, *platform)
	}
	return platforms, nil
}

// platformSites extracts the selected city locations for platform placement.
func platformSites(report cityPlanReport, count int) ([]platformSite, error) {
	sites := make([]platformSite, report.Sites.Selected, count)
	for _, site := range report.Sites.Candidates {
		if site.Rank > 0 {
			draw := site.Draw
			sites[site.Rank-1] = platformSite{point: site.CityPoint, elevation: site.Elevation, candidate: &draw, seed: site.ModelSeed}
		}
	}
	assigned := make(map[string]platformSite)
	for _, site := range report.Sites.Assigned {
		if site.Elevation == nil {
			continue
		}
		digest := sha256.Sum256([]byte(fmt.Sprintf("platform-v1:%d:%s", report.Plan.Search.Seed, site.Name)))
		seed := 1 + binary.BigEndian.Uint64(digest[:8])%largestSeed
		assigned[site.Name] = platformSite{point: site.CityPoint, elevation: *site.Elevation,
			name: site.Name, warnings: site.Warnings, seed: seed}
	}
	for _, name := range report.Plan.Platforms.Assigned {
		found, has := assigned[name]
		if !has {
			return nil, fmt.Errorf("platform trial assignment %q must be named once and have an explicit elevation", name)
		}
		if slices.Contains(found.warnings, "outside_window") || slices.Contains(found.warnings, "footprint_outside_window") {
			return nil, fmt.Errorf("platform trial assignment %q must fit inside the sampled window", name)
		}
		sites = append(sites, found)
		delete(assigned, name)
	}
	return sites, nil
}

// platformAt supports the model's lowest occupied plane. Its base extends
// below the reference sphere, by enough to account for the corner sag.
func platformAt(patch cityPatch, radius float64, epoch maths.Orientation, site platformSite,
	bounds maths.Box, number int) (*cityPlatform, error) {
	bodyUp := patch.direction(radius, site.point.East, site.point.North)
	east := maths.Up.Cross(bodyUp)
	if east.Len() < 1e-8 {
		return nil, fmt.Errorf("platform trial has no geographic heading at a pole")
	}
	east = epoch.Out(east.Unit())
	up := epoch.Out(bodyUp)
	north := up.Cross(east)
	origin := up.Scale(radius + site.elevation)
	const margin = 20
	halfEast := max(math.Abs(bounds.Min.X), math.Abs(bounds.Max.X)) + margin
	halfNorth := max(math.Abs(bounds.Min.Z), math.Abs(bounds.Max.Z)) + margin
	corner := math.Hypot(halfEast, halfNorth)
	top := site.elevation + bounds.Min.Y
	if !(top > 0 && top < 10000 && corner < radius/100) {
		return nil, fmt.Errorf("platform trial needs a finite city footprint and its base above the sphere within 10 km")
	}
	// Half-angle rationalization of depth to the reference sphere under
	// the rectangular platform's farthest corner.
	sag := corner * corner / (radius + math.Sqrt(radius*radius-corner*corner))
	thickness := top + sag + margin
	middle := origin.Add(up.Scale(bounds.Min.Y - thickness/2))
	camera := origin.Add(east.Scale(halfEast * 1.55)).Add(north.Scale(-halfNorth * 1.85)).Add(up.Scale(corner * .53))
	source := "generated"
	if site.name != "" {
		source = "explicitly-selected-assignment"
	}
	return &cityPlatform{
		Name: fmt.Sprintf("site-platform-%02d", number+1), Source: source, Assigned: site.name,
		Candidate: site.candidate, Warnings: site.warnings, Site: site.point, Elevation: site.elevation, ObjectSeed: site.seed,
		CityOrigin: mapAxes(origin), PlatformMiddle: mapAxes(middle), PlatformSize: [3]float64{2 * halfEast, 2 * halfNorth, thickness},
		Frame: platformFrame{Up: mapAxes(up), North: mapAxes(north)}, CityBase: bounds.Min.Y, CameraAt: mapAxes(camera),
	}, nil
}

// mapAxes converts render coordinates to east, north and up order.
func mapAxes(point maths.Vec) [3]float64 {
	return [3]float64{point.X, -point.Z, point.Y}
}

// vectorOfMap converts east, north and up components to render space.
func vectorOfMap(point [3]float64) maths.Vec {
	return maths.V(point[0], point[2], -point[1])
}

// The optional local key is artistic and follows the probe camera.
// The world spot reader expects position and intensity in native units.
func platformKey(platform cityPlatform, centre maths.Vec, unit float64) *platformSpotYAML {
	up := vectorOfMap(platform.Frame.Up)
	light := vectorOfMap(platform.CameraAt).Add(up.Scale(platform.PlatformSize[0] * .24))
	target := vectorOfMap(platform.CityOrigin)
	aim := target.Sub(light)
	const targetStrength = 85
	distance := aim.Len() / unit
	return &platformSpotYAML{At: mapAxes(centre.Add(light.Scale(1 / unit))),
		Aim: mapAxes(aim.Unit()), Cone: 35, Soft: 12, Temperature: 5700,
		Strength: targetStrength * distance * distance, Source: "eye"}
}
