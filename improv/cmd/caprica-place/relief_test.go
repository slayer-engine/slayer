package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	sceneThing "github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

func TestFindplaceReliefSetsRoundTrip(t *testing.T) {
	const folder = "../../../testdata/caprica-binary"
	for _, name := range []string{"relief", "graded-relief"} {
		t.Run(name, func(t *testing.T) {
			planBytes, err := os.ReadFile(filepath.Join(folder, "caprica-city-"+name+"-plan.json"))
			if err != nil {
				t.Fatal(err)
			}
			var plan cityPlan
			if err := json.Unmarshal(planBytes, &plan); err != nil {
				t.Fatal(err)
			}
			report, err := planCitySites(plan, folder)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(folder, "working-system-city-"+name+".yaml")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if report.ReliefSetDigest != fmt.Sprintf("%x", sha256.Sum256(report.reliefDocument)) {
				t.Fatal("exported set does not match its receipt digest")
			}
			built, err := set.Read(path, data)
			if err != nil {
				t.Fatal(err)
			}
			world, _ := built.World()
			patch := world.ReliefPatches()[0]
			trial := report.ReliefTrial
			west, north, across, down, step := patch.Grid()
			within := func(column, row int) bool {
				grade := trial.Grade
				return grade != nil && column >= grade.West && column <= grade.East && row >= grade.North && row <= grade.South
			}
			if west != report.Grid.West || north != report.Grid.North || step != report.Grid.Step ||
				across != plan.Patch.Across || down != plan.Patch.Down || patch.GridDigest() != trial.GridDigest {
				t.Fatal("rendered grid dimensions, offsets or digest changed during export")
			}
			for row := range down {
				for column := range across {
					height := patch.Height(column, row)
					if height != trial.Grid.Heights[row][column] || (!within(column, row) && height != report.Grid.Heights[row][column]) {
						t.Fatalf("height changed unexpectedly at %d,%d", column, row)
					}
				}
			}
			basis := patch.Basis().Orientation()
			if basis.Y.Sub(vectorOfMap(trial.Frame.Up)).Len() > 1e-12 ||
				basis.Z.Neg().Sub(vectorOfMap(trial.Frame.North)).Len() > 1e-12 {
				t.Fatal("the epoch patch basis changed during export")
			}
			assignment := report.Sites.Assigned[0]
			if assignment.East != -7369 || assignment.North != 69 || assignment.Elevation == nil || *assignment.Elevation != 38.5 ||
				!slices.Contains(assignment.Warnings, "wet_footprint") {
				t.Fatalf("lost exact assigned site and warning: %+v", assignment)
			}
			if _, err := stage.World(world); err == nil || !strings.Contains(err.Error(), "epoch-checked CPU") {
				t.Fatalf("legacy direct world staging returned %v", err)
			}
			render := sceneThing.NewWorld()
			if err := stage.AddEpochCPUWorld(render, world, maths.Vec{}); err != nil {
				t.Fatal(err)
			}
			for _, part := range render.Things {
				author, _ := render.AuthorOf(part)
				if author.Name != reliefName {
					continue
				}
				land := part.Shape.(*mesh.Mesh)
				if len(land.Faces()) != trial.Stats.Retained {
					t.Fatal("staged patch differs from planner triangle count")
				}
				base := vectorOfMap(trial.BodyCentre).Add(basis.Y.Scale(patch.Radius() / trial.MetresPerUnit))
				if errorMetres := base.Sub(part.At(0).Origin).Len() * trial.MetresPerUnit; errorMetres > .001 || trial.EpochSeconds != 0 {
					t.Fatalf("staged patch differs from the epoch origin by %.9g m", errorMetres)
				}
				if trial.Grade != nil {
					verifyReliefGrade(t, land, part.At(0), *report)
				}
				return
			}
			t.Fatal("no staged relief mesh")
		})
	}
}

func verifyReliefGrade(t *testing.T, land *mesh.Mesh, patch maths.Subspace, report cityPlanReport) {
	t.Helper()
	trial, radius := report.ReliefTrial, report.BodyRadius
	grade, grid := trial.Grade, trial.Grid
	up := vectorOfMap(grade.CityFrame.Up)
	vertices := land.Points()
	facesByCell := map[[2]int]int{}
	for _, face := range land.Faces() {
		column, row := make([]int, 3), make([]int, 3)
		for i, index := range face {
			point := vertices[index]
			column[i] = int(math.Round((radius*point.X/(point.Y+radius) - grid.West) / grid.Step))
			row[i] = int(math.Round((radius*point.Z/(point.Y+radius) + grid.North) / grid.Step))
		}
		if slices.Min(column) < grade.West || slices.Max(column) > grade.East ||
			slices.Min(row) < grade.North || slices.Max(row) > grade.South {
			continue
		}
		facesByCell[[2]int{slices.Min(column), slices.Min(row)}]++
		for _, index := range face {
			radial := patch.Orientation.Out(vertices[index].Add(maths.V(0, radius, 0)))
			site := report.TerrainAnchors[0].Position
			want := maths.V(site[0], site[1], site[2]).Len()
			if errorMetres := math.Abs(radial.Dot(up) - want); errorMetres > .001 {
				t.Fatalf("graded face vertex misses the tangent plane by %.9g m", errorMetres)
			}
		}
	}
	for row := grade.North; row < grade.South; row++ {
		for column := grade.West; column < grade.East; column++ {
			if got := facesByCell[[2]int{column, row}]; got != 2 {
				t.Fatalf("graded cell %d,%d has %d triangles, want 2", column, row, got)
			}
		}
	}
}
