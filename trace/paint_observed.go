package trace

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/slayer-engine/scrith/observability"
)

// The paint pass reports its stages through internal/observability, as the
// frame and the GPU do. A stage is observed once, when it ends: nothing in
// this file runs per hit, because Observe takes a mutex.

// paintCaptureSeconds names the histogram of reference captures, observed
// once per capture.
const paintCaptureSeconds = "slayer_paint_capture_seconds"

// paintPrepareSeconds names the histogram of hand preparation, observed
// once per hand's PrepareHand, which is where a medium plans.
const paintPrepareSeconds = "slayer_paint_prepare_seconds"

// paintCaptureStage and paintPrepareStage name the memory-stage lines
// written after a capture and after a hand is prepared.
const (
	paintCaptureStage = "paint-capture-after"
	paintPrepareStage = "paint-prepare-after"
)

// observeStage records the seconds since started under name.
func observeStage(name string, started time.Time) {
	observability.Observe(name, time.Since(started).Seconds())
}

// memoryStage is diagnostic only. A missing or failed report does not
// affect a render; enabling it incurs process sampling and stderr I/O.
func memoryStage(stage string) {
	reportMemoryStage(os.Stderr, observability.MemoryStagesEnabled(), stage)
}

// reportMemoryStage writes the memory report for a stage to out when
// enabled, and writes nothing when not.
func reportMemoryStage(out io.Writer, enabled bool, stage string) {
	if enabled {
		_ = observability.WriteMemoryStage(out, stage)
	}
}

// capture takes the reference pictures style asks for, and observes the
// time it took. It refuses a capture on a scene with relativistic fields,
// an invalid spec, and a context that has ended.
func (p *preparedPaint) capture(ctx context.Context, scene *staged, seen view,
	style captureDecl) (PaintInput, error) {
	started := time.Now()
	if err := ctx.Err(); err != nil {
		return PaintInput{}, err
	}
	spec, err := style.Capture(p.camera)
	if err != nil {
		return PaintInput{}, err
	}
	if err := spec.validate(); err != nil {
		return PaintInput{}, err
	}
	if len(scene.fields) != 0 && (spec.Distant != nil || spec.Visible != nil) {
		return PaintInput{}, errors.New("trace: paint reference capture does not support relativistic fields")
	}
	if spec.Visible != nil {
		p.channels |= spec.Visible.Channels
	}
	if spec.Distant != nil {
		p.channels |= spec.Distant.Channels
	}
	endCapture := beginPaintStage(ctx, "capture")
	refs, err := capturePaint(ctx, scene, seen, p.camera, spec, p.ids)
	endCapture()
	memoryStage(paintCaptureStage)
	if err == nil {
		observeStage(paintCaptureSeconds, started)
		recordPaintReferences(ctx, refs)
	}
	return PaintInput{View: p.camera, Refs: refs}, err
}

// prepareSampler has hand build its sampler from input, and observes the
// time it took when it succeeds, as door observes a frame it drew.
func prepareSampler(ctx context.Context, hand Hand, input PaintInput) (HandSampler, error) {
	started := time.Now()
	endPlanning := beginPaintStage(ctx, "planning")
	sampler, err := hand.PrepareHand(ctx, input)
	endPlanning()
	memoryStage(paintPrepareStage)
	if err == nil {
		observeStage(paintPrepareSeconds, started)
	}
	return sampler, err
}

// preparePass has a pass build its sampler from input: a hand's post-light
// step, or the picture-wide pass. It is preparation as a hand's is, and is
// observed under the same name when it succeeds.
func preparePass(ctx context.Context, pass PaintPass, input PaintInput) (PaintSampler, error) {
	started := time.Now()
	endPlanning := beginPaintStage(ctx, "planning")
	sampler, err := pass.Prepare(ctx, input)
	endPlanning()
	memoryStage(paintPrepareStage)
	if err == nil {
		observeStage(paintPrepareSeconds, started)
	}
	return sampler, err
}
