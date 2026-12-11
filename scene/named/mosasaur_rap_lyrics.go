package named

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/typography"
)

type rapLyricCue struct {
	At    float64 `json:"at"`
	Until float64 `json:"until"`
	Text  string  `json:"text"`
}

type rapLyricLine struct {
	letters []typography.Letter
	width   float64
	height  float64
}

type rapLyric struct {
	rapLyricCue
	line rapLyricLine
}

type rapLyricTrack []rapLyric

var rapLyricMaterials = [...]thing.Material{
	{Name: "coral lyric lettering", Colour: maths.RGB(.94, .28, .17), Glow: maths.RGB(.82, .23, .12), Gloss: .22, Satin: .40},
	{Name: "gold lyric lettering", Colour: maths.RGB(.91, .69, .13), Glow: maths.RGB(.65, .49, .10), Gloss: .22, Satin: .40},
	{Name: "mint lyric lettering", Colour: maths.RGB(.19, .85, .59), Glow: maths.RGB(.24, .68, .44), Gloss: .22, Satin: .40},
	{Name: "lavender lyric lettering", Colour: maths.RGB(.53, .36, .95), Glow: maths.RGB(.45, .30, .78), Gloss: .22, Satin: .40},
}

// readRapLyrics decodes and validates a JSON array of timed lyric cues.
func readRapLyrics(input string) (rapLyricTrack, error) {
	if strings.TrimSpace(input) == "" {
		return nil, nil
	}
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.DisallowUnknownFields()
	var cues []rapLyricCue
	if err := decoder.Decode(&cues); err != nil {
		return nil, fmt.Errorf("rap-lyrics: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF || len(cues) == 0 || len(cues) > 128 {
		return nil, fmt.Errorf("rap-lyrics: expected one array of 1 to 128 cues")
	}
	font, err := typography.Named("go-bold", "")
	if err != nil {
		return nil, err
	}
	track := make(rapLyricTrack, 0, len(cues))
	layouts := map[string]rapLyricLine{}
	for index, cue := range cues {
		if cue.At < 0 || cue.Until <= cue.At || index > 0 && cue.At < cues[index-1].Until {
			return nil, fmt.Errorf("rap-lyrics: cue %d must have a positive, nonoverlapping time span", index+1)
		}
		layout, exists := layouts[cue.Text]
		if !exists {
			layout, err = makeRapLyricLine(font, cue.Text)
			if err != nil {
				return nil, fmt.Errorf("rap-lyrics: cue %d: %w", index+1, err)
			}
			layouts[cue.Text] = layout
		}
		track = append(track, rapLyric{rapLyricCue: cue, line: layout})
	}
	return track, nil
}

// makeRapLyricLine typesets one or two lyric lines into centered 3D letter meshes.
func makeRapLyricLine(font *typography.Font, text string) (rapLyricLine, error) {
	lines := strings.Split(text, "\n")
	if len(lines) > 2 || utf8.RuneCountInString(text) > 48 {
		return rapLyricLine{}, fmt.Errorf("use one or two lines and at most 48 characters")
	}
	loX, loY, hiX, hiY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	var all []typography.Letter
	for row, line := range lines {
		if strings.TrimSpace(line) == "" {
			return rapLyricLine{}, fmt.Errorf("empty lyric line")
		}
		letters, err := typography.Make(font, typography.Text{
			Words: line, Size: 1, Depth: .105, Bevel: .011, Smooth: .65,
		})
		if err != nil {
			return rapLyricLine{}, err
		}
		for _, letter := range letters {
			if letter.Mesh == nil {
				continue
			}
			letter.At.Y -= .94 * float64(row)
			bounds := letter.Mesh.Bounds()
			loX, hiX = min(loX, bounds.Min.X+letter.At.X), max(hiX, bounds.Max.X+letter.At.X)
			loY, hiY = min(loY, bounds.Min.Y+letter.At.Y), max(hiY, bounds.Max.Y+letter.At.Y)
			all = append(all, letter)
		}
	}
	if len(all) == 0 {
		return rapLyricLine{}, fmt.Errorf("lyric has no visible glyphs")
	}
	centre := maths.V(.5*(loX+hiX), .5*(loY+hiY), 0)
	for index := range all {
		all[index].At = all[index].At.Sub(centre)
	}
	return rapLyricLine{letters: all, width: hiX - loX, height: hiY - loY}, nil
}

// cueAt returns the active lyric cue at seconds, if any.
func (track rapLyricTrack) cueAt(seconds float64) (rapLyric, bool) {
	index := sort.Search(len(track), func(index int) bool { return track[index].Until > seconds })
	if index == len(track) || seconds < track[index].At {
		return rapLyric{}, false
	}
	return track[index], true
}

// rapLyricAnchor samples the camera when the cue starts, or at the next
// cut if it runs across one. Held words follow the shot with an eased
// delay so they remain in the upper water and retain visible parallax.
type rapLyricView func(float64) (maths.Subspace, float64, float64)

// rapLyricAnchor computes the world placement and half-height of a lyric cue at seconds.
func rapLyricAnchor(at, seconds, side float64, view rapLyricView, cuts []float64) (maths.Subspace, float64) {
	for _, shot := range mosasaurRapShots {
		cut := shot.bar * 4 * mosasaurRapBeat
		if cut > seconds {
			break
		}
		at = max(at, cut)
	}
	for _, cut := range cuts {
		if cut > seconds {
			break
		}
		at = max(at, cut)
	}
	const follow = .50
	at = seconds + follow*math.Expm1(-(seconds-at)/follow)
	eye, wide, distance := view(at)
	depth := min(4.25, .55*distance)
	half := depth * math.Tan(wide/2)
	origin := eye.Out(maths.V(side*.46*half, .33*half, -depth))
	current, currentWide, _ := view(seconds)
	local := current.In(origin)
	currentHalf := -local.Z * math.Tan(currentWide/2)
	// Only correct the projection at the edges of the reserved water.
	// The delayed world position still carries the depth and motion.
	local.X = side * max(.36*currentHalf, min(.48*currentHalf, side*local.X))
	local.Y = max(.29*currentHalf, min(.37*currentHalf, local.Y))
	tilt := eye.Orientation.Then(maths.About(maths.Up, -.11)).Then(maths.About(maths.ZAxis, -.025))
	return maths.NewSubspace(current.Out(local), tilt, 1), min(half, currentHalf)
}

// rapLyricEye returns the camera subspace, field of view and target distance at seconds.
func rapLyricEye(seconds float64, stroke manufacture.MosasaurStroke) (maths.Subspace, float64, float64) {
	// World-relative camera positions reveal the translation past the reef.
	if seconds >= 3*4*mosasaurRapBeat && seconds < 5*4*mosasaurRapBeat {
		return rapWorldCamera(maths.V(197.3, -3.15, 272.2), maths.V(198.3, -5.55, 257.25), 72)
	}
	if seconds >= 28.92 && seconds < 30.16 {
		eye, wide := mosasaurRapChorusCamera()
		return eye, wide, 14.78
	}
	if seconds >= 17*4*mosasaurRapBeat && seconds < 19*4*mosasaurRapBeat {
		return rapWorldCamera(maths.V(220.4, -3.10, 271), maths.V(211.7, -5.45, 257.75), 68)
	}
	phase := rapStrokePhase(seconds, stroke)
	centre, heading, _ := mosasaurRapSwim(seconds, phase)
	offset, aim, wide := mosasaurRapCamera(seconds)
	drift := maths.Smooth(47*maths.Degree, 68*maths.Degree, wide)
	delay := min(seconds, 1.22*drift)
	station := rapSwimCourse(seconds - delay)
	delta := centre.Sub(rapSwimCourse(seconds - delay))
	aimTurn := maths.Rotation(maths.Up, rapCourseYaw(seconds-.53*delay))
	from := station.Add(aimTurn.Out(offset))
	from.Y = min(-1.20, from.Y)
	target := centre.Add(heading.Out(aim)).Sub(delta.Scale(.60 * drift))
	return maths.NewSubspace(from, maths.LookAt(from, target), 1), wide, from.Sub(target).Len()
}

// rapWorldCamera builds a LookAt camera subspace, radian field of view and distance to aim.
func rapWorldCamera(from, aim maths.Vec, degrees float64) (maths.Subspace, float64, float64) {
	return maths.NewSubspace(from, maths.LookAt(from, aim), 1), degrees * maths.Degree, from.Sub(aim).Len()
}

// things builds the posed 3D lyric letter things for the default rap camera at seconds.
func (track rapLyricTrack) things(seconds float64, stroke manufacture.MosasaurStroke) []thing.Thing {
	return track.thingsInShot(seconds, func(at float64) (maths.Subspace, float64, float64) {
		return rapLyricEye(at, stroke)
	}, nil)
}

// thingsInShot builds the animated 3D lyric letter things framed against view at seconds.
func (track rapLyricTrack) thingsInShot(seconds float64, view rapLyricView, cuts []float64) []thing.Thing {
	cue, active := track.cueAt(seconds)
	if !active {
		return nil
	}
	accent := int(cue.At/mosasaurRapBeat + .5)
	side := 1.0
	if accent%4 == 0 && cue.At > 2 {
		side = -1
	}
	anchor, half := rapLyricAnchor(cue.At, seconds, side, view, cuts)
	size := min(.93*half/cue.line.width, .29*half/cue.line.height)
	remaining, age := cue.Until-seconds, seconds-cue.At
	enter := maths.Smooth(0, .23, age)
	leave := 1 - maths.Smooth(0, min(.22, (cue.Until-cue.At)*.33), remaining)
	overshoot := .16 * math.Sin(math.Pi*enter)
	swell := .44 + .56*enter + overshoot - .34*leave
	lift := half * (-.15*(1-enter) + .045*math.Sin(age*9) + .065*leave)
	anchor.Origin = anchor.Out(maths.V(side*.17*half*(1-enter), lift, .18*half*(1-enter)))
	anchor.Orientation = anchor.Orientation.
		Then(maths.About(maths.Up, side*(.49*(1-enter)-.12))).
		Then(maths.About(maths.ZAxis, side*(-.36*(1-enter)+.07)+.061*math.Sin(age*7)))
	anchor.Scale = size * swell

	parts := make([]thing.Thing, 0, len(cue.line.letters))
	for index, letter := range cue.line.letters {
		delay := .012 * float64(index%10)
		arrive := maths.Smooth(delay, delay+.24, age)
		ripple := .055 * math.Sin(age*13-float64(index)*.64)
		local := letter.At.Add(maths.V(.19*(1-arrive), -.29*(1-arrive)+ripple, -.21*(1-arrive)))
		turn := anchor.Orientation.Then(maths.About(maths.ZAxis, .21*(1-arrive)+.075*math.Sin(age*10+float64(index))))
		ink := &rapLyricMaterials[(accent+index/3)%len(rapLyricMaterials)]
		parts = append(parts, thing.Thing{Shape: letter.Mesh, Material: ink,
			Motion: thing.Still(maths.NewSubspace(anchor.Out(local), turn, anchor.Scale))})
	}
	eye, field, _ := view(seconds)
	bottom := .04
	if cue.Text == "FOSSIL\nRECORD" {
		// The introduction pushes toward the skull as this two-line cue grows.
		bottom = .26
	}
	keepRapWordsOnFilm(parts, anchor.Origin, eye, field, bottom)
	return parts
}

// keepRapWordsOnFilm scales and shifts lyric parts so all letter bounds stay inside the frame.
func keepRapWordsOnFilm(parts []thing.Thing, anchor maths.Vec, eye maths.Subspace, wide, bottom float64) {
	tangent := math.Tan(.5 * wide)
	scale := 1.0
	for range 5 {
		left, right, low, high := math.Inf(-1), math.Inf(1), math.Inf(-1), math.Inf(1)
		for _, part := range parts {
			bounds := part.Shape.Bounds()
			at := part.At(0)
			for _, x := range [2]float64{bounds.Min.X, bounds.Max.X} {
				for _, y := range [2]float64{bounds.Min.Y, bounds.Max.Y} {
					for _, z := range [2]float64{bounds.Min.Z, bounds.Max.Z} {
						corner := at.Out(maths.V(x, y, z))
						local := eye.In(anchor.Add(corner.Sub(anchor).Scale(scale)))
						reach := max(0, -local.Z*tangent)
						left = max(left, -.955*reach-local.X)
						right = min(right, .955*reach-local.X)
						low = max(low, bottom*reach-local.Y)
						high = min(high, .535*reach-local.Y)
					}
				}
			}
		}
		if left > right || low > high {
			scale *= .87
			continue
		}
		move := eye.Orientation.Out(maths.V(max(left, min(right, 0)), max(low, min(high, 0)), 0))
		for index := range parts {
			at := parts[index].At(0)
			at.Origin = anchor.Add(at.Origin.Sub(anchor).Scale(scale)).Add(move)
			at.Scale *= scale
			parts[index].Motion = thing.Still(at)
		}
		return
	}
}
