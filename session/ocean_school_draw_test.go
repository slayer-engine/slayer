//go:build draw

package session

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/render/frame"
)

const (
	schoolFilmWidth  = 65
	schoolFilmHeight = 33
	schoolFishCount  = 12
)

// The moving camera sees the school on both sides of the 4 px maximum
// projected span threshold. The named scene's far and near views exercise
// the larger separation.
const oceanSchoolMove = `
fps: 1
duration: {value: 2, unit: s}
camera:
  unit: m
  look-at: {x: 0, y: 0, z: 0}
  moves:
    - from: {x: 0, y: 0, z: 30}
      to: {x: 0, y: 0, z: 29}
      speed: {value: 1, unit: m/s}
`

func TestOceanSchoolCPUStagingTransmission(t *testing.T) {
	for _, scenario := range []struct {
		name, view, camera string
		refined            []bool
	}{
		{"far", "far", "", []bool{false}},
		{"transition", "far", oceanSchoolMove, []bool{false, true}},
		{"near", "near", "", []bool{true}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			open := func(full bool) *Session {
				document := fmt.Sprintf("scene: {named: ocean-school, with: {view: %s, full: %t}}\nrenderer: cpu\n%s", scenario.view, full, scenario.camera)
				return opening(t, jobFrom(t, document))
			}
			adaptive, reference := open(false), open(true)
			for index, refine := range scenario.refined {
				stage := func(session *Session) (SceneComplexity, time.Duration) {
					started := time.Now()
					sizes, err := session.Inspect(index)
					if err != nil {
						t.Fatal(err)
					}
					return sizes, time.Since(started)
				}
				staged, stageTime := stage(adaptive)
				baseline, baselineStageTime := stage(reference)
				wantVolumes := 2
				if refine {
					wantVolumes += schoolFishCount
				}
				if staged.Volumes != wantVolumes || baseline.Volumes != schoolFishCount+2 ||
					staged.Lamps != 1 || baseline.Lamps != 1 {
					t.Fatalf("frame %d stage volumes/lamps %d/%d vs %d/%d, want %d/%d vs %d/%d",
						index, staged.Volumes, staged.Lamps, baseline.Volumes, baseline.Lamps,
						wantVolumes, 1, schoolFishCount+2, 1)
				}
				actual, actualStats := drawOceanSchool(t, adaptive, index)
				expected, baselineStats := drawOceanSchool(t, reference, index)
				clear, unlit := oceanSchoolControls(t, actual)
				camera, shadow, maxRed := oceanSchoolDeltas(t, actual.Light(), expected.Light(), clear, unlit)
				// Dimensionless transmitted fraction tolerances for the
				// pixel comparisons. Per-leg staging acceptance is .12.
				const cameraTolerance = .001
				const shadowTolerance = .002
				if maxRed <= 0 || camera > cameraTolerance || shadow > shadowTolerance {
					t.Fatalf("frame %d camera error %g, effective shadow error %g, max lit red %g", index, camera, shadow, maxRed)
				}
				if !refine && !(camera > 0 && shadow > 0) {
					t.Fatalf("proxy comparison must see a difference on both legs, got camera %g and shadow %g", camera, shadow)
				}
				if refine && (camera != 0 || shadow != 0) {
					t.Fatalf("refined frame %d differs from full CPU reference: camera %g, shadow %g", index, camera, shadow)
				}
				t.Logf("frame %d, staged %d vs %d volumes, stage %s vs %s, frame %s vs %s, frame allocations %d vs %d bytes, max normalized camera error %.8g, effective shadow error %.8g",
					index, staged.Volumes, baseline.Volumes, stageTime, baselineStageTime,
					actualStats.elapsed, baselineStats.elapsed, actualStats.allocated, baselineStats.allocated, camera, shadow)
			}
		})
	}
}

type oceanSchoolDrawStats struct {
	elapsed   time.Duration
	allocated uint64
}

func drawOceanSchool(t *testing.T, session *Session, index int) (Drawn, oceanSchoolDrawStats) {
	t.Helper()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	started := time.Now()
	picture, err := session.Frame(context.Background(), index, Ask{})
	if err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(started)
	runtime.ReadMemStats(&after)
	return picture, oceanSchoolDrawStats{elapsed: elapsed, allocated: after.TotalAlloc - before.TotalAlloc}
}

func oceanSchoolControls(t *testing.T, source Drawn) (*frame.Frame, *frame.Frame) {
	t.Helper()
	made := source.lit
	clearWorld := *made.world
	clearWorld.Volumes = nil
	clear, _, err := drawMeasured(&clearWorld, made.given, made.made.across)
	if err != nil {
		t.Fatal(err)
	}
	unlitWorld := *made.world
	unlitWorld.Lamps = nil
	unlit, _, err := drawMeasured(&unlitWorld, made.given, made.made.across)
	if err != nil {
		t.Fatal(err)
	}
	return clear, unlit
}

func oceanSchoolDeltas(t *testing.T, actual, reference, clear, unlit *frame.Frame) (camera, shadow, red float64) {
	t.Helper()
	for y := 0; y < schoolFilmHeight; y++ {
		for x := 0; x < schoolFilmWidth; x++ {
			got, want, bare := actual.At(x, y), reference.At(x, y), clear.At(x, y)
			viewGot, viewWant := float64(got.G)/float64(bare.G), float64(want.G)/float64(bare.G)
			red = max(red, float64(got.R))
			camera = max(camera, math.Abs(viewGot-viewWant))
			if unlit.At(x, y).R != 0 || got.B != 0 || !(viewGot > 0 && viewWant > 0) {
				t.Fatalf("invalid radiance control at (%d, %d)", x, y)
			}
			if bare.R > 0 {
				lightGot := float64(got.R) / (viewGot * float64(bare.R))
				lightWant := float64(want.R) / (viewWant * float64(bare.R))
				shadow = max(shadow, math.Abs(lightGot-lightWant))
			}
		}
	}
	return camera, shadow, red
}
