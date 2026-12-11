package session

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/render/colour"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/stage"
)

// nothing is no amount at all.
const nothing = 0 // defined: no amount at all

// unshifted is no shift: the zero place.
var unshifted maths.Vec

// worldOnly is whether a set is drawn from its world half alone: it says
// a world, and no terrain, planet, things or stands for hillside to stand
// anything on.
func worldOnly(read set.Set) bool {
	return stage.WorldOnly(read) || attachedActorsWorld(read)
}

// saysFilm is whether a film says anything: a size, a lens, an exposure,
// a print or a rig. a film that says none is no film, and a set drawn from
// its world half has to say one; a size it does not say is the one the
// command's -w, -h and -n say.
func saysFilm(film set.Film) bool {
	width, _, _ := film.Size()
	_, _, printed := film.Print()
	_, rigged := film.Rig()
	return width > nothing || positive(film.Wide()) ||
		positive(film.Exposure()) || printed || rigged
}

// positive is whether a number is more than nought.
func positive(x float64) bool { return x > nothing }

// nowhere answers a camera that stands off an asset: a set drawn from its
// world half places none of its assets, so such a camera is refused by
// name.
func nowhere(string) (maths.Vec, bool) { return unshifted, false }

// drawing is what staging a set drawn from its world half came to: the
// world, its tally and what was asked with the set in it, or why not.
type drawing struct {
	world *thing.World
	made  tally
	given asked
	err   error
}

// results are the drawing as staged gives them.
func (done drawing) results() (*thing.World, tally, asked, error) {
	return done.world, done.made, done.given, done.err
}

// refused is a drawing that failed, with what was asked as it was.
func refused(given asked, err error) drawing {
	return drawing{given: given, err: err}
}

// stagedWorld is a set drawn from its world half alone, staged as stage.World
// stages it: the set's own lamps and sky, and no light of hillside's.
//
// The job selects a named camera or the first camera; a body-local
// camera may set the origin and its own lens. A film that
// says a print is developed by it, with the film's exposure; the lens is
// the film's width, which a film that says none leaves as the pinhole's
// own.
func stagedWorld(read set.Set, given asked) drawing {
	said, _ := read.World()
	if err := refuseWorldOnlyOceanSun(read, given.set); err != nil {
		return refused(given, err)
	}
	camera := given.camera
	if camera == "" {
		if cameras := read.Cameras(); len(cameras) > 0 {
			camera = cameras[0]
		}
	}
	shot, shift, framed, err := read.FramedWorldShot(camera)
	if err != nil {
		return refused(given, fmt.Errorf("%s: %w", given.set, err))
	}
	world := thing.NewWorld()
	if framed {
		if err := refuseBodyLocalWorld(read, said, given); err != nil {
			return refused(given, fmt.Errorf("%s: camera %s: %w", given.set, camera, err))
		}
	}
	opts := stage.WorldOptions{EpochCPU: true}
	levelled := said.HasVoxelDetail()
	if levelled {
		if !framed {
			shot, err = worldOnlyShot(read, camera, voxelWorldWhere(read, said, shift))
			if err != nil {
				return refused(given, fmt.Errorf("%s: %w", given.set, err))
			}
		}
		forDetail := given
		if _, optics := shot.Optics(); !framed && !given.said.wide && !optics {
			film, _ := read.Film()
			forDetail.wide = film.Wide()
			forDetail.said.wide = true
		}
		eye, err := detailEye(forDetail, shot)
		if err != nil {
			return refused(given, fmt.Errorf("%s: %w", given.set, err))
		}
		opts.VoxelEye = &eye
	}
	if err := stage.AddWithOptions(world, said, shift, opts); err != nil {
		return refused(given, fmt.Errorf("%s: %w", given.set, err))
	}
	world.VolumeIllumination = read.VolumeIllumination()
	making := &staging{given: given, world: world,
		places: map[string]maths.Vec{}, worldShift: shift}
	if len(read.Texts()) > 0 {
		if !read.InSpace() {
			return refused(given, fmt.Errorf("%s: text needs terrain or setting: space for a flat baseline", given.set))
		}
		if err := making.flatLetters(read, said.Unit()); err != nil {
			return refused(given, err)
		}
	}
	if err := making.attachBodyActors(read, said, framed); err != nil {
		return refused(given, fmt.Errorf("%s: %w", given.set, err))
	}
	if read.Light() == "moon" {
		if world.Sky != nil {
			return refused(given, fmt.Errorf("%s: world-only light: moon cannot replace an authored world sky", given.set))
		}
		if err = making.mooned(read); err != nil {
			return refused(given, fmt.Errorf("%s: %w", given.set, err))
		}
	}
	if err = making.tagOceanDirectMoon(read); err != nil {
		return refused(given, err)
	}
	if ocean := world.OceanSurface; ocean != nil && ocean.DirectMoonMeanPlane {
		tag := making.given.oceanSunTag
		ocean.SunRoute, ocean.SunLampIndex, ocean.FillLampIndex =
			tag.route, tag.sun, tag.fill
	}
	if !framed && !levelled {
		shot, err = worldOnlyShot(read, given.camera, making.where)
		if err != nil {
			return refused(given, fmt.Errorf("%s: %w", given.set, err))
		}
	}
	if err := making.given.withShotOptics(shot); err != nil {
		return refused(given, err)
	}
	if err = making.given.withShotMedia(shot, said.Unit()); err != nil {
		return refused(given, fmt.Errorf("%s: %w", given.set, err))
	}
	if err = making.given.resolveOceanInitialMedium(world); err != nil {
		return refused(given, fmt.Errorf("%s: %w", given.set, err))
	}
	if err = making.flatAir(read); err != nil {
		return refused(given, err)
	}
	given = making.given
	eye := shot.Eye()
	given.eye = &eye
	film, _ := read.Film()
	if !given.said.wide && given.shotOptics.Projection() == "" {
		given.wide = film.Wide()
		if framed {
			given = given.lensOf(shot)
		}
	}
	given.print = filmPrint(film)
	if exposure, says := worldExposure(given, film); says {
		// the job's exposure, or else the film's, develops the picture,
		// through the set's print or hillside's own: a world of a set's
		// pieces has no lamps of hillside's for it to scale
		tone := given.tone()
		tone.Exposure = exposure
		given.print = &tone
	}
	lines, err := making.starred(read, given, eye.Origin, unexposed)
	if err != nil {
		return refused(given, err)
	}
	given.departures = append(given.departures, lines...)
	if given.overlay, err = making.overlaid(read); err != nil {
		return refused(given, err)
	}
	return drawing{world: world, made: talliedWorld(world), given: given}
}

// worldExposure is the exposure a picture of a set's world half is
// developed at, and whether there is one: the job's where it says one,
// else the film's where the set's film says one. With neither the
// picture is developed as hillside does, unexposed.
func worldExposure(given asked, film set.Film) (float64, bool) {
	if given.said.exposure {
		return given.exposure, true
	}
	if exposure := film.Exposure(); positive(exposure) {
		return exposure, true
	}
	return nothing, false
}

// worldOnlyShot preserves the world-half camera rule: a named camera is
// selected directly; otherwise only the first authored camera is made.
func worldOnlyShot(read set.Set, name string, where set.Where) (set.Shot, error) {
	if name != "" {
		return namedShot(read, name, where, nil)
	}
	for _, each := range read.Cameras() {
		return read.Shot(each, where)
	}
	return set.Shot{}, errors.New("no camera")
}

// filmPrint is the print a film says, with its exposure, or nil where it
// says none.
func filmPrint(film set.Film) *colour.Tone {
	if _, _, says := film.Print(); !says {
		return nil
	}
	tone := stage.Print(film)
	return &tone
}

// stagedPrint is the print a film says for a set whose light the session
// stages: its knee and top. Its exposure is left out, because staging
// has already scaled the lamps by it, and the picture is not exposed twice.
// It is nil where the film says no print.
func stagedPrint(film set.Film) *colour.Tone {
	tone := filmPrint(film)
	if tone != nil {
		tone.Exposure = nothing
	}
	return tone
}

// talliedWorld is what a world of a set's pieces came to: its things and
// the faces of their shapes, and its lamps.
func talliedWorld(world *thing.World) tally {
	made := tally{things: len(world.Things), lamps: len(world.Lamps)}
	for _, each := range world.Things {
		made.faces += facesIn(each.Shape)
	}
	made.kept = made.faces
	return made
}

// tone is how the picture is developed: through the print its film says,
// where it says one, and else through hillside's own.
func (given asked) tone() colour.Tone {
	if given.print != nil {
		return *given.print
	}
	return developing
}
