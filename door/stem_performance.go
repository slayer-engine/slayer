package door

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/janearc/puzzlemouth/pzm"
	"github.com/janearc/puzzlemouth/verb"
	performance "github.com/slayer-engine/slayer/door/contrib/stem-performance"
)

const stemPerformanceHelp = `# stem-performance

slayer stem-performance SCORE.json [--observations MODEL.json]

Write the authored shot-local jaw, articulation and drum events as JSON
to standard output. Stem paths are relative to the score. The optional
model observations are keyed by the mono analysis window's PCM SHA-256.
See contrib/stem-performance/README.md for formats and clock conventions.
`

// declareStemPerformance registers the stem-performance subcommand on the slayer tool.
func declareStemPerformance(made verbDeclarations, env Env) {
	facts := verb.NewFacts(verb.WritesTo("standard output"), verb.LeavesAlone, verb.ThisMachine, verb.NoOne, verb.Light)
	made.Verb("stem-performance", verb.NoShort, "author jaw and percussion cues from isolated stems", stemPerformanceHelp, "Example_stemPerformance", facts, func(call pzm.Call) error {
		if len(call.Args()) != 1 {
			return fmt.Errorf("needs one stem score JSON file")
		}
		path := call.Args()[0]
		if !filepath.IsAbs(path) {
			path = filepath.Join(env.directory, path)
		}
		var score performance.Score
		if err := readStemJSON(path, &score); err != nil {
			return err
		}
		base := filepath.Dir(path)
		resolve := func(path string) string {
			if path != "" && !filepath.IsAbs(path) {
				return filepath.Join(base, path)
			}
			return path
		}
		for i := range score.Performers {
			score.Performers[i].Stem = resolve(score.Performers[i].Stem)
		}
		score.Drums = resolve(score.Drums)
		var align performance.Align
		if call.Given("observations") {
			observations := call.Value("observations")
			if !filepath.IsAbs(observations) {
				observations = filepath.Join(env.directory, observations)
			}
			var bank map[string]performance.Observations
			if err := readStemJSON(observations, &bank); err != nil {
				return err
			}
			align = performance.ForcedAlign(observationLookup(bank))
		}
		if call.DryRun() {
			_, err := fmt.Fprintf(call.Out(), "would author %.3f seconds from %s\n", score.Duration, path)
			return err
		}
		take, err := performance.Author(env.ctx, score, align)
		if err != nil {
			return err
		}
		return json.NewEncoder(call.Out()).Encode(take)
	}, pzm.Value("observations", verb.NoShort, "precomputed phoneme model observations for forced alignment"))
}

// readStemJSON reads and JSON-unmarshals a stem score or observation file into v.
func readStemJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// observationLookup returns an Observe callback backed by a PCM-SHA256-keyed observation bank.
func observationLookup(bank map[string]performance.Observations) performance.Observe {
	return func(_ context.Context, pcm []float64, _ int, lyrics string) (performance.Observations, error) {
		h := sha256.New()
		var b [4]byte
		for _, v := range pcm {
			binary.LittleEndian.PutUint32(b[:], math.Float32bits(float32(v)))
			h.Write(b[:])
		}
		key := hex.EncodeToString(h.Sum(nil))
		obs, ok := bank[key]
		if !ok {
			return performance.Observations{}, fmt.Errorf("missing model observations for PCM %s", key)
		}
		words := make([]string, len(obs.Words))
		for i, w := range obs.Words {
			words[i] = w.Text
		}
		if strings.Join(strings.Fields(lyrics), " ") != strings.Join(words, " ") {
			return performance.Observations{}, fmt.Errorf("phonetic target words differ from lyrics")
		}
		return obs, nil
	}
}
