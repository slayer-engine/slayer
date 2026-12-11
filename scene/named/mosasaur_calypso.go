package named

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

type calypsoMouth struct {
	gape, round, spread, reach, lift float64
}

type calypsoCue struct {
	at float64
	calypsoMouth
}

// The vowel peaks follow the rendered vocal envelope on the Rondo clock.
// Consonants lead or release the corresponding vowel by a few frames.
var calypsoMouths = []calypsoCue{
	{0, calypsoMouth{}},
	{2.18, calypsoMouth{}},
	{2.24, calypsoMouth{.56, .21, .20, 0, 0}}, // I'm
	{2.35, calypsoMouth{.63, .14, .47, 0, 0}},
	{2.41, calypsoMouth{}}, // m
	{2.46, calypsoMouth{}},
	{2.52, calypsoMouth{.16, .17, 0, .30, .55}}, // n
	{2.59, calypsoMouth{.76, .76, 0, 0, 0}},     // not
	{2.70, calypsoMouth{.05, 0, .14, .40, .60}}, // t
	{2.77, calypsoMouth{.49, 0, .24, .87, .93}}, // l
	{2.85, calypsoMouth{.84, .03, .58, 0, 0}},   // late
	{3.015, calypsoMouth{.71, .01, .74, 0, 0}},
	{3.09, calypsoMouth{.45, 0, .76, .08, .17}},
	{3.20, calypsoMouth{.035, 0, .12, .42, .64}}, // t
	{3.32, calypsoMouth{}},
	{4.17, calypsoMouth{}},
	{4.26, calypsoMouth{.57, .18, .20, 0, 0}}, // I'm
	{4.35, calypsoMouth{.70, .08, .49, 0, 0}},
	{4.41, calypsoMouth{}}, // m
	{4.47, calypsoMouth{}},
	{4.55, calypsoMouth{.54, .03, .50, 0, 0}}, // ex
	{4.71, calypsoMouth{.07, .04, .21, .60, .79}},
	{4.78, calypsoMouth{.36, .04, .46, .34, .62}}, // t
	{4.87, calypsoMouth{.86, .02, .70, .02, .06}}, // tinct
	{5.16, calypsoMouth{.77, .01, .84, 0, .10}},
	{5.224, calypsoMouth{.49, .04, .74, .08, .37}},
	{5.30, calypsoMouth{.064, .02, .27, .44, .64}}, // kt
	{5.39, calypsoMouth{}},
}

// calypsoMouthAt interpolates the authored calypso mouth shape at seconds.
func calypsoMouthAt(seconds float64) calypsoMouth {
	for i, next := range calypsoMouths[1:] {
		if seconds > next.at {
			continue
		}
		prior := calypsoMouths[i]
		amount := maths.Smooth(prior.at, next.at, seconds)
		blend := func(a, b float64) float64 { return a + (b-a)*amount }
		return calypsoMouth{
			gape: blend(prior.gape, next.gape), round: blend(prior.round, next.round),
			spread: blend(prior.spread, next.spread), reach: blend(prior.reach, next.reach),
			lift: blend(prior.lift, next.lift),
		}
	}
	return calypsoMouth{}
}

// mosasaurCalypso drives the calypso mouth, head motion and gaze cues on pose at seconds.
func mosasaurCalypso(pose manufacture.MosasaurSkinPose, seconds float64) manufacture.MosasaurSkinPose {
	mouth := calypsoMouthAt(seconds)
	heldNote := maths.Smooth(4.90, 5.12, seconds) * (1 - maths.Smooth(5.13, 5.26, seconds))
	toward := maths.Smooth(1.35, 2.65, seconds) * (1 - maths.Smooth(6.20, 7.65, seconds))
	pose.Gape = min(.89, mouth.gape+.038*heldNote*math.Sin(2*math.Pi*5.5*(seconds-4.90)))
	pose.Speech = manufacture.MosasaurSpeechPose{
		LipRound: mouth.round, LipSpread: mouth.spread,
		TongueReach: mouth.reach, TongueLift: mouth.lift,
		Exaggeration: maths.Smooth(.018, .28, mouth.gape),
	}
	pose.HeadPitch = .046*math.Sin(4*math.Pi*seconds-.68) + .105*mouth.gape + .046*heldNote
	pose.HeadYaw = -.127*toward + .044*math.Sin(math.Pi*seconds)
	glance := maths.Smooth(3.55, 3.77, seconds) * (1 - maths.Smooth(5.94, 6.66, seconds))
	pose.GazeForward = .11*toward + .20*glance
	pose.GazeLift = .065*glance + .035*heldNote
	return pose
}

// calypsoPushIn returns the normalized camera push-in progress at seconds.
func calypsoPushIn(seconds float64) float64 {
	return maths.Smooth(.40, 2.00, seconds) - .72*maths.Smooth(6.15, 7.98, seconds)
}

// calypsoCamera computes the camera offset, aim and field of view at seconds.
func calypsoCamera(seconds float64) (offset, aim maths.Vec, wide float64) {
	near := calypsoPushIn(seconds)
	offset = maths.V(2.6, 2.1, 12.45).Scale(1 - near).Add(maths.V(6.98, .48, 3.60).Scale(near))
	aim = maths.V(-.58, -.47, 0).Scale(1 - near).Add(maths.V(4.34, -.36, 0).Scale(near))
	wide = (59 - 13*near) * maths.Degree
	return offset, aim, wide
}

// calypsoSwim returns the mosasaur world position and heading orientation at seconds.
func calypsoSwim(seconds float64) (maths.Vec, maths.Orientation) {
	centre := maths.V(192+.93*seconds+.053*math.Sin(4*math.Pi*seconds),
		-5.18+.09*math.Sin(4*math.Pi*seconds-.44), 257+.35*math.Sin(.62*seconds))
	yaw := -.26 - .14*maths.Smooth(.7, 2.4, seconds) + .16*maths.Smooth(5.94, 7.87, seconds)
	bank := -.082 * math.Sin(1.38*seconds)
	return centre, maths.Rotation(maths.Up, yaw).Then(maths.Rotation(maths.XAxis, bank))
}

// calypsoSteering follows the two changes in yaw during the performance.
// A smooth turn's derivative gives the rear paddles their useful interval.
func calypsoSteering(seconds, amount float64) float64 {
	turn := func(begin, end float64) float64 {
		progress := min(1, max(0, (seconds-begin)/(end-begin)))
		return 4 * progress * (1 - progress)
	}
	return amount * (turn(.7, 2.4) - turn(5.94, 7.87))
}
