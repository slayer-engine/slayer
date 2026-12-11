package session

// A set lit by a sun the earth hides, an hour after sunset, is lit by
// the twilight that sun leaves in the air: moonlight's single
// scattering of sunlight, computed, and not a black sky.
//
// Its exposure is the job's or the film's where either says one, and
// else the meter's: a level grey card under the twilit sky reads its
// own reflectance, as an air's meter reads one under its sun and sky. A
// sun still above the dip of the horizon from the lowest ground leaves
// the sky black, as it always did.

import (
	"errors"
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/spectrum"
	"github.com/slayer-engine/slayer/set"
)

const (
	// cardRings is how many rings of heights from the zenith down to the
	// horizon the meter sums a sky in: picked, a twilit sky being smooth.
	cardRings = 24
	// cardRounds is how many ways round the horizon: picked, twice the
	// rings, so a cell is about square.
	cardRounds = 48
	// cardMiddle is where in its cell the meter looks: the middle.
	cardMiddle = 0.5
	// unitExposure is the exposure the meter works a sky at: one, so the
	// light the card takes is in the kit's own watts.
	unitExposure = 1
)

// quarterTurn is the zenith's height over the horizon, in radians.
const quarterTurn = math.Pi / 2

// errTooDark refuses a twilit sky that sends a level card no light.
var errTooDark = errors.New("the twilit sky sends no light to meter " +
	"by: say an exposure")

// twilight is the sky and exposure of a set whose sun the earth hides:
// the twilit sky at the exposure the job, the film or the meter gives.
func (stage *staging) twilight(read set.Set) error {
	sun, _ := read.Sunlit()
	_, altitude := sun.Where()
	if !(altitude < -stage.dip()) {
		stage.world.Sky = sky.Gradient{}
		return nil
	}
	exposure, metered, err := exposureFor(stage.given,
		func() (float64, error) { return stage.twilightMeter(sun) })
	if err != nil {
		return fmt.Errorf("%s: %w", stage.given.set, err)
	}
	stage.given.exposure, stage.given.metered = exposure, metered
	dusk, err := stage.twilit(sun)
	if err != nil {
		return err
	}
	stage.world.Sky = dusk
	stage.made.sky = fmt.Sprintf("the twilit sky of a sun %.2f degrees "+
		"down; exposure %.4g, metered %t", altitude, exposure, metered)
	return nil
}

// twilightMeter is the exposure at which a level grey card under the
// twilit sky reads its own reflectance: the card sends its reflectance
// over pi of what lands on it, so the exposure is pi over the luminance
// of what lands.
func (stage *staging) twilightMeter(sun set.Sun) (float64, error) {
	azimuth, altitude := sun.Where()
	unit, note, err := keptSky(measure.Metres(stage.lowest),
		skyward(azimuth, altitude), spectrum.Sunlight(), unitExposure,
		"the twilit sky, metered")
	stage.given.cached = append(stage.given.cached, note)
	if err != nil {
		return 0, err
	}
	return cardExposure(unit)
}

// cardExposure is pi over the luminance a level card takes from a sky,
// or why there is none.
func cardExposure(over sky.Sky) (float64, error) {
	landing := levelCard(over).Luminance()
	if !(landing > 0) {
		return 0, errTooDark
	}
	return math.Pi / landing, nil
}

// levelCard is the light a level card takes from a sky: the sky's light
// from every way above the horizon, by how squarely it lands, summed over
// rings of height and ways round by the midpoint rule. An even sky of one
// gives pi.
func levelCard(over sky.Sky) maths.Light {
	var sum maths.Light
	ring, round := quarterTurn/cardRings, fullTurn/cardRounds
	for i := range cardRings {
		fromTop := (float64(i) + cardMiddle) * ring
		sine, cosine := math.Sincos(fromTop)
		for j := range cardRounds {
			way := (float64(j) + cardMiddle) * round
			across, along := math.Sincos(way)
			toward := maths.V(sine*along, cosine, sine*across)
			sum = sum.Add(over.Light(toward).Scale(
				cosine * sine * ring * round))
		}
	}
	return sum
}
