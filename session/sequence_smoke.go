package session

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"time"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/gpu"
	milestone "github.com/slayer-engine/slayer/scene/smoke"
)

// sequenceSmoke validates a milestone and its declared input files.
func sequenceSmoke(call pzm.Call, plan sequencePlan) error {
	scene, exists := milestone.Get(plan.smoke)
	if !exists {
		return fmt.Errorf("sequence: no smoke %d", plan.smoke)
	}
	inputs, err := scene.RequireInputs()
	if err != nil {
		return err
	}
	if call.DryRun() {
		return sequenceDryRun(call.Out(), plan)
	}
	return drawSmokeSequence(plan, scene, inputs,
		call.On("resume"), call.Out())
}

// sequenceIdentity collects the image identity shared by both routes.
func sequenceIdentity(plan sequencePlan, raw []byte,
	given asked) sequenceState {
	sum := sha256.Sum256(raw)
	return sequenceState{
		Plan: plan.hash, Scene: hex.EncodeToString(sum[:]),
		Build: build, Built: built,
		Width: given.width, Height: given.height,
		FPS: plan.fps, Frames: plan.frames,
		Complete: map[int]sequenceEntry{},
	}
}

// drawSmokeSequence retains one actual smoke world across camera frames.
func drawSmokeSequence(plan sequencePlan, scene milestone.Smoke,
	inputs []string, resume bool, out io.Writer) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	assets, err := sequenceAssetHash(inputs)
	if err != nil {
		return err
	}
	given := smokeSeen(scene, asked{width: plan.width,
		height: plan.height, samples: plan.rays,
		said:    sizing{width: true, height: true, samples: true},
		scrooge: plan.stamp.scrooge, settings: plan.stamp.settings})
	identity := []byte(fmt.Sprintf("smoke %d", scene.Number))
	expected := sequenceIdentity(plan, identity, given)
	expected.Executable, err = sequenceHash(executable)
	if err != nil {
		return err
	}
	expected.Sources, err = sequenceAssetHash(inputs)
	if err != nil {
		return err
	}
	if expected.Sources != assets {
		return fmt.Errorf("sequence: smoke inputs changed " +
			"during preparation")
	}
	state, err := sequenceFolder(plan.output, expected, resume)
	if err != nil {
		return err
	}
	source := sequenceFrames{plan: plan, given: given}
	return sequencePictures(plan, state, out, source.draw)
}

// smokeSeen is what was asked with a smoke's world in it, kept as a film
// keeps a scene, and its eye; its lens and its rays where nothing said
// them. A smoke's rays of zero or one are one.
func smokeSeen(scene milestone.Smoke, given asked) asked {
	world, eye := scene.Scene()
	given.eye, given.live = &eye, &liveScene{base: *world}
	if !given.said.wide {
		given.wide = scene.Wide / maths.Degree
	}
	if !given.said.samples {
		given.samples = max(scene.Samples, singleRay)
	}
	return given
}

// sequenceFrames owns the retained scene and camera plan during drawing.
type sequenceFrames struct {
	plan  sequencePlan
	given asked
}

// draw samples the shared frame pipeline at the requested absolute time.
func (source sequenceFrames) draw(at time.Duration) (
	*image.RGBA, gpu.Profile, tally, error) {
	return sequencePicture(source.plan, source.given, at)
}

// sequenceAssetHash includes the actual data files, not only their catalogue
// names. Missing files stop a resume just as a changed executable does.
func sequenceAssetHash(paths []string) (string, error) {
	var key strings.Builder
	for _, path := range paths {
		sum, err := sequenceHash(path)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&key, "%d:%s%s", len(path), path, sum)
	}
	raw := []byte(key.String())
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
