# Authoring performance cues from stems

Go package `github.com/slayer-engine/slayer/door/contrib/stem-performance` prepares shot-local facial keys and percussion events before drawing. It requires FFmpeg on the authoring host. A renderer consumes the saved performance data.

```go
import performance "github.com/slayer-engine/slayer/door/contrib/stem-performance"

// words is []performance.Word in absolute source seconds.
// ReadTranscript accepts JSON words or Rondo's nested cues[].words.
score := performance.Score{
    SourceOffset: 78.4, Duration: 12,
    Performers: []performance.Performer{
        {ID: "lead", Stem: "lead.wav", Transcript: words},
        {ID: "choir", Stem: "choir.wav"},
    },
    Drums: "drums.wav",
}
take, err := performance.Author(ctx, score, nil)
```

Check the error before using the result. Encode each track’s Jaw with encoding/json and supply it as the named reef or studio scene’s rap-cues value. Encode Events separately for percussion bindings. Each performer needs an aligned isolated stem. A mixed choir drives one ensemble. The mono 24 kHz analysis window rounds both source offset and duration to samples, refuses short decodes and records the exact PCM digest.

Each Word has text, start, end and optional phones with IPA labels and absolute source spans. The 10 ms grid reports measured RMS, periodicity, current word and phone, and an estimated rest, closure, voiced, unvoiced or hold. Jaw aperture, tongue reach and lift are artistic mappings. Without phones, closure identity is unknown. The last facial key carries its pose through the exact cut.

For untimed lyrics, supply Performer.Lyrics and pass an Align callback. ForcedAlign(observe) provides a Go CTC aligner. Its Observe callback supplies model logits, absolute vocabulary indices, blank ID, IPA target words and frame times relative to the input audio window. The alignment records phone boundaries and the difference from the strongest class at onset. A checked-in Go acoustic model or phonemizer is not bundled. A caller with existing Rondo alignments can use ReadTranscript directly. With a model provider and a timed transcript, Author aligns missing phones inside complete interior words lasting at least 40 ms.

Drum events report shot and source time, relative strength and high-band front, pre-onset and tail evidence. Continuing high-frequency energy marks a crash candidate. Shorter transients yield bright attacks. Strength scales within the excerpt. Onsets have 10 ms grid spacing and a three-frame front window. Events at a boundary identify incomplete evidence. An isolated cymbal stem improves selectivity. Rig bindings choose motion and phase independently.

## Slayer invocation

Run `slayer stem-performance take.json > performance.json`. With model outputs, add `--observations emissions.json`. Stem paths are relative to the score. The JSON below describes a twelve-second excerpt with a lead and an isolated drum track.

```json
{
  "sourceOffset": 78.4,
  "duration": 12,
  "performers": [
    {"id": "lead", "stem": "vocals.wav", "transcript": [
      {"text": "I", "start": 78.66, "end": 78.95}
    ]}
  ],
  "drums": "drums.wav"
}
```

For forced alignment replace transcript with lyrics. Supply a JSON object keyed by SHA-256 of the precise excerpt’s mono 24 kHz float32 little-endian PCM. Each value has times (local seconds, one more entry than rows), logits (frame × vocabulary), blank (class ID) and words. Each word has text and phones. Each phone has id, symbol and vowel. The CLI validates the target spelling against lyrics. A timed-word score with optional observations needs model data for each interior word that lacks phones. Renderers read the resulting cue arrays directly.
