package stemperformance

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"strings"
)

const rate = 24000
const hop = rate / 100

// Align returns words and phones in seconds from the start of its PCM window.
type Align func(context.Context, []float64, int, string) ([]Word, error)

// ReadTranscript accepts a word array or a Rondo cues[].words export.
func ReadTranscript(data []byte) ([]Word, error) {
	var words []Word
	if err := json.Unmarshal(data, &words); err == nil && words != nil {
		return words, nil
	}
	var doc struct{ Cues []struct{ Words []Word } }
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Cues == nil {
		return nil, fmt.Errorf("expected timed words or cues")
	}
	for _, c := range doc.Cues {
		words = append(words, c.Words...)
	}
	return words, nil
}

// valid reports whether x is finite.
func valid(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// decode extracts a mono 24 kHz float32 PCM slice from path over [first, first+count).
func decode(ctx context.Context, path string, first, count int) ([]float64, Evidence, error) {
	filter := fmt.Sprintf("aresample=%d,atrim=start_sample=%d:end_sample=%d", rate, first, first+count)
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-i", path, "-map", "0:a:0", "-af", filter, "-ac", "1", "-ar", "24000", "-c:a", "pcm_f32le", "-f", "f32le", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, Evidence{}, fmt.Errorf("decode %s: %w: %s", path, err, stderr.String())
	}
	if len(data) != 4*count {
		return nil, Evidence{}, fmt.Errorf("short stem %s: wanted %d samples, got %d", path, count, len(data)/4)
	}
	pcm := make([]float64, count)
	for i := range pcm {
		pcm[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:])))
		if !valid(pcm[i]) {
			return nil, Evidence{}, fmt.Errorf("nonfinite PCM in %s", path)
		}
	}
	return pcm, Evidence{Path: path, MonoPcmSha256: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

// clipped trims and shifts word and phone timings into the [start, end) window.
func clipped(words []Word, start, end float64) ([]Word, error) {
	out := []Word{}
	prev := math.Inf(-1)
	for _, w := range words {
		if !valid(w.Start) || !valid(w.End) || w.Start < prev || w.End <= w.Start || strings.TrimSpace(w.Text) == "" {
			return nil, fmt.Errorf("invalid word timing for %q", w.Text)
		}
		prev = w.End
		phones := []Phone{}
		last := w.Start
		for _, p := range w.Phones {
			if !valid(p.Start) || !valid(p.End) || p.End <= p.Start || p.Start < last-.00001 || p.End > w.End+.00001 || p.Phone == "" {
				return nil, fmt.Errorf("invalid phone timing for %q", w.Text)
			}
			last = p.End
			if p.End <= start || p.Start >= end {
				continue
			}
			p.Start, p.End = max(0, p.Start-start), min(end, p.End)-start
			phones = append(phones, p)
		}
		if w.End > start && w.Start < end {
			w.Start, w.End, w.Phones = max(0, w.Start-start), min(end, w.End)-start, phones
			out = append(out, w)
		}
	}
	return out, nil
}

// wordsFor resolves timed words and phones for one performer's excerpt.
func wordsFor(ctx context.Context, p Performer, pcm []float64, start float64, align Align) ([]Word, string, error) {
	dur := float64(len(pcm)) / rate
	if p.Lyrics != "" {
		if p.Transcript != nil || align == nil || strings.TrimSpace(p.Lyrics) == "" {
			return nil, "", fmt.Errorf("untimed lyrics need an aligner and no timed transcript")
		}
		words, err := align(ctx, pcm, rate, p.Lyrics)
		if err != nil {
			return nil, "", err
		}
		words, err = clipped(words, 0, dur)
		return words, "lyrics forced to this isolated excerpt", err
	}
	words, err := clipped(p.Transcript, start, start+dur)
	if err != nil {
		return nil, "", err
	}
	if p.Transcript == nil {
		return words, "acoustic only", nil
	}
	method := "supplied source-time transcript"
	if align == nil {
		return words, method, nil
	}
	for i := range words {
		w := &words[i]
		lo, hi := int(math.Round(w.Start*rate)), int(math.Round(w.End*rate))
		if len(w.Phones) > 0 || lo == 0 || hi >= len(pcm) || hi-lo < rate/25 {
			continue
		}
		aligned, err := align(ctx, pcm[lo:hi], rate, w.Text)
		if err != nil {
			return nil, "", err
		}
		aligned, err = clipped(aligned, 0, float64(hi-lo)/rate)
		if err != nil {
			return nil, "", err
		}
		for _, word := range aligned {
			for _, p := range word.Phones {
				p.Start = max(w.Start, float64(lo)/rate+p.Start)
				p.End = min(w.End, float64(lo)/rate+p.End)
				if p.End > p.Start {
					w.Phones = append(w.Phones, p)
				}
			}
		}
	}
	return words, method + " with excerpt-interior word alignment", nil
}

// Author decodes the score stems and derives timed articulation and drum events.
func Author(ctx context.Context, s Score, align Align) (Performance, error) {
	if !valid(s.Duration) || !valid(s.SourceOffset) || s.Duration <= 0 || s.SourceOffset < 0 || (s.Duration+s.SourceOffset)*rate >= float64(math.MaxInt/4) {
		return Performance{}, fmt.Errorf("invalid analysis range")
	}
	first, n := int(math.Round(s.SourceOffset*rate)), int(math.Round(s.Duration*rate))
	if n < 2 || len(s.Performers) == 0 && s.Drums == "" {
		return Performance{}, fmt.Errorf("supply a stem and at least two samples")
	}
	start := float64(first) / rate
	result := Performance{Clock: Clock{start, float64(n) / rate, rate, first, first + n}, Performers: []Track{}, Events: []Event{}}
	seen := map[string]bool{}
	for _, p := range s.Performers {
		if seen[p.ID] || p.ID == "" || p.Stem == "" {
			return Performance{}, fmt.Errorf("each performer needs a unique ID and stem")
		}
		seen[p.ID] = true
		pcm, evidence, err := decode(ctx, p.Stem, first, n)
		if err != nil {
			return Performance{}, err
		}
		words, method, err := wordsFor(ctx, p, pcm, start, align)
		if err != nil {
			return Performance{}, fmt.Errorf("%s: %w", p.ID, err)
		}
		evidence.Method = method
		track := Track{ID: p.ID, Evidence: evidence, Words: words}
		track.analyze(pcm)
		result.Performers = append(result.Performers, track)
	}
	if s.Drums != "" {
		pcm, evidence, err := decode(ctx, s.Drums, first, n)
		if err != nil {
			return Performance{}, err
		}
		result.Drums = &evidence
		result.Events = drums(pcm, start)
	}
	return result, nil
}
