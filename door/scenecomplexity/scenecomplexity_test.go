package scenecomplexity

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/slayerconfig/configtest"
	"github.com/slayer-engine/slayer/improv/searching"
)

// TestMain registers the authored scenes once, as slayer does at start,
// which Write leaves to its caller.
func TestMain(m *testing.M) {
	if err := searching.RegisterSlayerScenes(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestBuildStampIncludesGoVersionAndAvailableVCSData(t *testing.T) {
	got := stamped(Stamp{})
	info, ok := debug.ReadBuildInfo()
	if !ok {
		if got.GoVersion != "unknown" || got.VCSRevision != "unknown" ||
			got.VCSModified != "unknown" {
			t.Fatalf("unavailable build info was not explicit: %+v", got)
		}
		return
	}
	wantVersion, wantRevision, wantModified := knownOrUnknown(
		info.GoVersion), "unknown", "unknown"
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			wantRevision = knownOrUnknown(setting.Value)
		case "vcs.modified":
			wantModified = knownOrUnknown(setting.Value)
		}
	}
	if got.GoVersion != wantVersion || got.VCSRevision != wantRevision ||
		got.VCSModified != wantModified {
		t.Fatalf("build stamp %+v; want Go=%q revision=%q modified=%q",
			got, wantVersion, wantRevision, wantModified)
	}
	if got.Version != "unknown" || got.BuiltAt != "unknown" ||
		got.Builder != "unknown" || got.Sessions != "unknown" {
		t.Fatalf("Go metadata changed the independent stamp fields: %+v",
			got)
	}
}

// TestStampWordsReachTheRow checks that each word of the stamp given is
// the word its row field says, apart from Go's own.
// anti-test of TestBuildStampIncludesGoVersionAndAvailableVCSData
func TestStampWordsReachTheRow(t *testing.T) {
	got := stamped(Stamp{Version: "v1", Built: "then", Who: "builder",
		Sessions: "s1"})
	if got.Version != "v1" || got.BuiltAt != "then" ||
		got.Builder != "builder" || got.Sessions != "s1" {
		t.Fatalf("the stamp was lost: %+v", got)
	}
}

func TestFrameIndicesAreExplicitAndBounded(t *testing.T) {
	for _, test := range []struct {
		spec string
		all  bool
		want []int
		bad  bool
	}{
		{"", false, []int{0}, false},
		{"1,3", false, []int{1, 3}, false},
		{"first,last", false, []int{0, 3}, false},
		{"", true, []int{0, 1, 2, 3}, false},
		{"1,1", false, nil, true},
		{"4", false, nil, true},
		{"-1", false, nil, true},
		{"1,,2", false, nil, true},
	} {
		got, err := frameIndices(test.spec, test.all, 4)
		if test.bad {
			if err == nil {
				t.Errorf("frameIndices(%q, %v) accepted an invalid "+
					"selection", test.spec, test.all)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("frameIndices(%q, %v) = %v, %v; want %v", test.spec,
				test.all, got, err, test.want)
		}
	}
}

func TestWriteReportsNamedJobAtRequestedExactTimes(t *testing.T) {
	assetsRoot, err := configtest.AssetsRoot()
	if err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(cfg, []byte("assets "+assetsRoot+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SLAYER_CONFIG", cfg)
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path := writeJob(t, "scene: {named: orbital, with: {far: true}}\n"+
		"renderer: cpu\nfilm: {width: 24, height: 14, rays: 1}\n"+
		"fps: 2\nstart: {value: 0.5, unit: s}\n"+
		"duration: {value: 1, unit: s}\n")
	var output bytes.Buffer
	request := Request{Paths: []string{path}, Frames: "1"}
	if err := Write(t.Context(), request, &output); err != nil {
		t.Fatalf("%v; output: %s", err, output.String())
	}
	var got row
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	jobDigest := sha256.Sum256(source)
	if got.Frame != 1 || got.FrameCount != 2 ||
		got.AtNanoseconds != int64(time.Second) ||
		got.Geometry.Geometry.Things == 0 || got.Scene != "named:orbital" ||
		got.Error != "" || got.JobSHA256 != fmt.Sprintf("%x", jobDigest) ||
		got.JobKey == "" || got.Build.Version != "unknown" ||
		got.OpenAllocatedBytes == 0 {
		t.Fatalf("unexpected exact-time report: %+v", got)
	}
}

func TestWriteReportsSetJobAndRetainsFailureRows(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	setPath, err := filepath.Abs("testdata/widow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := writeJob(t, "scene: {set: "+setPath+"}\nrenderer: cpu\n")
	var output bytes.Buffer
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	request := Request{Paths: []string{path, missing}}
	err = Write(t.Context(), request, &output)
	if err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("expected a reported failure: %v", err)
	}
	trimmed := strings.TrimSpace(output.String())
	lines := strings.Split(trimmed, "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d JSON rows: %s", len(lines), output.String())
	}
	var setRow row
	if err := json.Unmarshal([]byte(lines[0]), &setRow); err != nil {
		t.Fatal(err)
	}
	if setRow.Scene != "set:"+setPath || setRow.FrameCount != 1 ||
		setRow.Geometry.Geometry.Things == 0 || setRow.Error != "" ||
		setRow.JobSHA256 == "" || setRow.JobKey == "" ||
		setRow.InputPaths["set"] != setPath {
		t.Fatalf("set row is incomplete: %+v", setRow)
	}
	var failure row
	if err := json.Unmarshal([]byte(lines[1]), &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Error == "" || failure.Job == "" {
		t.Fatalf("failed job did not retain an error row: %+v", failure)
	}
}

func TestWriteReportsOrdinarySmokeJob(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path := writeJob(t, "scene: {smoke: 1}\nrenderer: cpu\n")
	var output bytes.Buffer
	request := Request{Paths: []string{path}}
	if err := Write(t.Context(), request, &output); err != nil {
		t.Fatalf("%v; output: %s", err, output.String())
	}
	var got row
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Scene != "smoke:1" || got.FrameCount != 1 ||
		got.Geometry.Geometry.Things == 0 || got.Error != "" {
		t.Fatalf("unexpected smoke report: %+v", got)
	}
}

// TestWriteReportsABadFrameAsARowWithItsCost checks that a frame out
// of range leaves one error row that still says what opening the job
// cost and how many frames it has, and fails the report.
// anti-test of TestWriteReportsOrdinarySmokeJob
func TestWriteReportsABadFrameAsARowWithItsCost(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path := writeJob(t, "scene: {smoke: 1}\nrenderer: cpu\n")
	var output bytes.Buffer
	request := Request{Paths: []string{path}, Frames: "9"}
	if err := Write(t.Context(), request, &output); err == nil {
		t.Fatal("a frame out of range was not a failure")
	}
	var got row
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Error, "outside 0..0") || got.FrameCount != 1 ||
		got.OpenAllocatedBytes == 0 || got.Scene != "smoke:1" {
		t.Fatalf("the failed frame's row is incomplete: %+v", got)
	}
}

func TestWriteReportsAShippedNamedSceneJob(t *testing.T) {
	t.Setenv("SLAYER_CACHE", t.TempDir())
	path, err := filepath.Abs("../../doc/examples/jobs/lantern-portrait.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	request := Request{Paths: []string{path}}
	if err := Write(t.Context(), request, &output); err != nil {
		t.Fatalf("%v; output: %s", err, output.String())
	}
	var got row
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Scene != "named:swarm" || got.FrameCount != 1 ||
		got.Geometry.Geometry.Things == 0 || got.Error != "" {
		t.Fatalf("unexpected named-scene report: %+v", got)
	}
}

func writeJob(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "job.yaml")
	data := []byte("$schema: https://github.com/janearc/slayer/schemas/" +
		"job-v1.json\n" + body)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
