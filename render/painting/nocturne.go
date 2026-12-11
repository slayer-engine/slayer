package painting

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// nocturneLight is the night colour for one ray direction. A sky ray gets
// the painted sky, with its hills and stars. Any other ray gets an ink
// chosen by the luminance the ray traced. Both carry the same brush marks.
func nocturneLight(direction maths.Vec, luminance float64, sky bool) maths.Light {
	azimuth := math.Atan2(direction.X, direction.Z)
	elevation := math.Atan2(direction.Y, math.Hypot(direction.X, direction.Z))
	stroke := brushMarks(direction, azimuth, elevation)
	if sky {
		return nightPlate(azimuth, elevation, stroke)
	}
	return nightInk(luminance, stroke)
}

// brushMarks is a stroke value for a direction: long curved bands that
// follow the elevation, bent by noise and tapering along the azimuth. It
// is positive on a stroke and negative between them, and is the same for
// the same direction.
func brushMarks(direction maths.Vec, azimuth, elevation float64) float64 {
	const brushSeed = 71
	pigment := noise.Gradient(brushSeed, 58*direction.X,
		58*direction.Y, 58*direction.Z)
	bend := elevation + 0.09*math.Sin(6*azimuth+5*elevation) +
		0.035*math.Sin(13*azimuth-9*elevation) + 0.008*pigment
	course := 0.5 + 0.5*math.Sin(160*bend+1.2*math.Sin(24*azimuth))
	taper := 0.5 + 0.5*math.Sin(95*azimuth+34*elevation+4*pigment)
	ridge := maths.Smooth(0.34, 0.90, course)
	return 1.7*ridge*(0.35+0.65*taper) - 0.60 + 0.45*pigment
}

// nightInk picks one of four dark blues by the luminance traced, brighter
// light giving a lighter blue, and brightens or darkens it by the stroke.
func nightInk(luminance, stroke float64) maths.Light {
	var ink maths.Light
	switch {
	case luminance < 0.025:
		ink = maths.RGB(0.012, 0.032, 0.060)
	case luminance < 0.12:
		ink = maths.RGB(0.025, 0.067, 0.108)
	case luminance < 0.45:
		ink = maths.RGB(0.052, 0.128, 0.180)
	default:
		ink = maths.RGB(0.120, 0.221, 0.252)
	}
	return ink.Scale(1 + 0.17*stroke)
}

// nightPlate is the painted sky for a direction: dark ground below a far
// ridge, a lighter hill band, and above them a sky that shades from
// horizon to zenith with stars laid over it. The stroke modulates each.
func nightPlate(azimuth, elevation, stroke float64) maths.Light {
	hill := -0.015 + 0.032*math.Sin(9*azimuth) + 0.018*math.Sin(17*azimuth)
	ridge := hill - 0.07 + 0.026*math.Sin(12*azimuth+0.8)
	if elevation < ridge {
		return maths.RGB(0.006, 0.018, 0.034).Scale(1 + 0.14*stroke)
	}
	if elevation < hill {
		return maths.RGB(0.017, 0.048, 0.076).Scale(1 + 0.25*stroke)
	}
	horizon := maths.RGB(0.061, 0.175, 0.269)
	zenith := maths.RGB(0.015, 0.041, 0.132)
	height := maths.Smooth(hill, hill+0.50, elevation)
	sky := horizon.Scale(1 - height).Add(zenith.Scale(height))
	sky = sky.Scale(1 + 0.34*stroke)
	gold := starMark(azimuth, elevation, 5, 0.28, 0.01, 0.040) +
		0.7*starMark(azimuth, elevation, 7, 0.16, 0.39, 0.023) +
		0.55*starMark(azimuth, elevation, 11, 0.42, 0.30, 0.018) +
		0.60*starMark(azimuth, elevation, 9, 0.235, 0.14, 0.021)
	return sky.Add(maths.RGB(1.35, 0.72, 0.16).Scale(gold))
}

// starMark is the brightness of the nearest star in a ring of count stars
// spaced evenly in azimuth and waving about the base elevation. It is a
// bright core with a fainter halo, within the given radius.
func starMark(azimuth, elevation float64, count int,
	base, offset, radius float64) float64 {
	spacing := 2 * math.Pi / float64(count)
	along := azimuth - offset
	cell := math.Round(along / spacing)
	x := along - cell*spacing
	phase := 2 * math.Pi * cell / float64(count)
	y := elevation - base - 0.060*math.Sin(phase)
	distance := math.Hypot(x*math.Cos(elevation), y) / radius
	core := 1 - maths.Smooth(0.12, 0.48, distance)
	halo := (1 - maths.Smooth(0.20, 1.75, distance)) *
		(0.18 + 0.12*math.Cos(17*distance+math.Sin(8*math.Atan2(y, x))))
	return core + halo
}
