package demo

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/slayer/interfaces/file"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/scene/smoke"
	"github.com/slayer-engine/slayer/trace"
)

// ShowSmoke draws a real milestone without claiming a smokejudge verdict.
func ShowSmoke(showing Showing, given Preview, scene smoke.Smoke) error {
	name := fmt.Sprintf("smoke-%d.png", scene.Number)
	target := filepath.Join(given.Output, name)
	if showing.DryRun {
		_, err := fmt.Fprintf(showing.Out,
			"would draw smoke %d, %s -> %s\n",
			scene.Number, scene.Name, target)
		return err
	}
	if _, err := scene.RequireInputs(); err != nil {
		return err
	}
	rays := max(given.Rays, scene.Samples)
	if err := given.CheckSamples(rays); err != nil {
		return err
	}
	picture, err := drawSmoke(scene, given)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(given.Output, 0755); err != nil {
		return err
	}
	if err := file.PNG(target, picture, one); err != nil {
		return err
	}
	if showing.Terminal {
		err := terminalPreview(showing.Out, picture, given)
		if err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(showing.Out, target)
	return err
}

// drawSmoke uses the actual milestone scene, camera and development. This is a
// preview, not smokejudge's terminal/reference comparison or a passing verdict.
func drawSmoke(scene smoke.Smoke, given Preview) (*image.RGBA, error) {
	world, eye := scene.Scene()
	lens, err := film.PinholeOf(scene.Wide)
	if err != nil {
		return nil, err
	}
	frame, err := trace.Sampled(world, eye, *lens, nothing,
		given.Width, given.Height, max(given.Rays, scene.Samples))
	if err != nil {
		return nil, err
	}
	picture := scene.Tone.Develop(frame)
	if scene.Gauge.Width > nothing && scene.Gauge.Height > nothing {
		picture = colour.Masked(picture, scene.Gauge.Aspect(), one)
	}
	return picture, nil
}
