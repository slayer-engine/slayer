package named

import (
	"math"
	"sort"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

type rapMolluscWaypoint struct {
	at     float64
	centre maths.Vec
}

type rapMolluscRoute []rapMolluscWaypoint

var rapPursuitShellRoutes = [2]rapMolluscRoute{
	{
		{0, maths.V(187.5, -8.5, 261.1)},
		{3.2, maths.V(192.4, -8.8, 263.4)},
		{6.457, maths.V(196.6, -9.1, 262.5)},
		{9.1, maths.V(200.4, -9.35, 260.7)},
		{14, maths.V(205.1, -9.65, 256.9)},
		{19, maths.V(210, -8.6, 244.9)},
		{24, maths.V(204.8, -8.93, 241.6)},
		{26.35, maths.V(194.2, -8.75, 249)},
		{27.45, maths.V(192.8, -8.67, 248.1)},
		{29.35, maths.V(196.55, -8.58, 244.7)},
		{31.0, maths.V(199.2, -8.4, 241.65)},
		{32.3, maths.V(200.1, -7.92, 239.7)},
		{33.6, maths.V(199.4, -8.55, 244.5)},
		{35.75, maths.V(199.2, -9.05, 259.7)},
		{38.56, maths.V(194.8, -9.13, 262.7)},
		{42.15, maths.V(190, -9.25, 262.0)},
		{45, maths.V(188.5, -8.8, 260.0)},
	},
	{
		{0, maths.V(203, -9.9, 246.1)},
		{5, maths.V(195.6, -9.25, 247)},
		{8.7, maths.V(190.5, -9, 250.0)},
		{10.4, maths.V(189.5, -9.1, 248.2)},
		{12.35, maths.V(190.9, -9.1, 247.8)},
		{14, maths.V(192.8, -9.3, 250.1)},
		{19.2, maths.V(199.2, -9, 250.8)},
		{24.6, maths.V(211, -9.4, 248.7)},
		{26.25, maths.V(210.6, -9.22, 246.5)},
		{27.4, maths.V(208.3, -9.15, 246.7)},
		{29.38, maths.V(204.1, -8.95, 246.6)},
		{31.6, maths.V(201.9, -10.34, 249)},
		{34.1, maths.V(205, -10.25, 252)},
		{36, maths.V(208.4, -9.7, 251.2)},
		{38.45, maths.V(204.9, -9.75, 249.0)},
		{42, maths.V(198.4, -9.7, 250.0)},
		{45, maths.V(199, -9.65, 254.4)},
	},
}

var rapPursuitSquidRoutes = [2]rapMolluscRoute{
	{
		{0, maths.V(185.4, -7.45, 265)},
		{4.6, maths.V(191.8, -7.15, 265.3)},
		{6.46, maths.V(193.4, -7.4, 265.2)},
		{9.2, maths.V(197.0, -7.55, 262.0)},
		{14.7, maths.V(204.2, -8.1, 250.4)},
		{22, maths.V(200.8, -7.4, 244.6)},
		{27.6, maths.V(196.5, -7.3, 248.5)},
		{29.35, maths.V(198.1, -6.98, 245.8)},
		{31.4, maths.V(200.2, -7.12, 242.7)},
		{35.8, maths.V(193, -7.8, 251.3)},
		{38.56, maths.V(191.2, -7.85, 260.7)},
		{45, maths.V(188, -7.5, 263.7)},
	},
	{
		{0, maths.V(205.5, -8.1, 245.6)},
		{6.46, maths.V(196, -7.25, 247.2)},
		{12, maths.V(192, -7.6, 246.3)},
		{18.2, maths.V(198.2, -8.25, 255.8)},
		{24.5, maths.V(207.7, -8.1, 250.2)},
		{27.6, maths.V(204.1, -7.7, 246.9)},
		{29.35, maths.V(202.2, -7.44, 243.2)},
		{31.2, maths.V(200.4, -7.25, 240.1)},
		{35.8, maths.V(204.7, -7.3, 244.8)},
		{38.4, maths.V(202.6, -7.7, 249.9)},
		{42.4, maths.V(199.4, -8.3, 254.7)},
		{45, maths.V(195.7, -7.85, 253.7)},
	},
}

// The small reef fish have their own route. They climb and turn across the
// lead cone's approach, then disperse into the garden below the main quarry.
var rapMolluscQuarryRoute = rapMolluscRoute{
	{0, maths.V(192.5, -7.9, 261)},
	{4.9, maths.V(200.7, -8.25, 261.2)},
	{6.42, maths.V(202.45, -8.15, 260.1)},
	{7.23, maths.V(203.1, -7.65, 257.6)},
	{10.2, maths.V(201.9, -7.85, 253.4)},
	{19, maths.V(209, -8.3, 247.2)},
	{27, maths.V(206.3, -9, 241.4)},
	{33.5, maths.V(199.1, -8.3, 246.7)},
	{38.6, maths.V(201.2, -8.05, 254.7)},
	{45, maths.V(193.1, -8.5, 256.1)},
}

// slope estimates the Catmull-Rom velocity tangent at waypoint index along route.
func (route rapMolluscRoute) slope(index int) maths.Vec {
	before, after := route[max(0, index-1)], route[min(len(route)-1, index+1)]
	return after.centre.Sub(before.centre).Scale(1 / (after.at - before.at))
}

// at uses a cubic with shared incoming and outgoing tangents at each
// waypoint. The actors keep travelling between the selected camera beats.
func (route rapMolluscRoute) at(seconds float64) (maths.Vec, maths.Vec) {
	last := len(route) - 1
	seconds = max(route[0].at, min(route[last].at, seconds))
	right := max(1, min(last, sort.Search(len(route), func(i int) bool { return route[i].at >= seconds })))
	left := right - 1
	a, b := route[left], route[right]
	duration := b.at - a.at
	u := (seconds - a.at) / duration
	u2, u3 := u*u, u*u*u
	m, n := route.slope(left).Scale(duration), route.slope(right).Scale(duration)
	point := a.centre.Scale(2*u3 - 3*u2 + 1).Add(m.Scale(u3 - 2*u2 + u)).
		Add(b.centre.Scale(-2*u3 + 3*u2)).Add(n.Scale(u3 - u2))
	travel := a.centre.Sub(b.centre).Scale(6*u2 - 6*u).
		Add(m.Scale(3*u2 - 4*u + 1)).Add(n.Scale(3*u2 - 2*u))
	return point, travel.Scale(1 / duration)
}

type rapMolluscAccent struct {
	start, peak, end int
	voices           uint8
	spread           bool
}

// Sample indices from the melodic alternate, which keeps the 48 kHz
// bridge clock and adds the early interruption and the reprise answers.
var rapPursuitMolluscAccents = [...]rapMolluscAccent{
	{306816, 309936, 314640, 1, false},
	{1388571, 1391691, 1394667, 1, false},
	{1397143, 1400263, 1403623, 2, false},
	{1405714, 1408834, 1413154, 1, true},
	{1414286, 1417406, 1423790, 2, false},
	{1427143, 1430263, 1443655, 3, true},
	{1840080, 1843200, 1846608, 2, false},
	{1847856, 1850976, 1857504, 3, true},
}

// rapPursuitMolluscCue evaluates the jet advance, squeeze and crown spread cues at seconds.
func rapPursuitMolluscCue(seconds float64, voice int) (advance, squeeze, spread float64) {
	sample := seconds * 48_000
	for _, cue := range rapPursuitMolluscAccents {
		if cue.voices&(1<<voice) == 0 {
			continue
		}
		start, peak, end := float64(cue.start), float64(cue.peak), float64(cue.end)
		action := maths.Smooth(start, peak, sample) * (1 - maths.Smooth(peak, end, sample))
		if cue.spread {
			// Hold the crown open through the vowel while the mantle refills.
			spread = max(spread, maths.Smooth(start, peak, sample)*(1-maths.Smooth(end-960, end+1440, sample)))
			continue
		}
		squeeze = max(squeeze, action)
		// Borrow a fraction of a second of travel at the attack, then
		// ease back slowly enough that the world motion keeps its bearing.
		jet := maths.Smooth(start-2520, peak, sample) * (1 - maths.Smooth(peak, end+22080, sample))
		advance = max(advance, .175*jet)
	}
	return advance, squeeze, spread
}

// rapPursuitMolluscPlacement evaluates the squid and cone placements and phases at seconds.
func rapPursuitMolluscPlacement(seconds float64, voice int) rapMolluscPlacement {
	advance, squeeze, spread := rapPursuitMolluscCue(seconds, voice)
	return rapPursuitMolluscPoseAt(seconds, voice, advance, squeeze, spread)
}

// rapPursuitMolluscPoseAt computes the squid and cone transforms and stroke phases for given cues.
func rapPursuitMolluscPoseAt(seconds float64, voice int, advance, squeeze, spread float64) rapMolluscPlacement {
	shell, shellTravel := rapPursuitShellRoutes[voice].at(seconds + advance)
	squid, squidTravel := rapPursuitSquidRoutes[voice].at(seconds + advance*1.2)
	// The cone is rigid and the squid mantle changes phase while they jet.
	// Bank the fins and crown gently with the rush without moving the eyes.
	bank := .085 * math.Sin(1.17*seconds+1.4*float64(voice))
	shellTravel.Y += .075*spread - .055*squeeze
	// A long rigid cone should stay nearly level through a rising turn.
	horizon := .16 * math.Hypot(shellTravel.X, shellTravel.Z)
	shellTravel.Y = max(-horizon, min(horizon, shellTravel.Y))
	squidTravel.Y += .12*spread - .07*squeeze
	shellPhase := rapMolluscFlarePhase(.76*seconds+1.8*float64(voice), squeeze, spread, 1.5*math.Pi, .5*math.Pi)
	squidPhase := rapMolluscFlarePhase(1.26*seconds+1.9*float64(voice), squeeze, spread, 3.77, 1.8)
	return rapMolluscPlacement{
		squid: maths.NewSubspace(squid, reefFishFacing(squidTravel, bank), 1.10), squidStroke: squidPhase,
		shell: maths.NewSubspace(shell, reefFishFacing(shellTravel, .64*bank), 1), shellStroke: shellPhase,
	}
}

// rapMolluscFlarePhase blends the mollusc cycle toward its squeezed or spread pose phase.
func rapMolluscFlarePhase(base, squeeze, spread, closed, open float64) float64 {
	weight := max(squeeze, spread)
	if weight == 0 {
		return base
	}
	target := closed + (open-closed)*spread/(squeeze+spread)
	phase := base + weight*math.Remainder(target-base, 2*math.Pi)
	return phase + 2*math.Pi
}

// stageMosasaurRapPursuitMolluscs is the set hook for the melodic pursuit.
// Its background school and hero molluscs reuse the same posed stock as
// the bridge. The small shoal is separate from the main quarry.
func stageMosasaurRapPursuitMolluscs(book *manufacture.FishProfiles, voxelFish bool, words *saltMolluscWords) (shelfMover, error) {
	placement := rapPursuitMolluscPlacement
	if words != nil {
		placement = func(seconds float64, voice int) rapMolluscPlacement {
			return rapPursuitMolluscPoseAt(seconds, voice, 0, 0, 0)
		}
	}
	molluscs, err := stageRapMolluscsWithPlacement(buildRapSquid, buildRapStraightShell, placement, words)
	if err != nil {
		return nil, err
	}
	quarry, err := book.NewMediterraneanChromis(manufacture.FishOptions{School: 7, SchoolMotion: true, VoxelSculpt: voxelFish})
	if err != nil {
		return nil, err
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		actors, err := molluscs(clock)
		if err != nil {
			return nil, err
		}
		made, err := manufacture.MakeAtTime(quarry, manufacture.Sow(8167), "quick", clock)
		if err != nil {
			return nil, err
		}
		centre, heading := rapMolluscQuarryRoute.at(clock.Seconds())
		bank := .17 * rapPulse(clock.Seconds(), 6.19, 6.78, 7.44)
		fish, err := made.Things(maths.NewSubspace(centre, reefFishFacing(heading, bank), 1.14))
		if err != nil {
			return nil, err
		}
		return append(actors, fish...), nil
	}, nil
}
