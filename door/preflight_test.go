package door_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/door"
	"github.com/slayer-engine/slayer/door/mocks"
	"go.uber.org/mock/gomock"
)

func TestPreflightChecksEachDirectoryAndReportsTheDevice(test *testing.T) {
	control := gomock.NewController(test)
	files := mocks.NewMockFSProbe(control)
	device := mocks.NewMockGPUProbe(control)
	gomock.InOrder(
		files.EXPECT().StatDir("/data/sources").Return(nil),
		files.EXPECT().CheckReadable("/data/sources").Return(nil),
		files.EXPECT().StatDir("/data").Return(nil),
		files.EXPECT().StatDir("/cache").Return(nil),
		files.EXPECT().CheckWritable("/cache").Return(nil),
		files.EXPECT().StatDir("/renders").Return(nil),
		files.EXPECT().CheckWritable("/renders").Return(nil),
		files.EXPECT().StatDir("/sets").Return(nil),
		device.EXPECT().DeviceName().Return("Metal device", true),
	)
	report := door.RunPreflight(settings("/sets", "team"), files, device)
	if !report.OK || !report.GPUAvailable || report.GPUName != "Metal device" ||
		len(report.Checks) != 6 || report.Note != "" {
		test.Fatalf("confirmation: %+v", report)
	}
}

func TestPreflightReportsFailuresInOrder(test *testing.T) {
	control := gomock.NewController(test)
	files := mocks.NewMockFSProbe(control)
	device := mocks.NewMockGPUProbe(control)
	denied := errors.New("permission denied")
	gomock.InOrder(
		files.EXPECT().StatDir("/data/sources").Return(nil),
		files.EXPECT().CheckReadable("/data/sources").Return(denied),
		files.EXPECT().StatDir("/data").Return(denied),
		files.EXPECT().StatDir("/cache").Return(nil),
		files.EXPECT().CheckWritable("/cache").Return(denied),
		files.EXPECT().StatDir("/renders").Return(nil),
		files.EXPECT().CheckWritable("/renders").Return(denied),
		device.EXPECT().DeviceName().Return("", false),
	)
	report := door.RunPreflight(settings("github.com/owner/repo", "bad/team"), files, device)
	if report.OK || report.GPUAvailable {
		test.Fatalf("failure marked successful: %+v", report)
	}
	for _, check := range report.Checks {
		if check.State != door.StateWrong || check.Fix == "" {
			test.Errorf("expected wrong with a fix: %+v", check)
		}
	}
}

func TestDrawChecksOnlyCacheAndRenders(test *testing.T) {
	files := mocks.NewMockFSProbe(gomock.NewController(test))
	files.EXPECT().StatDir("/cache").Return(nil)
	files.EXPECT().CheckWritable("/cache").Return(nil)
	files.EXPECT().StatDir("/renders").Return(nil)
	files.EXPECT().CheckWritable("/renders").Return(nil)
	report := door.RunDrawChecks(settings("", ""), files)
	if !report.OK || len(report.Checks) != 2 {
		test.Fatalf("draw checks: %+v", report)
	}
}

func TestDrawChecksRefuseMissingAndRelativePaths(test *testing.T) {
	files := mocks.NewMockFSProbe(gomock.NewController(test))
	given := door.PreflightSettings{Renders: resolved("SLAYER_RENDERS", "renders")}
	report := door.RunDrawChecks(given, files)
	if report.OK || report.Checks[0].State != door.StateMissing ||
		report.Checks[1].State != door.StateWrong {
		test.Fatalf("draw refusals: %+v", report)
	}
}

func TestRenderedImageRequiresVaryingFiniteLight(test *testing.T) {
	pixels := []frame.Pixel{{Depth: float32(math.Inf(1))}, {B: 1}}
	if err := door.ValidateRenderedImage(frame.Frame{Pix: pixels}); err != nil {
		test.Fatal(err)
	}
}

func TestRenderedImageRefusesEmptyUniformAndNonfiniteLight(test *testing.T) {
	cases := map[string][]frame.Pixel{
		"empty":          nil,
		"uniform":        {{Depth: 2}, {Depth: 3}},
		"red NaN":        {{B: 1}, {R: float32(math.NaN())}},
		"green infinity": {{B: 1}, {G: float32(math.Inf(-1))}},
		"blue infinity":  {{R: 1}, {B: float32(math.Inf(1))}},
	}
	for name, pixels := range cases {
		test.Run(name, func(test *testing.T) {
			if err := door.ValidateRenderedImage(frame.Frame{Pix: pixels}); err == nil {
				test.Fatal("accepted the frame")
			}
		})
	}
}

func settings(sets, team string) door.PreflightSettings {
	return door.PreflightSettings{
		Shelf:   resolved("SLAYER_SHELF", "/data/sources"),
		Data:    resolved("SLAYER_DATA", "/data"),
		Cache:   resolved("SLAYER_CACHE", "/cache"),
		Renders: resolved("SLAYER_RENDERS", "/renders"),
		Sets:    resolved("SLAYER_SETS", sets),
		Team:    resolved("SLAYER_TEAM", team),
	}
}

func resolved(name, value string) door.ResolvedSetting {
	return door.ResolvedSetting{Name: name, Value: value, Source: door.SourceEnv}
}

func TestPreflightAcceptsPinnedSetsAndReportsOutsideShelfAndCPU(test *testing.T) {
	control := gomock.NewController(test)
	files := mocks.NewMockFSProbe(control)
	device := mocks.NewMockGPUProbe(control)
	given := settings("https://github.com/owner/repo@v1.2.3", "")
	given.Team = door.ResolvedSetting{Name: "SLAYER_TEAM", Source: door.SourceUnset}
	given.Shelf.Value = "/other-shelf"
	for _, path := range []string{"/other-shelf", "/data", "/cache", "/renders"} {
		files.EXPECT().StatDir(path).Return(nil)
	}
	files.EXPECT().CheckReadable("/other-shelf").Return(nil)
	files.EXPECT().CheckWritable("/cache").Return(nil)
	files.EXPECT().CheckWritable("/renders").Return(nil)
	device.EXPECT().DeviceName().Return("", false)
	report := door.RunPreflight(given, files, device)
	if !report.OK || len(report.Checks) != 5 || report.Note == "" || report.GPUAvailable {
		test.Fatalf("unexpected report: %+v", report)
	}
	var output strings.Builder
	if err := door.FormatPreflight(&output, report); err != nil {
		test.Fatal(err)
	}
	for _, text := range []string{"SLAYER_SHELF is outside SLAYER_DATA",
		"GPU            [ ] unavailable (CPU fallback)", "Your slayer is set to slay!"} {
		if !strings.Contains(output.String(), text) {
			test.Errorf("report lacks %q:\n%s", text, output.String())
		}
	}
}

func TestPreflightRefusesMissingSetsDirectory(test *testing.T) {
	control := gomock.NewController(test)
	files := mocks.NewMockFSProbe(control)
	device := mocks.NewMockGPUProbe(control)
	files.EXPECT().StatDir("/absent/sets").Return(errors.New("missing"))
	device.EXPECT().DeviceName().Return("Metal device", true)
	given := door.PreflightSettings{Sets: resolved("SLAYER_SETS", "/absent/sets")}
	report := door.RunPreflight(given, files, device)
	if report.OK || report.Checks[4].State != door.StateWrong {
		test.Fatalf("sets reported as available: %+v", report)
	}
}
