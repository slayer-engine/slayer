package trace

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

type oceanSkySource struct {
	airToward, towardWater maths.Vec
	radiance               maths.Light
	factor                 float64
}

// stageOceanSkySources precomputes equal-solid-angle sky sources refracted across the mean sea plane.
func (scene *staged) stageOceanSkySources(samples int) {
	if scene.lighting == nil || samples <= 0 {
		return
	}
	scene.oceanSun.skySources = make([]oceanSkySource, samples)
	for index, way := range equalSolidAngleSkyDirections(samples) {
		scene.oceanSun.skySources[index] = scene.prepareOceanSkySource(way)
	}
}

// The incident air direction and its planar refraction are fixed for the
// frame. Boundary hits, shadows and path-length attenuation still vary
// at each water sample.
func (scene *staged) prepareOceanSkySource(airToward maths.Vec) oceanSkySource {
	airToward = airToward.Unit()
	cosAir := airToward.Y
	if !(cosAir > 0) || !finite(cosAir) {
		return oceanSkySource{}
	}
	water := scene.oceanSun.material
	incoming, total := refracted(airToward.Neg(), maths.Up, water.Dense())
	if total || incoming == (maths.Vec{}) {
		return oceanSkySource{}
	}
	towardWater := incoming.Neg().Unit()
	cosWater := towardWater.Y
	if !(cosWater > 0) || !finite(cosWater) {
		return oceanSkySource{}
	}
	transmitted := 1 - water.SplitsBetween(cosAir, water.Dense())
	// Radiance scaling and the Snell solid-angle Jacobian cancel the
	// index-squared factors, leaving the cosine ratio.
	return oceanSkySource{airToward: airToward, towardWater: towardWater,
		radiance: scene.lighting.Light(airToward),
		factor:   transmitted * cosAir / cosWater}
}

// oceanDiffuseSkyAtSample estimates the incident single-scatter source at one
// water sample. It integrates the staged air-side sky over equal-solid-angle
// directions, maps each through the authored horizontal mean plane, and
// includes water-path Beer attenuation. Wave-resolved refraction is not
// modeled.
func oceanDiffuseSkyAtSample(scene *staged, point maths.Vec,
	seen look, viewDirection maths.Vec,
) maths.Light {
	return oceanDiffuseSkyWithPhase(scene, point, seen, viewDirection,
		cloudPhaseSelection{})
}

// oceanDiffuseSkyWithPhase is oceanDiffuseSkyAtSample with the cloud phase
// taken from phaseChoice.
func oceanDiffuseSkyWithPhase(scene *staged, point maths.Vec,
	seen look, viewDirection maths.Vec, phaseChoice cloudPhaseSelection,
) maths.Light {
	ocean := scene.oceanSun
	if ocean == nil || len(ocean.skySources) == 0 {
		return maths.Light{}
	}
	viewDirection = viewDirection.Unit()
	if viewDirection == (maths.Vec{}) ||
		!finite(viewDirection.X, viewDirection.Y, viewDirection.Z) {
		markClearInscatterFault(scene, clearInscatterNumericalOverflow)
		return maths.Light{}
	}
	var sum maths.Light
	weight := 2 * math.Pi / float64(len(ocean.skySources))
	for _, source := range ocean.skySources {
		towardWater, incident, usable := scene.oceanSkyLightFrom(point,
			seen, source)
		if !usable {
			return maths.Light{}
		}
		if incident == (maths.Light{}) {
			continue
		}
		cosine := math.Max(-1, math.Min(1, towardWater.Dot(viewDirection)))
		phase := phaseChoice.at(cosine, ocean.medium.Phase())
		increment := incident.Scale(phase * weight)
		sum = sum.Add(increment)
		if !finite(phase, sum.R, sum.G, sum.B) {
			markClearInscatterFault(scene, clearInscatterNumericalOverflow)
			return maths.Light{}
		}
	}
	return sum
}

// oceanSkyLightFrom returns the source direction and transmitted radiance
// from one air-side sky direction. The product of refractive radiance scaling
// and Snell's solid-angle Jacobian is T*cosAir/cosWater. Sampling is in dΩ_air,
// hence no additional n² factor belongs in the quadrature weight.
func (scene *staged) oceanSkyLightFrom(from maths.Vec, seen look,
	source oceanSkySource,
) (towardWater maths.Vec, incident maths.Light, usable bool) {
	ocean := scene.oceanSun
	if ocean == nil || ocean.placedBoundary == nil ||
		source.towardWater == (maths.Vec{}) ||
		!finite(from.X, from.Y, from.Z) {
		scene.oceanSunFault.Store(oceanSunInvalidPath)
		return maths.Vec{}, maths.Light{}, false
	}
	active := activeClearMedium(seen)
	if active == nil || !sameClearMedium(active, ocean.medium) {
		scene.oceanSunFault.Store(oceanSunInvalidPath)
		return maths.Vec{}, maths.Light{}, false
	}
	towardWater = source.towardWater
	ray := maths.Ray{At: from, Dir: towardWater}
	waterDistance, intersects := ocean.placedBoundary.meet(ray, 0,
		math.Inf(1))
	if !intersects {
		scene.recordOceanSunPathMiss(ray, from, seen)
		scene.oceanSunFault.Store(oceanSunNoBoundary)
		return maths.Vec{}, maths.Light{}, false
	}
	if !(waterDistance > 0) || !finite(waterDistance) {
		scene.oceanSunFault.Store(oceanSunInvalidPath)
		return maths.Vec{}, maths.Light{}, false
	}
	crossing := ray.Point(waterDistance)
	if !finite(crossing.X, crossing.Y, crossing.Z) {
		scene.oceanSunFault.Store(oceanSunInvalidPath)
		return maths.Vec{}, maths.Light{}, false
	}
	if scene.crowd.blockedExcept(ray, waterDistance, ocean.boundary) ||
		scene.crowd.blockedExcept(maths.Ray{At: crossing,
			Dir: source.airToward}, math.Inf(1), ocean.boundary) {
		return towardWater, maths.Light{}, true
	}
	if source.radiance == (maths.Light{}) {
		return towardWater, maths.Light{}, true
	}
	metres := waterDistance * ocean.metresPerUnit
	extinction := ocean.medium.Extinction()
	attenuation := maths.RGB(beerClear(extinction.R, metres),
		beerClear(extinction.G, metres), beerClear(extinction.B, metres))
	incident = source.radiance.Times(attenuation).Scale(source.factor)
	incident = incident.Times(paintedClear(scene.volumes, from,
		towardWater, waterDistance))
	if !finite(source.factor, metres, incident.R, incident.G, incident.B) {
		scene.oceanSunFault.Store(oceanSunInvalidPath)
		return maths.Vec{}, maths.Light{}, false
	}
	return towardWater, incident, true
}
