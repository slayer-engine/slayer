package named

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

type mosasaurRapCue struct {
	At     float64 `json:"at"`
	Gape   float64 `json:"gape,omitempty"`
	Round  float64 `json:"round,omitempty"`
	Spread float64 `json:"spread,omitempty"`
	Reach  float64 `json:"reach,omitempty"`
	Lift   float64 `json:"lift,omitempty"`
	Accent float64 `json:"accent,omitempty"`
}

type mosasaurRapTrack []mosasaurRapCue

// readMosasaurRapTrack decodes and validates a JSON array of rap facial cues.
func readMosasaurRapTrack(text string) (mosasaurRapTrack, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var track mosasaurRapTrack
	reader := json.NewDecoder(strings.NewReader(text))
	reader.DisallowUnknownFields()
	if err := reader.Decode(&track); err != nil {
		return nil, fmt.Errorf("rap-cues: %w", err)
	}
	if len(track) < 2 {
		return nil, fmt.Errorf("rap-cues needs at least two JSON cue objects")
	}
	if err := reader.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("rap-cues must contain a single cue array")
	}
	for i, cue := range track {
		if cue.At < 0 || i > 0 && cue.At <= track[i-1].At {
			return nil, fmt.Errorf("rap-cues: cue %d must have an increasing non-negative time", i+1)
		}
		if cue.Gape < 0 || cue.Gape > .89 {
			return nil, fmt.Errorf("rap-cues: cue %d gape must be within 0 to .89 radians", i+1)
		}
		for _, control := range []float64{cue.Round, cue.Spread, cue.Reach, cue.Lift, cue.Accent} {
			if control < 0 || control > 1 {
				return nil, fmt.Errorf("rap-cues: cue %d uses a facial weight outside 0 to 1", i+1)
			}
		}
	}
	return track, nil
}

// at interpolates the rap cue parameters at seconds along track.
func (track mosasaurRapTrack) at(seconds float64) mosasaurRapCue {
	right := sort.Search(len(track), func(i int) bool { return track[i].At >= seconds })
	if right == len(track) || right == 0 && seconds < track[0].At {
		return mosasaurRapCue{}
	}
	if track[right].At == seconds {
		return track[right]
	}
	a, b := track[right-1], track[right]
	weight := maths.Smooth(a.At, b.At, seconds)
	blend := func(x, y float64) float64 { return x + (y-x)*weight }
	return mosasaurRapCue{At: seconds, Gape: blend(a.Gape, b.Gape),
		Round: blend(a.Round, b.Round), Spread: blend(a.Spread, b.Spread),
		Reach: blend(a.Reach, b.Reach), Lift: blend(a.Lift, b.Lift), Accent: blend(a.Accent, b.Accent)}
}

const mosasaurRapBeat = 60.0 / 112.0

// poseMosasaurRap applies rap cues, head rhythm and eye blink/squint to pose at seconds.
func poseMosasaurRap(pose manufacture.MosasaurSkinPose, track mosasaurRapTrack, seconds float64) manufacture.MosasaurSkinPose {
	cue := track.at(seconds)
	beat := seconds / mosasaurRapBeat
	timing := 2 * math.Pi * beat
	pose.Gape = cue.Gape
	pose.FixedLipMargins = true
	// Speech follows the mandible. The reptile mouth margins ride their bone;
	// use only subtle tongue motion behind the teeth for a tongue contact.
	pose.Speech = manufacture.MosasaurSpeechPose{TongueReach: .45 * cue.Reach, TongueLift: .55 * cue.Lift}
	pose.HeadPitch = .027*math.Sin(timing-.9) + .108*cue.Gape + .045*cue.Accent
	pose.HeadYaw = -.10 + .072*math.Sin(timing/8+.3) - .04*cue.Accent
	pose.GazeForward = .13 + .065*math.Sin(timing/16+.7)
	pose.GazeLift = .035 + .047*cue.Accent
	pose.EyeBlink, pose.EyeSquint = mosasaurRapEyes(seconds)
	pose.GazeForward += .10 * pose.EyeSquint
	pose.GazeLift += .05 * pose.EyeSquint
	return pose
}

// mosasaurRapEyes returns the eye blink and squint weights at seconds.
func mosasaurRapEyes(seconds float64) (blink, squint float64) {
	// Blink on breaks in the phrase. Keep the pupil open for the punchlines.
	for _, peak := range [...]float64{.18, 1.98, 3.74, 6.41, 8.42, 10.68, 14.97, 17.02,
		19.24, 21.43, 23.50, 25.69, 27.81, 29.35, 31.72, 33.79, 36.46, 38.46, 40.70, 42.80, 44.40} {
		close := maths.Smooth(peak-.083, peak-.022, seconds)
		reopen := 1 - maths.Smooth(peak+.021, peak+.128, seconds)
		blink = max(blink, close*reopen)
	}
	punch := func(start, end float64) float64 {
		return maths.Smooth(start, start+.17, seconds) * (1 - maths.Smooth(end-.18, end, seconds))
	}
	squint = .78*punch(12.93, 13.86) + .93*punch(27.96, 28.84) + .73*punch(43.07, 44.11)
	return blink, squint
}

// mosasaurRapSwim returns the world centre, orientation and steering trim at seconds and stroke phase.
func mosasaurRapSwim(seconds, phase float64) (maths.Vec, maths.Orientation, float64) {
	burst := rapChaseAmount(seconds)
	centre := rapSwimCourse(seconds).Add(maths.V((.075+.095*burst)*math.Sin(phase-.62),
		(.058+.048*burst)*math.Sin(phase+.38), 0))
	yaw := rapCourseYaw(seconds)
	steer := max(-.79, min(.79, -1.16*(rapCourseYaw(seconds+.24)-rapCourseYaw(seconds-.24))))
	bank := -.32*steer + (.032+.040*burst)*math.Sin(phase)
	return centre, maths.Rotation(maths.Up, yaw).Then(maths.Rotation(maths.XAxis, bank)), steer
}

type mosasaurRapShot struct {
	bar         float64
	offset, aim maths.Vec
	wide        float64
}

var mosasaurRapShots = []mosasaurRapShot{
	{0, maths.V(3.8, 1.75, 11.8), maths.V(-.38, -.32, 0), 60},
	{1, maths.V(7.46, 1.24, 4.85), maths.V(4.14, -.40, 0), 40},
	{3, maths.V(4.0, 1.40, 13.0), maths.V(1.35, -.40, 0), 65},
	{5, maths.V(7.75, .88, 4.70), maths.V(4.05, -.40, 0), 37},
	{7, maths.V(4.8, 1.26, 8.65), maths.V(2.37, -.57, 0), 49},
	{9, maths.V(8.34, .94, 3.91), maths.V(4.20, -.34, 0), 39},
	{11, maths.V(3.2, 1.35, 13.7), maths.V(1.6, -.34, 0), 69},
	{13, maths.V(8.21, .78, 4.28), maths.V(4.05, -.37, 0), 38},
	{13.55, maths.V(1.6, -1.52, 10.4), maths.V(.02, .61, 0), 63},
	{14, maths.V(7.66, 1.10, 4.79), maths.V(4.13, -.37, 0), 39},
	{15, maths.V(6.9, .53, 4.30), maths.V(4.08, -.38, 0), 43},
	{17, maths.V(4.2, 1.66, 13.1), maths.V(1.45, -.32, 0), 66},
	{19, maths.V(7.27, 1.0, 4.85), maths.V(4.09, -.40, 0), 38},
	{20.66, maths.V(3.45, 1.85, 12.2), maths.V(-.34, -.36, 0), 61},
}

// mosasaurRapCamera returns the shot-local offset, aim and field of view at seconds.
func mosasaurRapCamera(seconds float64) (maths.Vec, maths.Vec, float64) {
	bar := seconds / (4 * mosasaurRapBeat)
	current := sort.Search(len(mosasaurRapShots), func(i int) bool { return mosasaurRapShots[i].bar > bar })
	shot := mosasaurRapShots[max(0, current-1)]
	progress := max(0, bar-shot.bar)
	drift := .18 * (1 - math.Exp(-1.15*progress))
	offset := shot.offset.Add(maths.V(drift, .10*math.Sin(progress), -drift))
	// The spoken opening starts wide, then lets the viewer see the muzzle.
	if current == 1 {
		push := maths.Smooth(.05, .25, progress)
		offset = offset.Scale(1 - push).Add(maths.V(6.6, 1.0, 6.8).Scale(push))
		shot.aim = shot.aim.Scale(1 - push).Add(maths.V(3.5, -.37, 0).Scale(push))
		shot.wide -= 14 * push
	}
	return offset, shot.aim, shot.wide * maths.Degree
}
