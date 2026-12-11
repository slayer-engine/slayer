package named

import (
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

const rapFilmSchoolPacket = 23

// stageRapFilmSchool builds an animated Pacific sardine school mover for the pursuit film.
func stageRapFilmSchool(book *manufacture.FishProfiles, voxelFish bool, count int, glint bool,
	member func(float64, int) maths.Vec,
) (shelfMover, error) {
	kind, err := book.NewPacificSardine(manufacture.FishOptions{VoxelSculpt: voxelFish})
	if err != nil {
		return nil, err
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		parts := make([]thing.Thing, 0, 4*count)
		second := clock.Seconds()
		variants := 4
		if count > rapFilmSchoolPacket {
			variants = 8
		}
		for variant := range variants {
			stock, err := manufacture.MakeAtTime(kind, manufacture.Sow(uint64(1150+variant)), "quick",
				clock+time.Duration(variant)*83*time.Millisecond)
			if err != nil {
				return nil, err
			}
			prototype, err := stock.Prepare()
			if err != nil {
				return nil, err
			}
			var reflective *thing.Material
			for index := variant; index < count; index += variants {
				origin := member(second, index)
				travel := member(second+.02, index).Sub(member(second-.02, index))
				bank := .24 * math.Sin(float64(index)*.51+second*3.2)
				scale := .98 + .10*float64(index%4)
				if glint {
					bank += .29 * math.Sin(3.8*second-.49*float64(index/rapFilmSchoolPacket))
				}
				fish, err := prototype.Things(maths.NewSubspace(origin, reefFishFacing(travel, bank), scale))
				if err != nil {
					return nil, err
				}
				if glint {
					for i := range fish {
						look := fish[i].Material
						if look.Name != "pacific-sardine painted voxel skin" && look.Name != "pacific-sardine skin" {
							continue
						}
						if reflective == nil {
							silver := *look
							silver.Gloss = max(look.Gloss, .54)
							silver.Satin = .29
							reflective = &silver
						}
						fish[i].Material = reflective
					}
				}
				parts = append(parts, fish...)
			}
		}
		return parts, nil
	}, nil
}

var rapFilmCutaways = [...]float64{rapPursuitCut, 6.15, 7.04, 28.92, 30.16, 38.28, 38.80}

// rapReviewChaseEye returns the elevated chase review camera placement and field of view.
func rapReviewChaseEye(seconds float64) (maths.Subspace, float64, float64) {
	eye, wide, distance := rapFilmEye(seconds)
	// Look down across the body so a grazing surface reflection does
	// not crowd the chase or hide the articulated fluke.
	target := eye.Out(maths.V(0, -distance*math.Tan(19*maths.Degree), -distance))
	return rapWorldCamera(eye.Origin, target, wide/maths.Degree)
}

// rapReviewChorusEye returns the chorus review camera framing the mollusc clearing at seconds.
func rapReviewChorusEye(seconds float64) (maths.Subspace, float64, float64) {
	along := maths.Smooth(27.75, 31.75, seconds)
	return rapWorldCamera(maths.V(201.4+.65*along, -6.0+.30*along, 230.15-.35*along),
		maths.V(201.65-.30*along, -7.45, 246.9), 72)
}

// rapFilmEye returns the cut-aware camera placement, field of view and distance at seconds.
func rapFilmEye(seconds float64) (maths.Subspace, float64, float64) {
	switch {
	case seconds < rapPursuitCut:
		from := maths.V(197+2.8*seconds+2.5*maths.Smooth(2.6, 4.5, seconds),
			-.92, 269.8+.36*seconds)
		target := maths.V(194.9+3.6*seconds+2*maths.Smooth(.3, 4.2, seconds),
			-5.35, 258.5+.65*seconds)
		return rapWorldCamera(from, target, 101-8*rapPulse(seconds, .5, 2.45, 4.75))
	case seconds >= 6.15 && seconds < 7.04:
		return rapWorldCamera(maths.V(201.1, -1.85, 279.4), maths.V(201.1, -6.4, 258.4), 70)
	case seconds >= 28.92 && seconds < 30.16:
		eye, _ := mosasaurRapChorusCamera()
		return eye, 68 * maths.Degree, 14.78
	case seconds >= 38.28 && seconds < 38.80:
		return rapWorldCamera(maths.V(202.2, -5.7, 235.4), maths.V(201.2, -8.65, 256), 68)
	case seconds >= 17*4*mosasaurRapBeat && seconds < 19*4*mosasaurRapBeat:
		return rapWorldCamera(maths.V(220, -2.4, 288.8), maths.V(224, -5.8, 265), 74)
	}

	centre, heading, _ := rapFilmPredatorPose(seconds)
	offset, aim, wide := mosasaurRapCamera(seconds)
	open := maths.Smooth(47*maths.Degree, 67*maths.Degree, wide)
	// In the wide setups the camera trails the moving body and opens to
	// the school, retaining travel against the fixed reef.
	rail := max(0, seconds-.68*open)
	position := rapFilmPredator(rail)
	tangent := rapFilmPredator(rail + .06).Sub(rapFilmPredator(rail - .06))
	yaw := maths.Rotation(maths.Up, math.Atan2(-tangent.Z, tangent.X))
	from := position.Add(yaw.Out(offset.Add(maths.V(-.4*open, .95*open, 4.2*open))))
	from.Y = min(-1.15, from.Y)
	target := centre.Add(heading.Out(aim))
	target = target.Scale(1 - .19*open).Add(rapFilmSchool(seconds).Scale(.19 * open))
	return maths.NewSubspace(from, maths.LookAt(from, target), 1), wide + 8*open*maths.Degree,
		from.Sub(target).Len()
}
