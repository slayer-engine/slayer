package door

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/slayer-engine/slayer/interfaces/gif"
	"github.com/slayer-engine/slayer/job"
)

// checkGIF checks animation settings only when a GIF destination is requested.
func checkGIF(wanted job.Job, at places) error {
	if at.gif == "" {
		return nil
	}
	if at.gif == at.frames || at.gif == at.movie {
		return fmt.Errorf("gif: give the GIF its own output path")
	}
	if rate, _ := wanted.Clock().Rate(); rate < 1 || rate > gif.MaxRate {
		return fmt.Errorf("gif: rate must be 1–%d fps for positive frame delays", gif.MaxRate)
	}
	if size, known := knownSize(wanted); known {
		return gif.CheckSize(size)
	}
	return nil
}

// writeGIF opens the animation at the first developed picture.
func writeGIF(run runner, opened **gif.Writer, index int, picture *image.RGBA) error {
	path := run.at.gif
	if path == "" {
		return nil
	}
	if picture == nil {
		return fmt.Errorf("gif: frame %d has no developed picture", index)
	}
	if *opened == nil {
		size := picture.Bounds().Size()
		if err := gif.CheckSize(size); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), folderMode); err != nil {
			return err
		}
		clock := run.wanted.Clock()
		rate, _ := clock.Rate()
		var err error
		*opened, err = gif.New(run.ctx, path, size, rate, clock.Frames())
		if err != nil {
			return err
		}
	}
	return (*opened).Frame(index, picture)
}
