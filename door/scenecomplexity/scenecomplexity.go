// Package scenecomplexity reports the geometry a checked Slayer job
// constructs, without drawing a frame: one JSON row for each frame
// time asked of each job. It is the work of `slayer scene-complexity`.
//
// It opens a session for each job and asks it to inspect a frame time.
// It never calls Frame, traces no ray and opens no Metal device. The
// counts are current scene geometry, not a working-set estimate.
package scenecomplexity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/slayer-engine/scrith/slayerconfig"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/session"
)

// Stamp is the four words that say which build is reporting, as the
// linker sets them. An empty one is written as unknown.
type Stamp struct{ Version, Built, Who, Sessions string }

// Request is what to report: the job files, which frame times of each,
// and the build to name in every row.
type Request struct {
	// Paths are the job files, reported in order.
	Paths []string
	// Frames is the comma-separated frame indexes, or first and last,
	// to report; empty is frame 0. All overrides it.
	Frames string
	// All reports every frame time of each job.
	All bool
	// Stamp is the build named in each row.
	Stamp Stamp
	// Settings is where the sessions opened read their settings, scrooge
	// among them; nil names none.
	Settings slayerconfig.Reader
}

// sessionStamp is the stamp a session is opened with: the build's four
// words, and the settings. A refused reader is the error.
func sessionStamp(request Request) (session.Stamp, error) {
	stamp := request.Stamp
	opened := session.Stamped(stamp.Version, stamp.Built, stamp.Who,
		stamp.Sessions)
	if request.Settings == nil {
		return opened, nil
	}
	return opened.Reading(request.Settings)
}

// row is one line of the report: a frame of a job, or the failure to
// get so far.
type row struct {
	Job                  string                  `json:"job"`
	Scene                string                  `json:"scene"`
	JobSHA256            string                  `json:"job_sha256,omitempty"`
	JobKey               string                  `json:"job_key,omitempty"`
	InputPaths           map[string]string       `json:"input_paths,omitempty"`
	Build                buildInfo               `json:"build"`
	Frame                int                     `json:"frame"`
	FrameCount           int                     `json:"frame_count"`
	AtNanoseconds        int64                   `json:"scene_time_nanoseconds"`
	OpenNanoseconds      int64                   `json:"open_nanoseconds"`
	SampleNanoseconds    int64                   `json:"sample_nanoseconds"`
	OpenAllocatedBytes   uint64                  `json:"open_allocated_bytes"`
	SampleAllocatedBytes uint64                  `json:"sample_allocated_bytes"`
	Geometry             session.SceneComplexity `json:"complexity"`
	Error                string                  `json:"error,omitempty"`
}

// buildInfo is the build as a row names it: the linker's four words and
// what Go embedded of itself and the source tree.
type buildInfo struct {
	Version     string `json:"version"`
	BuiltAt     string `json:"built_at"`
	Builder     string `json:"builder"`
	Sessions    string `json:"sessions"`
	GoVersion   string `json:"go_version"`
	VCSRevision string `json:"vcs_revision"`
	VCSModified string `json:"vcs_modified"`
}

// failedOnce is the count of one failed job or frame.
const failedOnce = 1

// Write writes a row to output for each selected frame of each job in
// the request. A job or frame that fails writes an error row, the rest
// are still reported, and the error returned says how many failed. The
// caller registers the authored scenes first, as slayer does at start.
func Write(ctx context.Context, request Request, output io.Writer) error {
	encoder := json.NewEncoder(output)
	failed := 0
	for _, path := range request.Paths {
		each := inspection{request: request, path: path}
		more, err := each.report(ctx, encoder)
		if err != nil {
			return err
		}
		failed += more
	}
	if failed > 0 {
		return fmt.Errorf("scene-complexity: %d job or frame "+
			"inspections failed; result rows were retained", failed)
	}
	return nil
}

// inspection is one job being reported: what was read of it, and what
// opening it cost, which every one of its rows carries.
type inspection struct {
	request   Request
	path      string
	digest    string
	wanted    job.Job
	parsed    bool
	frames    int
	opened    time.Duration
	allocated uint64
}

// report writes the rows of the job and returns how many failed. It
// has an error only where a row cannot be written.
func (each *inspection) report(ctx context.Context,
	encoder *json.Encoder) (int, error) {
	if err := each.read(); err != nil {
		return each.failure(encoder, err)
	}
	opened, err := each.open(ctx)
	if err != nil {
		return each.failure(encoder, err)
	}
	times := opened.Times()
	each.frames = len(times)
	indices, err := frameIndices(each.request.Frames, each.request.All,
		len(times))
	if err != nil {
		_ = opened.Close()
		return each.failure(encoder, err)
	}
	failed, err := each.samples(encoder, opened, indices, times)
	if err != nil {
		_ = opened.Close()
		return failed, err
	}
	if err := opened.Close(); err != nil {
		more, wrote := each.failure(encoder, errors.New("close: "+
			err.Error()))
		return failed + more, wrote
	}
	return failed, nil
}

// failure writes the row of a failure and counts it.
func (each *inspection) failure(encoder *json.Encoder,
	reason error) (int, error) {
	made := each.base()
	made.Error = reason.Error()
	return failedOnce, encoder.Encode(made)
}

// base is a row with what is known of the job so far: its path and
// digest, and where it has been read, its scene, key and inputs, and
// what opening it cost.
func (each *inspection) base() row {
	made := row{Job: each.path, JobSHA256: each.digest,
		Build: stamped(each.request.Stamp), FrameCount: each.frames,
		OpenNanoseconds:    each.opened.Nanoseconds(),
		OpenAllocatedBytes: each.allocated}
	if each.parsed {
		made.Scene = sceneLabel(each.wanted)
		made.JobKey = each.wanted.Key()
		made.InputPaths = each.wanted.Inputs()
	}
	return made
}

// read reads and checks the job file, and notes the sha256 of its
// bytes as they were before reading. It fails where the file cannot be
// read or checked, or its bytes changed while it was read.
func (each *inspection) read() error {
	source, readErr := os.ReadFile(each.path)
	if readErr == nil {
		each.digest = fmt.Sprintf("%x", sha256.Sum256(source))
	}
	wanted, err := job.Read(each.path)
	if err != nil {
		if readErr != nil {
			err = readErr
		}
		return err
	}
	each.wanted, each.parsed = wanted, true
	confirmed, confirmErr := os.ReadFile(each.path)
	if confirmErr != nil {
		return fmt.Errorf("job source could not be confirmed after "+
			"read: %w", confirmErr)
	}
	if !bytes.Equal(source, confirmed) {
		return errors.New("job source changed while it was being read")
	}
	return nil
}

// open opens a session for the job and notes how long it took and how
// much Go allocated meanwhile.
func (each *inspection) open(ctx context.Context) (*session.Session,
	error) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	started := time.Now()
	stamp, err := sessionStamp(each.request)
	if err != nil {
		return nil, err
	}
	opened, err := session.Open(ctx, each.wanted, stamp)
	each.opened = time.Since(started)
	runtime.ReadMemStats(&after)
	each.allocated = after.TotalAlloc - before.TotalAlloc
	return opened, err
}

// sample is one frame inspected: what it counted, how long it took,
// how much Go allocated meanwhile, and why it failed if it did.
type sample struct {
	complexity session.SceneComplexity
	wall       time.Duration
	allocated  uint64
	err        error
}

// inspect inspects the frame at index of the session.
func inspect(opened *session.Session, index int) sample {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	started := time.Now()
	complexity, err := opened.Inspect(index)
	wall := time.Since(started)
	runtime.ReadMemStats(&after)
	return sample{complexity: complexity, wall: wall,
		allocated: after.TotalAlloc - before.TotalAlloc, err: err}
}

// samples writes a row for each index of the opened session and returns
// how many failed. It has an error only where a row cannot be written.
func (each *inspection) samples(encoder *json.Encoder,
	opened *session.Session, indices []int, times []time.Duration) (int,
	error) {
	failed := 0
	for _, index := range indices {
		got := inspect(opened, index)
		made := each.base()
		made.Frame, made.AtNanoseconds = index, int64(times[index])
		made.SampleNanoseconds = got.wall.Nanoseconds()
		made.SampleAllocatedBytes = got.allocated
		made.Geometry = got.complexity
		if got.err != nil {
			made.Error = got.err.Error()
			failed++
		}
		if err := encoder.Encode(made); err != nil {
			return failed, err
		}
	}
	return failed, nil
}
