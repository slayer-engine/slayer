package door

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/sets"
)

func declareTestSlay(made verbDeclarations, drawer drawing) {
	facts := verb.NewFacts(verb.WritesTo("a clay-ball PNG under SLAYER_RENDERS"),
		verb.Changes, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("test-slay", verb.NoShort, "draw and check a small clay ball",
		"Draw a self-contained golden set and check its rendered light.",
		"Example_testSlay", facts, drawer.testSlay)
}

func (drawer drawing) testSlay(call pzm.Call) error {
	if len(call.Args()) != 0 {
		return errors.New("test-slay takes no arguments")
	}
	if call.DryRun() {
		_, err := fmt.Fprintln(call.Out(), "would draw a clay-ball PNG under the render root")
		return err
	}
	settings := drawer.env.preflightSettings()
	report := RunDrawChecks(settings, localProbe{})
	if !report.OK {
		if err := formatSettingChecks(call.Out(), report.Checks); err != nil {
			return err
		}
		return errors.New("draw settings need attention")
	}
	return drawer.drawClayBall(call, settings.Renders.Value)
}

func (drawer drawing) drawClayBall(call pzm.Call, root string) error {
	started := drawer.env.now()
	path, source, err := clayBallSource(drawer.env.directory)
	if err != nil {
		return err
	}
	wanted, err := job.StillFrom(path, source)
	if err != nil {
		return err
	}
	renderer := "cpu"
	if _, available := (localGPU{}).DeviceName(); available {
		renderer = "gpu"
	}
	wanted, err = wanted.With(job.Renderer(renderer))
	if err != nil {
		return err
	}
	folder, err := clayBallOutput(root, drawer.env.now().Format(dateLayout))
	if err != nil {
		return err
	}
	picture := filepath.Join(folder, "clay-ball.png")
	run := runner{ctx: drawer.env.ctx, out: call.Out(), now: drawer.env.now,
		shop: drawer.shop, wanted: wanted, given: path, at: places{picture: picture},
		env: drawer.env, validateLight: ValidateRenderedImage}
	if err := run.draw(); err != nil {
		return errors.Join(err, os.RemoveAll(folder))
	}
	_, err = fmt.Fprintf(call.Out(), "Clay ball rendered in %s (%s)\n",
		drawer.env.now().Sub(started), renderer)
	return err
}

func clayBallSource(directory string) (string, []byte, error) {
	path := filepath.Join(directory, "sets", "clay-ball.yaml")
	source, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, sets.ClayBall(), nil
	}
	return path, source, err
}

func clayBallOutput(root, date string) (string, error) {
	frames := filepath.Join(root, stillsFolder)
	if err := os.MkdirAll(frames, folderMode); err != nil {
		return "", err
	}
	return os.MkdirTemp(frames, date+"-test-slay-")
}

// ValidateRenderedImage checks every linear RGB channel and requires variation.
// Coverage and depth are geometry metadata. Misses can have infinite depth.
func ValidateRenderedImage(rendered frame.Frame) error {
	if len(rendered.Pix) == 0 {
		return errors.New("rendered image has no pixels")
	}
	first := rendered.Pix[0]
	var varies bool
	for index, pixel := range rendered.Pix {
		if !finiteLight(pixel.R) || !finiteLight(pixel.G) || !finiteLight(pixel.B) {
			return fmt.Errorf("rendered pixel %d has non-finite light", index)
		}
		varies = varies || pixel.R != first.R || pixel.G != first.G || pixel.B != first.B
	}
	if !varies {
		return errors.New("rendered image has uniform light")
	}
	return nil
}

func finiteLight(channel float32) bool {
	value := float64(channel)
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
