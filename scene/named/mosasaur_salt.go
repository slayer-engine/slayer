package named

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

type saltCrash struct {
	At       float64 `json:"at"`
	Strength float64 `json:"strength"`
	side     float64
}

// readSaltCrashes decodes timed caudal kick cues and pins each crash's tail-swing side.
func readSaltCrashes(source string) ([]saltCrash, error) {
	if strings.TrimSpace(source) == "" {
		return nil, nil
	}
	var crashes []saltCrash
	if err := json.Unmarshal([]byte(source), &crashes); err != nil {
		return nil, fmt.Errorf("salt-crashes: %w", err)
	}
	for i := range crashes {
		crash := &crashes[i]
		if crash.At < 0 || crash.Strength < 0 || crash.Strength > 1 ||
			i > 0 && crash.At <= crashes[i-1].At {
			return nil, fmt.Errorf("salt-crashes: cue %d must have increasing nonnegative time and strength in [0,1]", i+1)
		}
		_, _, pose := rapFilmPredatorPose(crash.At)
		crash.side = -math.Copysign(1, math.Sin(pose.Phase-5.6))
	}
	return crashes, nil
}

// poseSaltPerformance overlays tail crashes, head pitch and eye blink/squint on pose.
func poseSaltPerformance(pose manufacture.MosasaurSkinPose, crashes []saltCrash, seconds float64) manufacture.MosasaurSkinPose {
	for _, crash := range crashes {
		pulse := maths.Smooth(crash.At-.035, crash.At+.09, seconds) *
			(1 - maths.Smooth(crash.At+.15, crash.At+.43, seconds))
		kick := crash.Strength * pulse * crash.side
		if math.Abs(kick) > math.Abs(pose.CaudalKick) {
			pose.CaudalKick = kick
		}
	}
	// Keep the head accents on the performed phrasing without the old rap
	// metronome or blinks across held vowels.
	pose.Gape *= .86
	pose.HeadPitch = .044*pose.Gape + .014*math.Sin(2.25*seconds)
	pose.EyeBlink = rapPulse(seconds, 3.62, 3.72, 3.89) + rapPulse(seconds, 7.48, 7.58, 7.76)
	pose.EyeSquint = .24 * maths.Smooth(.2, .65, pose.Gape)
	return pose
}

var saltPerformanceCuts = [...]float64{3.417, 4.333, 5.50, 6.50, 7.25, 8, 11.167, 11.833}

const saltSchoolCount = 40 * rapFilmSchoolPacket
const saltHeadScale = 1.15
const saltEyeScale = 1.15

// The holds on "sees" and "away" earn direct looks. One shorter look
// follows the tail kick with both the pursuer and school in view.
func saltLensLook(seconds float64) float64 {
	window := func(start, lock, hold, release float64) float64 {
		return maths.Smooth(start, lock, seconds) * (1 - maths.Smooth(hold, release, seconds))
	}
	return max(window(2.31, 2.63, 3.10, 3.39), window(5.72, 5.89, 6.01, 6.25),
		window(9.81, 10.19, 10.85, 11.15))
}

// saltSchoolLead computes the world-space lead offset of the sardine school ahead of the predator.
func saltSchoolLead(seconds float64) maths.Vec {
	travel := rapFilmSchool(seconds + .10).Sub(rapFilmSchool(seconds - .10))
	first := 3.2 * (1 - maths.Smooth(3.42, 4.25, seconds))
	second := 2.8 * maths.Smooth(3.65, 4.35, seconds) *
		(1 - maths.Smooth(7.24, 8.05, seconds))
	travel.Y = 0
	early := travel.Unit().Scale(first + second)
	late := maths.Smooth(7.25, 7.98, seconds)
	if late == 0 {
		return early
	}
	hero := rapFilmPredator(seconds)
	forward := rapFilmPredator(seconds + .18).Sub(rapFilmPredator(seconds - .18))
	forward.Y = 0
	forward = forward.Unit()
	ahead := rapFilmSchool(seconds).Add(early).Sub(hero).Dot(forward)
	// The school finishes its turn in front of the retreating camera,
	// leaving the singer visible from that camera's rear-facing lens.
	return early.Add(forward.Scale(late * max(0, 13.8-ahead)))
}

// saltSchoolCentre returns the world centre of the sardine school at seconds.
func saltSchoolCentre(seconds float64) maths.Vec {
	return rapFilmSchool(seconds).Add(saltSchoolLead(seconds))
}

// saltSchoolMember returns the world position of sardine index in the salt performance school.
func saltSchoolMember(seconds float64, index int) maths.Vec {
	packet := index / rapFilmSchoolPacket
	lead := saltSchoolLead(seconds)
	if packet == 0 {
		return rapFilmSchoolMember(seconds, index).Add(lead)
	}
	number := float64(packet)
	delayed := seconds - .047*float64(packet%8)
	centre := rapFilmSchoolMember(delayed, index%rapFilmSchoolPacket)
	travel := rapFilmSchool(delayed + .13).Sub(rapFilmSchool(delayed - .13))
	turn := maths.About(maths.Up, math.Atan2(-travel.Z, travel.X))
	dart := rapPulse(seconds, 2.4, 3.2, 4.8) + rapPulse(seconds, 7.2, 8.2, 10.15)
	angle := 2.39996323*number + .28*math.Sin(1.5*seconds+.62*number)
	breadth := math.Sqrt(number/39) * (1 + .42*dart)
	offset := maths.V(1.0+.16*number, .88*breadth*math.Sin(angle), 3.2*breadth*math.Cos(angle))
	return centre.Add(turn.Out(offset)).Add(lead)
}

// saltPerformanceCamera selects the cut-driven camera subspace, field of view and distance.
func saltPerformanceCamera(seconds float64) (maths.Subspace, float64, float64) {
	centre, heading, _ := rapFilmPredatorPose(seconds)
	quarry := saltSchoolCentre(seconds)
	shell, _ := rapPursuitShellRoutes[0].at(seconds)
	switch {
	case seconds >= 3.875 && seconds < saltPerformanceCuts[1]:
		travel := saltSchoolCentre(seconds + .12).Sub(saltSchoolCentre(seconds - .12)).Unit()
		aim := quarry.Add(travel.Scale(1.2))
		from := aim.Add(maths.V(-.70, 1.65, 4.95))
		from.Y = min(from.Y, -1.65)
		return rapWorldCamera(from, aim, 61)
	case seconds >= saltPerformanceCuts[0] && seconds < saltPerformanceCuts[1]:
		aim := centre.Scale(.53).Add(quarry.Scale(.32)).Add(shell.Scale(.15))
		aim.Y -= .80
		from := aim.Add(maths.V(-.75, 4.80, 12.15))
		from.Y = min(from.Y, -1.75)
		return rapWorldCamera(from, aim, 101)
	case seconds >= saltPerformanceCuts[2] && seconds < saltPerformanceCuts[3]:
		// Leave space for the fluke on the crash, then look farther
		// along the pursuit as the kick releases.
		from := centre.Add(heading.Out(maths.V(6.7, 1.05, 10)))
		muzzle := centre.Add(heading.Out(maths.V(4.36, -.19, 0)))
		reveal := maths.Smooth(5.89, 6.45, seconds)
		quarryShare := -.24 + .36*reveal
		aim := muzzle.Add(quarry.Sub(muzzle).Scale(quarryShare))
		return rapWorldCamera(from, aim, 76+20*reveal)
	case seconds >= saltPerformanceCuts[4] && seconds < saltPerformanceCuts[5]:
		framing := centre.Scale(.61).Add(quarry.Scale(.39))
		from := maths.V(framing.X-2.1, 11.5, framing.Z-2.1)
		if earth, err := hanaumaAir(); err == nil {
			sun, _, _ := earth.sun.Light(framing, maths.Up)
			// A small tilt from vertical puts the reflected Sun in the
			// water patch above the school rather than behind the lens.
			from.X = framing.X - sun.X*(from.Y-framing.Y)/sun.Y
			from.Z = framing.Z - sun.Z*(from.Y-framing.Y)/sun.Y
			// Offset across the specular plane so the bright lobe stays
			// beside the animals instead of hiding their outlines.
			from = from.Add(maths.V(4.02, 0, -3.90))
		}
		aim := framing.Add(maths.V(-.90, 0, .87))
		return rapWorldCamera(from, aim, 82)
	case seconds >= saltPerformanceCuts[6] && seconds < saltPerformanceCuts[7]:
		// Look across the fore reef with the shell's crown and its small
		// moving quarry against open sand.
		prey, _ := rapMolluscQuarryRoute.at(seconds)
		aim := shell.Scale(.74).Add(prey.Scale(.26))
		from := aim.Add(maths.V(3.3, 3.4, 7.8))
		return rapWorldCamera(from, aim, 67)
	default:
		aim := centre.Add(heading.Out(maths.V(4.36, -.19, 0)))
		// Keep the lens ahead of the singer, with enough lateral
		// separation to reveal the eye and the near tooth row.
		offset := maths.V(9.13+.23*math.Sin(.70*seconds), .30, 2.53+.13*math.Sin(.63*seconds))
		// Widen the orbit during the two looks while preserving the
		// lens-to-face distance and staying ahead of its travel.
		look := saltLensLook(seconds)
		offset = offset.Add(maths.V(-1.08, 0, 1.55).Scale(look))
		from := centre.Add(heading.Out(offset))
		return rapWorldCamera(from, aim, 39-2*look)
	}
}

// saltPerformanceGaze steers the mosasaur head and eyes between the school and camera lens.
func saltPerformanceGaze(pose manufacture.MosasaurSkinPose, centre maths.Vec,
	heading maths.Orientation, eye maths.Subspace, quarry maths.Vec, seconds float64,
) manufacture.MosasaurSkinPose {
	lens := heading.In(eye.Origin.Sub(centre))
	fish := heading.In(quarry.Sub(centre))
	weight := saltLensLook(seconds)
	reference := maths.V(4.1, .096, 0)
	toFish, toLens := fish.Sub(reference), lens.Sub(reference)
	target := reference.Add(toFish.Unit().Scale(1 - weight).Add(toLens.Unit().Scale(weight)).Unit().
		Scale((1-weight)*toFish.Len() + weight*toLens.Len()))
	side := math.Copysign(1, lens.Z)
	fishYaw := max(-.21, min(.21, -.38*math.Atan2(toFish.Z, toFish.X)))
	lensYaw := side * max(-.26, min(.26, .62*(math.Atan2(toLens.X, side*toLens.Z)-.2475)))
	pose.HeadYaw = (1-weight)*fishYaw + weight*lensYaw
	return manufacture.AimMosasaurEyes(pose, saltHeadScale, saltEyeScale, side, target)
}
