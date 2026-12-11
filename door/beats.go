package door

// beats estimates a track's beat grid and writes it as a new, editable
// score marked estimated, by beatsanalysis. It reads the audio and
// writes the score file named; it never replaces a score that exists.

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	"github.com/slayer-engine/scrith/music/beats"
	"github.com/slayer-engine/slayer/door/beatsanalysis"
)

// The defaults and limits of the beats verb's numbers, as they were when
// the tool stood alone.
const (
	beatsMeterDefault = 4  // authored beats per bar when --meter is not given
	beatsMeterMost    = 32 // the most beats a bar may hold
	beatsFirstNone    = -1 // --first when not given: keep every beat
)

// beatsHelp is beats' page.
const beatsHelp = `# beats

slayer beats AUDIO --out SCORE.yaml [--drums STEM] [--tempo BPM]
    [--meter BEATS] [--first SECONDS]

Read stereo PCM through the movie reader. Write a Moonlake-compatible
score marked estimated; check its visual metronome before use.

--out is the new score's path. An existing score is never replaced.
--drums names a drum stem aligned to the audio, analysed in its place; it
must keep the audio's sample rate and length. --tempo is a target BPM;
the tempo is estimated when it is omitted. --meter is the authored beats
per bar, four when omitted. --first is the first bar's beat, in audio
seconds.
`

// declareBeats adds the beats verb to the tool.
func declareBeats(made verbDeclarations) {
	facts := verb.NewFacts(verb.WritesTo("the named score file"),
		verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("beats", verb.NoShort, "estimate a track's beat grid",
		beatsHelp, "Example_beats", facts, beatsAnalysed,
		pzm.Value("out", verb.NoShort, "new YAML score path"),
		pzm.Value("drums", verb.NoShort, "aligned drum stem for analysis"),
		pzm.Value("tempo", verb.NoShort, "target BPM; estimate when omitted"),
		pzm.Value("meter", verb.NoShort, "authored beats per bar; default 4"),
		pzm.Value("first", verb.NoShort, "first bar's beat, audio seconds"))
}

// beatsAnalysed validates selection before opening audio and never
// replaces a score.
func beatsAnalysed(call pzm.Call) error {
	if len(call.Args()) != one || call.Value("out") == "" {
		return errors.New("needs one audio file and --out SCORE.yaml")
	}
	tempo, tempoErr := beatsNumber(call, "tempo", nothing)
	meter, meterErr := beatsNumber(call, "meter", beatsMeterDefault)
	first, firstErr := beatsNumber(call, "first", beatsFirstNone)
	if err := errors.Join(tempoErr, meterErr, firstErr); err != nil {
		return err
	}
	if math.IsNaN(meter) || math.IsInf(meter, nothing) || meter < one ||
		meter > beatsMeterMost || math.Trunc(meter) != meter {
		return fmt.Errorf("meter is a whole count in 1..32")
	}
	settings := beats.Settings{Tempo: tempo, Meter: int(meter), First: first}
	if err := settings.Check(); err != nil {
		return err
	}
	if call.DryRun() {
		fmt.Fprintln(call.Out(), "would analyse", call.Args()[nothing])
		return nil
	}
	return beatsanalysis.Analyse(beatsanalysis.Request{
		Audio: call.Args()[nothing], Drums: call.Value("drums"),
		Out: call.Value("out"), Settings: settings}, call.Out())
}

// beatsNumber reads a declared numeric flag, preserving the default if
// unsaid.
func beatsNumber(call pzm.Call, flag string, fallback float64) (float64,
	error) {
	if !call.Given(flag) {
		return fallback, nil
	}
	value, err := strconv.ParseFloat(call.Value(flag), 64)
	if err != nil {
		return nothing, fmt.Errorf("--%s needs a number: %w", flag, err)
	}
	return value, nil
}
