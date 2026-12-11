package named

import (
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

type rapMolluscBuilder func(phase float64, seed uint64) ([]thing.Thing, error)

type rapMolluscPlacement struct {
	squid, shell             maths.Subspace
	squidStroke, shellStroke float64
}

type rapSquidSchool struct {
	centre maths.Vec
	count  int
	seed   uint64
	phase  float64
}

var rapSquidSchools = [...]rapSquidSchool{
	{maths.V(192.1, -8.1, 249.0), 12, 1071, .25},
	{maths.V(200.0, -7.9, 248.7), 11, 1097, 2.6},
	{maths.V(210.1, -8.0, 250.0), 11, 1129, 4.2},
}

var rapChorusSquids = [...]maths.Vec{
	maths.V(198.1, -6.98, 245.8),
	maths.V(202.2, -7.44, 243.2),
}

var rapChorusShells = [...]struct{ centre, heading maths.Vec }{
	{maths.V(196.4, -8.65, 244.4), maths.V(.68, .16, -.71)},
	{maths.V(205.5, -8.45, 245.3), maths.V(-.62, .15, -.77)},
}

// These bounds are source sample indexes from mollusc-scat-cues.json,
// including the two voices on the last note.
var rapMolluscCues = [...]struct {
	start, peak, end float64
	voices           uint8
}{
	{1388571, 1392891, 1394667, 1},
	{1397143, 1401463, 1403623, 2},
	{1405714, 1410034, 1413154, 1},
	{1414286, 1418606, 1423790, 2},
	{1427143, 1431463, 1443655, 3},
}

// mosasaurRapChorusCamera returns the chorus clearing camera subspace and field of view.
func mosasaurRapChorusCamera() (maths.Subspace, float64) {
	eye := maths.V(201.4, -6.0, 232.2)
	look := maths.V(200.8, -7.45, 246.9)
	return maths.NewSubspace(eye, maths.LookAt(eye, look), 1), 62 * maths.Degree
}

// buildRapSquid constructs a voxel-sculpted Humboldt squid for the rap chorus.
func buildRapSquid(phase float64, seed uint64) ([]thing.Thing, error) {
	return manufacture.NewHumboldtSquidWithOptions(phase,
		manufacture.SquidOptions{VoxelSculpt: true, PaintSeed: seed, School: true})
}

// stageMosasaurRapMolluscs stages the chorus squid school and straight-shell cephalopods.
func stageMosasaurRapMolluscs() (shelfMover, error) {
	return stageRapMolluscs(buildRapSquid, buildRapStraightShell)
}

// buildRapStraightShell constructs a straight-shell cephalopod for the rap chorus.
func buildRapStraightShell(phase float64, seed uint64) ([]thing.Thing, error) {
	return manufacture.NewStraightShellCephalopod(9, phase, seed)
}

// stageRapMolluscs builds the chorus mollusc mover using the default bridge placement.
func stageRapMolluscs(squid, shell rapMolluscBuilder) (shelfMover, error) {
	return stageRapMolluscsWithPlacement(squid, shell, rapBridgeMolluscPlacement, nil)
}

// stageRapMolluscsWithPlacement stages the squid school and featured mollusc duo using placeFeatured.
func stageRapMolluscsWithPlacement(squid, shell rapMolluscBuilder,
	placeFeatured func(seconds float64, voice int) rapMolluscPlacement,
	words *saltMolluscWords,
) (shelfMover, error) {
	const squidPoses, shellPoses = 5, 4
	squidStock, err := rapMolluscStock(squid, squidPoses, 1201)
	if err != nil {
		return nil, fmt.Errorf("rap squid: %w", err)
	}
	var shellStock [len(rapChorusShells)][][]thing.Thing
	for voice := range shellStock {
		if words != nil && len(words[voice]) > 0 {
			continue
		}
		shellStock[voice], err = rapMolluscStock(shell, shellPoses, 7327+uint64(voice)*42)
		if err != nil {
			return nil, fmt.Errorf("rap straight shell: %w", err)
		}
	}
	return func(clock time.Duration) ([]thing.Thing, error) {
		seconds := max(0, clock.Seconds())
		molluscs := make([]thing.Thing, 0,
			36*len(squidStock[0]))
		for _, school := range rapSquidSchools {
			for index := range school.count {
				place, stroke := school.place(seconds, index)
				molluscs = appendRapMollusc(molluscs, rapMolluscPose(squidStock, stroke), place)
			}
		}
		var featured [len(rapChorusShells)]rapMolluscPlacement
		for voice := range featured {
			place := placeFeatured(seconds, voice)
			featured[voice] = place
			molluscs = appendRapMollusc(molluscs, rapMolluscPose(squidStock, place.squidStroke), place.squid)
		}
		for voice, place := range featured {
			var stock []thing.Thing
			if words != nil && len(words[voice]) > 0 {
				// Only the named soloist needs a continuously posed arm mesh.
				posed, err := manufacture.NewSingingStraightShell(9, place.shellStroke, 7327+uint64(voice)*42, words.articulation(seconds, voice))
				if err != nil {
					return nil, err
				}
				stock = posed
			} else {
				stock = rapMolluscPose(shellStock[voice], place.shellStroke)
			}
			molluscs = appendRapMollusc(molluscs, stock, place.shell)
		}
		return molluscs, nil
	}, nil
}

// rapBridgeMolluscPlacement computes featured squid and shell placements during the rap bridge.
func rapBridgeMolluscPlacement(seconds float64, voice int) rapMolluscPlacement {
	action := rapMolluscAction(seconds, voice)
	squidHeading := maths.V(.28-.50*float64(voice), .06+.18*action, -1)
	squidSway := .30 * math.Sin(seconds*.67+1.8*float64(voice))
	squid := rapChorusSquids[voice].Add(maths.V(squidSway, .16*action, -.12*action))

	// Drift into the chorus from the west and continue to the east
	// after the response so the pair also crosses the opening and end wides.
	drift := -2.7*(1-maths.Smooth(1, 27.8, seconds)) + 4.2*maths.Smooth(31.2, 44, seconds)
	shellSway := math.Sin(seconds*.39 + 2.1*float64(voice))
	shell := rapChorusShells[voice]
	shellHeading := shell.heading.Add(maths.V(0, .14*action, .07*shellSway))
	shellCentre := shell.centre.Add(maths.V(drift+.22*shellSway, .21*action, -.22*action))
	return rapMolluscPlacement{
		squid:       maths.NewSubspace(squid, reefFishFacing(squidHeading, .06*squidSway), 1.04),
		squidStroke: .98*seconds + float64(voice) + action,
		shell:       maths.NewSubspace(shellCentre, reefFishFacing(shellHeading, .04*shellSway), 1),
		shellStroke: .76*seconds + 1.8*float64(voice) + 1.5*action,
	}
}

// rapMolluscStock prebuilds a cyclic ring of posed mollusc meshes for reuse.
func rapMolluscStock(build rapMolluscBuilder, phases int, seed uint64) ([][]thing.Thing, error) {
	stock := make([][]thing.Thing, phases)
	for index := range stock {
		phase := 2 * math.Pi * float64(index) / float64(phases)
		parts, err := build(phase, seed)
		if err != nil {
			return nil, err
		}
		stock[index] = parts
	}
	return stock, nil
}

// rapMolluscPose picks the prebuilt mollusc pose closest to stroke phase.
func rapMolluscPose(stock [][]thing.Thing, stroke float64) []thing.Thing {
	phase := math.Mod(stroke, 2*math.Pi)
	return stock[int(math.Round(phase*float64(len(stock))/(2*math.Pi)))%len(stock)]
}

// appendRapMollusc places each part of stock at place and appends it to group.
func appendRapMollusc(group, stock []thing.Thing, place maths.Subspace) []thing.Thing {
	for _, part := range stock {
		part.Motion = thing.Still(part.At(0).Within(place))
		group = append(group, part)
	}
	return group
}

// place computes the world subspace and stroke phase for squid index in school.
func (school rapSquidSchool) place(seconds float64, index int) (maths.Subspace, float64) {
	key := int64(index)
	surge := .32*seconds + school.phase
	stroke := 2.45*seconds + 2*math.Pi*noise.Hash(school.seed, key)
	column, row := index%4, index/4
	along := (float64(column)-1.5)*1.65 + .32*(noise.Hash(school.seed+1, key)-.5)
	across := (float64(row)-1)*1.20 + .26*(noise.Hash(school.seed+2, key)-.5)
	depth := .72 * (noise.Hash(school.seed+3, key) - .5)
	x := along + 1.35*math.Sin(surge) + .12*math.Sin(stroke)
	z := across + .65*math.Cos(surge) + .10*math.Sin(stroke+.7)
	y := depth + .15*math.Sin(surge+.8) + .10*math.Cos(stroke)
	centre := school.centre.Add(maths.V(x, y, z))
	// The fins lead the jet, so the stock's arms trail the travel direction.
	heading := maths.V(-1.35*math.Cos(surge), -.15*math.Cos(surge+.8), .65*math.Sin(surge))
	size := .62 + .24*noise.Hash(school.seed+4, key)
	return maths.NewSubspace(centre, reefFishFacing(heading, .07*math.Sin(stroke)), size), stroke
}

// rapMolluscAction returns the peak chorus accent envelope at seconds for voice.
func rapMolluscAction(seconds float64, voice int) float64 {
	sample := 48_000 * seconds
	var action float64
	for _, cue := range rapMolluscCues {
		if cue.voices&(1<<voice) == 0 || sample <= cue.start || sample >= cue.end {
			continue
		}
		attack := maths.Smooth(cue.start, cue.peak, sample)
		release := 1 - maths.Smooth(cue.peak, cue.end, sample)
		action = max(action, attack*release)
	}
	return action
}
