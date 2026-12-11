package named

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// Times are seconds from the start of the Salt scene, including for excerpts.
type saltMolluscWord struct {
	Actor, Word                string
	Start, Vowel, Release, End *float64
	Strength                   *float64
}

type saltMolluscWords [2][]saltMolluscWord

// readSaltMolluscWords decodes and validates timed lyric cues for cone-a and cone-b.
func readSaltMolluscWords(source string) (*saltMolluscWords, error) {
	if strings.TrimSpace(source) == "" {
		return nil, nil
	}
	var words []saltMolluscWord
	if err := json.Unmarshal([]byte(source), &words); err != nil {
		return nil, fmt.Errorf("salt-mollusc-words: %w", err)
	}
	if words == nil {
		return nil, fmt.Errorf("salt-mollusc-words: expected an array")
	}
	var track saltMolluscWords
	for i, w := range words {
		voice := 0
		switch w.Actor {
		case "cone-a":
		case "cone-b":
			voice = 1
		default:
			return nil, fmt.Errorf("salt-mollusc-words: unknown actor %q", w.Actor)
		}
		if strings.TrimSpace(w.Word) == "" || w.Start == nil || w.Vowel == nil || w.Release == nil || w.End == nil ||
			*w.Start < 0 || *w.Vowel <= *w.Start || *w.Release < *w.Vowel || *w.End <= *w.Release {
			return nil, fmt.Errorf("salt-mollusc-words: invalid word or timing at entry %d", i+1)
		}
		prior := track[voice]
		if w.Strength != nil && !(*w.Strength >= 0 && *w.Strength <= 1) {
			return nil, fmt.Errorf("salt-mollusc-words: strength outside [0,1] for %q", w.Word)
		}
		if len(prior) > 0 && *w.Start < *prior[len(prior)-1].End {
			return nil, fmt.Errorf("salt-mollusc-words: overlapping or unordered cues for %s", w.Actor)
		}
		track[voice] = append(prior, w)
	}
	return &track, nil
}

// articulation evaluates the signed crown articulation envelope at seconds for voice.
func (track *saltMolluscWords) articulation(seconds float64, voice int) float64 {
	for _, word := range track[voice] {
		start, vowel, release, end := *word.Start, *word.Vowel, *word.Release, *word.End
		if seconds < start {
			break
		}
		if seconds >= end {
			continue
		}
		attack := start + .42*(vowel-start)
		strength := 1.
		if word.Strength != nil {
			strength = *word.Strength
		}
		if seconds < attack {
			return -.55 * strength * maths.Smooth(start, attack, seconds)
		}
		return strength * (-.55 + 1.30*maths.Smooth(attack, vowel, seconds)) *
			(1 - maths.Smooth(release, end, seconds))
	}
	return 0
}
