// Package beatsanalysis reads an audio file and writes an editable,
// explicitly estimated beat grid beside it, by the beats package. It
// never edits the audio and never replaces an existing score.
package beatsanalysis

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/slayer-engine/scrith/music/beats"
	"github.com/slayer-engine/slayer/interfaces/movie"
	yaml "gopkg.in/yaml.v3"
)

// Request is one analysis: the audio, an optional aligned drum stem to
// analyse in its place, the new score's path, and the settings checked
// by the caller.
type Request struct {
	Audio    string
	Drums    string
	Out      string
	Settings beats.Settings
}

// Analyse keeps the file identity with the estimated grid. Analysis
// never edits the audio, normalizes its playback or changes its speed.
// It writes the new score and says what it found to said. It is the
// verb's old analyseFile, moved as it was: over fifty lines, left whole.
func Analyse(request Request, said io.Writer) error {
	path, err := filepath.Abs(request.Audio)
	if err != nil {
		return err
	}
	hash, err := audioHash(path)
	if err != nil {
		return err
	}
	sound, err := movie.ReadSound(path)
	if err != nil {
		return err
	}
	analysis, stem, err := analysisSound(request.Drums, sound)
	if err != nil {
		return err
	}
	grid, err := beats.Detect(analysis.Samples(), analysis.Rate(),
		request.Settings)
	if err != nil {
		return err
	}
	after, err := audioHash(path)
	if err != nil || hash != after {
		return fmt.Errorf("audio changed while analysing: %s: %v", path, err)
	}
	grid.Score.Audio, grid.Score.SHA256 = path, hash
	grid.Score.Duration = sound.Duration().Seconds()
	grid.Score.Analysis = stem
	if stem != nil {
		grid.Score.Method = "drum-stem-energy-dp-v1"
	}
	if err := grid.Check(); err != nil {
		return err
	}
	raw, err := yaml.Marshal(grid)
	if err != nil {
		return err
	}
	if err := writeNew(request.Out, raw); err != nil {
		return err
	}
	fmt.Fprintf(said, "%d estimated beats over %.3f seconds; "+
		"check the visual metronome: %s\n", len(grid.Score.Beats.Times),
		grid.Score.Duration, request.Out)
	return nil
}

// analysisSound keeps the stem on the original audio timeline. A stem of
// different length is refused: blindly aligning starts would hide a trim.
func analysisSound(path string, original movie.Sound) (movie.Sound,
	*beats.Input, error) {
	if path == "" {
		return original, nil, nil
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return movie.Sound{}, nil, err
	}
	before, err := audioHash(path)
	if err != nil {
		return movie.Sound{}, nil, err
	}
	stem, err := movie.ReadSound(path)
	if err != nil {
		return movie.Sound{}, nil, err
	}
	after, err := audioHash(path)
	if err != nil || before != after {
		return movie.Sound{}, nil, fmt.Errorf("analysis stem changed during read")
	}
	if stem.Rate() != original.Rate() || stem.Length() != original.Length() {
		return movie.Sound{}, nil, fmt.Errorf("drum stem must retain original "+
			"sample rate and length: stem %d/%d, original %d/%d",
			stem.Rate(), stem.Length(), original.Rate(), original.Length())
	}
	return stem, &beats.Input{File: path, SHA256: before}, nil
}

// audioHash identifies the encoded source, streaming rather than copying it.
func audioHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}

// writeNew refuses an existing score, leaving human corrections intact.
func writeNew(path string, raw []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(raw)
	err = errors.Join(writeErr, file.Sync(), file.Close())
	if err != nil {
		os.Remove(path)
	}
	return err
}
