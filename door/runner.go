package door

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/janearc/puzzlemouth/share"
	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/gpu"
	"github.com/slayer-engine/slayer/interfaces/file"
	"github.com/slayer-engine/slayer/job"
	"github.com/slayer-engine/slayer/raw"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/trace"
)

// runner draws a planned job and writes what it asks for.
type runner struct {
	ctx    context.Context
	out    io.Writer
	now    func() time.Time
	shop   workshop
	wanted job.Job
	given  string
	at     places
	// keys is the records the film keeps, from the job and the build.
	keys keys
	// replace is whether a still may be drawn over one another job drew.
	replace bool
	// keepFrames is whether working frames are kept once the movie is
	// written.
	keepFrames bool
	// env is what the run reads its cache home from; keeps is whether a
	// still's picture is read from the cache and kept there, which only
	// the real workshop's are; fresh draws regardless of the cache.
	env           Env
	keeps, fresh  bool
	validateLight func(frame.Frame) error
	// pace holds each frame to the share draw was given (pacing.go); nil
	// where it was given none
	pace *share.Idler
}

// kit is what a job's frames are drawn with.
type kit struct {
	source    source
	developer developer
	titles    titler // nil where the job says none
	// rows is where a still's rows are kept and said; nil for a film
	rows *keptRows
}

// keepingSource is a source whose frame keeps its rows as they are
// drawn and takes up those an earlier draw of the same frame kept, as a
// session does; a frame it draws where no rows are kept, on the
// graphics card, says its progress on said.
type keepingSource interface {
	FrameKeeping(ctx context.Context, index int, rows trace.Rows,
		said io.Writer) (drawn, error)
}

// made is one frame, drawn and finished, and where its time went.
type made struct {
	light   *frame.Frame
	picture *image.RGBA
	spent   spent
}

// draw draws the job: every frame drawn, developed, overlaid and
// titled, and each written where the places say, or a scene of maps
// carried through its frames; then the note written. The job is copied
// beside its outputs only once the run is known to be that folder's.
func (run runner) draw() error {
	if _, region := run.wanted.Film().Region(); region {
		if _, isSet := run.wanted.Scene().Set(); !isSet || !run.wanted.Clock().Still() {
			return errors.New("region: only a set still is supported")
		}
	}
	var err error
	if scene, isMaps := mapsOf(run.wanted); isMaps {
		err = run.mapped(scene)
	} else if run.wanted.Clock().Still() {
		err = run.drawStill()
	} else {
		err = run.film()
	}
	if err != nil {
		return err
	}
	if err := run.importReceipt(); err != nil {
		return err
	}
	return run.noted()
}

// drawStill draws a still: refused where it would draw over a picture
// another job drew today, then the job copied, then the frame.
func (run runner) drawStill() error {
	if _, region := run.wanted.Film().Region(); region {
		return run.regionStill()
	}
	if err := run.unclaimed(); err != nil {
		return err
	}
	if err := run.copied(); err != nil {
		return err
	}
	if run.keeping() {
		if served, err := run.keptPicture(); served || err != nil {
			if served && err == nil {
				run.frameEvent(0, spent{}, true, true, false, false, false)
			}
			return err
		}
	}
	tools, err := run.tools()
	if err != nil {
		return err
	}
	tools.rows = run.rowsKept()
	err = run.still(tools)
	tools.rows.close()
	if err == nil {
		tools.rows.forget()
	}
	err = errors.Join(err, tools.source.Close())
	if err != nil || !run.keeping() {
		return err
	}
	return run.keepPicture()
}

// regionStill checks the staged source and development before any output.
func (run runner) regionStill() error {
	if run.at.stood != "" {
		return errors.New("region: writing places is not supported")
	}
	if _, said := run.wanted.Stock(); said {
		return errors.New("region: stock development is not supported")
	}
	if _, said := run.wanted.Titles(); said {
		return errors.New("region: titles are not supported")
	}
	if err := run.unclaimed(); err != nil {
		return err
	}
	tools, err := run.tools()
	if err != nil {
		return err
	}
	if err := run.copied(); err != nil {
		return errors.Join(err, tools.source.Close())
	}
	tools.rows = run.rowsKept()
	err = run.still(tools)
	tools.rows.close()
	if err == nil {
		tools.rows.forget()
	}
	return errors.Join(err, tools.source.Close())
}

// regionDevelopment checks the actual tone used by the developer.
func regionDevelopment(wanted job.Job, fallback colour.Tone) error {
	if _, said := wanted.Film().Region(); !said {
		return nil
	}
	if _, said := wanted.Stock(); said {
		return errors.New("region: stock development is not supported")
	}
	if _, said := wanted.Titles(); said {
		return errors.New("region: titles are not supported")
	}
	if print, said := wanted.Print(); said {
		bloom, _ := print.Bloom()
		if bloom != 0 {
			return errors.New("region: bloom development is not supported")
		}
	} else if fallback.Bloom != 0 {
		return errors.New("region: the scene's bloom development is not supported")
	}
	return nil
}

// light is frame index's light from the kit's source, its rows kept
// where the kit has rows and the source keeps them.
func (tools *kit) light(ctx context.Context, index int) (drawn, error) {
	keeping, keeps := tools.source.(keepingSource)
	if tools.rows == nil || !keeps {
		return tools.source.Frame(ctx, index)
	}
	return keeping.FrameKeeping(ctx, index, tools.rows, tools.rows.out)
}

// keeping is whether this still's picture goes through the cache: the
// real workshop's, and with no raw and no places table asked for, since
// neither is kept.
func (run runner) keeping() bool {
	return run.keeps && run.at.raw == "" && run.at.stood == ""
}

// unclaimed refuses a still whose picture is already in its folder
// under the renders home and was drawn from another job file, by name,
// unless the call says to replace it. The same job file draws again.
func (run runner) unclaimed() error {
	if run.at.copied == "" || run.replace {
		return nil
	}
	if _, err := os.Stat(run.at.picture); err != nil {
		return nil
	}
	given := run.wanted.SetBundle()
	if given == nil {
		var err error
		given, err = os.ReadFile(run.given)
		if err != nil {
			return err
		}
	}
	kept, err := os.ReadFile(run.at.copied)
	if err == nil && bytes.Equal(given, kept) {
		return nil
	}
	return fmt.Errorf("%s was drawn from another job of the same name; "+
		"name this job otherwise, or give --replace to draw over it",
		run.at.picture)
}

// copied copies the file given beside the outputs, where the places say.
func (run runner) copied() error {
	if run.at.copied == "" {
		return nil
	}
	if bundled := run.wanted.SetBundle(); bundled != nil {
		if err := os.MkdirAll(filepath.Dir(run.at.copied), folderMode); err != nil {
			return err
		}
		return replaced(run.at.copied, bundled)
	}
	return copyFile(run.given, run.at.copied)
}

// tools opens the job's source and makes its developer and titles; the
// source is closed again when either cannot be made. What the source's
// staging took from the disk caches is said, a line each.
func (run runner) tools() (*kit, error) {
	if observability.Enabled() {
		started := time.Now()
		defer func() {
			observability.Observe("slayer_scene_setup_seconds", time.Since(started).Seconds())
		}()
	}
	opened, err := run.shop.Source(run.ctx, run.wanted)
	if err != nil {
		return nil, err
	}
	if _, region := run.wanted.Film().Region(); region {
		if err := regionDevelopment(run.wanted, opened.Tone()); err != nil {
			return nil, errors.Join(err, opened.Close())
		}
	}
	if err := run.cached(opened); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	if err := run.placed(opened); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	tools := &kit{source: opened}
	tools.developer, err = run.shop.Developer(run.wanted, opened.Tone())
	if err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	titles, has, err := run.shop.Titler(run.wanted)
	if err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	if has {
		tools.titles = titles
	}
	return tools, nil
}

// noting is a source that says what it took from the disk caches.
type noting interface{ Cached() []string }

// cached says, a line each, what a source's staging took from the disk
// caches or worked out; a source that keeps nothing says nothing.
func (run runner) cached(opened source) error {
	noted, notes := opened.(noting)
	if notes {
		for _, line := range noted.Cached() {
			if _, err := fmt.Fprintln(run.out, line); err != nil {
				return err
			}
		}
	}
	if spectrum, has := opened.(oceanSpectrumNoting); has {
		line, present := spectrum.OceanSpectrumLine()
		if present {
			_, err := fmt.Fprintln(run.out, line)
			return err
		}
	}
	return nil
}

type oceanSpectrumNoting interface {
	OceanSpectrumLine() (string, bool)
}

// frame draws frame index and finishes it, held to the share draw was
// given where it was given one: the frame is a unit of work, begun before
// it is drawn and idled for after, so the draw and the wait together keep
// the share. A frame that failed ends its unit as well, and its own error
// is the one given.
func (run runner) frame(tools *kit, index int, at time.Duration) (made,
	error) {
	if run.pace == nil {
		return run.drawnFrame(tools, index, at)
	}
	if err := run.pace.Begin(); err != nil {
		return made{}, err
	}
	finished, err := run.drawnFrame(tools, index, at)
	idled := run.pace.Idle(run.ctx)
	if err != nil {
		return made{}, err
	}
	return finished, idled
}

// drawnFrame draws frame index and finishes it: developed, the set's hud
// and the titles at film time at drawn on it.
func (run runner) drawnFrame(tools *kit, index int, at time.Duration) (made,
	error) {
	start := run.now()
	light, err := tools.light(run.ctx, index)
	if err != nil {
		return made{}, err
	}
	if measured, ok := light.(interface{ Profile() gpu.Profile }); ok {
		profile := measured.Profile()
		if count := profile.PrimarySamples; count > 0 {
			if _, err := fmt.Fprintf(run.out, "gpu: completed %d primary samples\n", count); err != nil {
				return made{}, err
			}
			if native := profile.Native; native.Queries > 0 {
				_, err := fmt.Fprintf(run.out, "gpu: native closest: %d queries, %d candidates, %d refined, %d software fallbacks\n",
					native.Queries, native.Candidates, native.Refined, native.Fallbacks)
				if err != nil {
					return made{}, err
				}
			}
		}
	}
	drew := run.now()
	if run.validateLight != nil {
		if light.Light() == nil {
			return made{}, errors.New("render did not return a light frame")
		}
		if err := run.validateLight(*light.Light()); err != nil {
			return made{}, err
		}
	}
	picture, err := tools.developer.Develop(index,
		[]*frame.Frame{light.Light()})
	if err != nil {
		return made{}, err
	}
	developed := run.now()
	if err := light.Overlay(picture); err != nil {
		return made{}, err
	}
	if tools.titles != nil {
		if err := tools.titles.Draw(picture, at); err != nil {
			return made{}, err
		}
	}
	titled := run.now()
	if observability.Enabled() {
		observability.Add("slayer_frames_drawn_total", 1)
		observability.Observe("slayer_frame_draw_seconds", drew.Sub(start).Seconds())
		observability.Observe("slayer_frame_develop_seconds", developed.Sub(drew).Seconds())
		observability.Observe("slayer_frame_titles_seconds", titled.Sub(developed).Seconds())
	}
	return made{light: light.Light(), picture: picture,
		spent: spent{draw: drew.Sub(start), develop: developed.Sub(drew),
			titles: titled.Sub(developed)}}, nil
}

// still draws the one frame of a still and writes its picture, and its
// light where the job asks for it.
func (run runner) still(tools *kit) error {
	finished, err := run.frame(tools, nothing, nothing)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(run.at.picture),
		folderMode); err != nil {
		return err
	}
	if err := file.PNG(run.at.picture, finished.picture,
		square); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(run.out, "wrote %s\n",
		run.at.picture); err != nil {
		return err
	}
	if run.at.raw == "" {
		run.frameEvent(0, finished.spent, false, true, false, false, false)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(run.at.raw),
		folderMode); err != nil {
		return err
	}
	if err := raw.Write(run.at.raw, finished.light); err != nil {
		return err
	}
	_, err = fmt.Fprintf(run.out, "wrote %s\n", run.at.raw)
	if err == nil {
		run.frameEvent(0, finished.spent, false, true, false, false, false)
	}
	return err
}

// noted writes the job's note where it can be written, and says why not
// where it cannot.
func (run runner) noted() error {
	if run.at.why != "" {
		_, err := fmt.Fprintf(run.out, "the note is not written: %s\n",
			run.at.why)
		return err
	}
	if run.at.notes == "" {
		return nil
	}
	note, err := newEntry(run.at.folder, run.at.note)
	if err != nil {
		return err
	}
	if err := note.into(run.at.notes); err != nil {
		return err
	}
	_, err = fmt.Fprintf(run.out, "noted %s in %s\n", run.at.folder,
		run.at.notes)
	return err
}
