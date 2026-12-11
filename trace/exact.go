package trace

import (
	"fmt"
	"image"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Exact traces exactly count rays per pixel, using film's low-discrepancy
// places and averaging linear light and coverage. Unlike Sampled, count is a
// total, not the number along each side. A grid filter uses the box shape for
// this arbitrary-count operation; legacy Sampled keeps its regular grid.
// This primitive is not yet connected to the job or GPU paths.
func Exact(world *thing.World, eye maths.Subspace, lens film.Sensor,
	moment time.Duration, width, height, count int,
	media []InitialMedium) (*frame.Frame, error) {
	return ExactKept(world, eye, lens, moment, width, height, count, media, Keeping{})
}

// ExactKept traces a total count per pixel, stopping between samples and
// retaining complete picture rows through keeping. Kept rows must be keyed
// by the caller to the exact sample count and every other drawing input.
func ExactKept(world *thing.World, eye maths.Subspace, lens film.Sensor,
	moment time.Duration, width, height, count int,
	media []InitialMedium, keeping Keeping) (*frame.Frame, error) {
	seen, err := newView(world, eye, lens, moment, width, height, 1)
	if err != nil {
		return nil, err
	}
	if count < 1 || count > mostPixels/width/height {
		return nil, fmt.Errorf("trace: %d samples per pixel at %d by %d exceeds the supported ray count", count, width, height)
	}
	if lens == nil {
		lens = film.Pinhole{}
	}
	if _, ok := lens.(film.Placed); !ok && count > 1 {
		return nil, fmt.Errorf("trace: exact sampling requires a lens that can look through a place in a pixel")
	}
	seen.lens = lens
	seen, err = seen.withInitialMedia(media)
	if err != nil {
		return nil, err
	}
	if keeping.told() {
		return nil, keeping.stop.Err()
	}
	scene, err := seen.staging()
	if err != nil {
		return nil, err
	}
	return exactStaged(seen, scene, count, keeping)
}

// exactStaged draws the whole view of a staged scene with count rays to
// each pixel and returns the picture. See exactRegionStaged.
func exactStaged(seen view, scene *staged, count int, keeping Keeping) (*frame.Frame, error) {
	return exactRegionStaged(seen, scene, count, keeping, image.Rect(0, 0, seen.width, seen.height))
}

// exactRegionStaged draws the box of the view with count rays to each
// pixel, placed by the film's ramp, and averages them. A scene that tells
// its walks is drawn without row keeping. It returns the scene's refusal,
// or the draw's error where the keeping stopped it.
func exactRegionStaged(seen view, scene *staged, count int, keeping Keeping, box image.Rectangle) (*frame.Frame, error) {
	width, height := seen.width, seen.height
	wide := seen.wide()
	ramp, _ := seen.world.Filter.Ramp()
	if scene.walked != nil {
		keeping.rows = nil
	}
	drawn, drawErr := exactRows(keeping, box.Dx(), box.Dy(), func(x, y int) (frame.Pixel, bool) {
		x, y = x+box.Min.X, y+box.Min.Y
		return exactMean(count, func(index int) (frame.Pixel, bool) {
			if keeping.told() {
				return frame.Pixel{}, false
			}
			across, down := film.Place(index, count, ramp)
			ray := film.LookThrough(seen.eye, seen.lens, x, y, across, down, width, height, maths.Band{})
			asked := look{ray: ray, pixel: wide, grain: wide}
			seen.start(&asked)
			if seen.prepared != nil {
				asked = seen.prepared.startExact(asked, sampleUV(x, y, across, down, width, height), x, y, index, count)
			}
			return shade(scene, asked), true
		})
	}, func() bool { return scene.refusal() == nil })
	if err := scene.refusal(); err != nil {
		return nil, err
	}
	if drawErr != nil {
		return nil, drawErr
	}
	return drawn, nil
}
