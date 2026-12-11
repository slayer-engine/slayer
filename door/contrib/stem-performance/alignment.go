package stemperformance

import (
	"context"
	"fmt"
	"math"
)

// Observations describes real model outputs for the exact mono PCM passed to
// Observe. Times contains one local onset per row plus the window end.
type Observations struct {
	Times  []float64
	Logits [][]float32
	Blank  int
	Words  []TargetWord
}
type TargetWord struct {
	Text   string
	Phones []TargetPhone
}
type TargetPhone struct {
	ID     int
	Symbol string
	Vowel  bool
}
type Observe func(context.Context, []float64, int, string) (Observations, error)

// ForcedAlign adapts an acoustic model and phonemizer to Author. The score
// supplies the actual model vocabulary, blank ID, emission times and targets.
func ForcedAlign(observe Observe) Align {
	return func(ctx context.Context, pcm []float64, rate int, lyrics string) ([]Word, error) {
		if observe == nil {
			return nil, fmt.Errorf("missing phoneme observation provider")
		}
		o, err := observe(ctx, pcm, rate, lyrics)
		if err != nil {
			return nil, err
		}
		return o.align(ctx, float64(len(pcm))/float64(rate))
	}
}

// align runs Viterbi forced alignment over the logit matrix to time each word and phone.
func (o Observations) align(ctx context.Context, duration float64) ([]Word, error) {
	n := len(o.Logits)
	if n == 0 || len(o.Times) != n+1 || !valid(o.Times[0]) || o.Times[0] < 0 || math.Abs(o.Times[n]-duration) > .00001 {
		return nil, fmt.Errorf("invalid emission clock")
	}
	vocab := len(o.Logits[0])
	if o.Blank < 0 || o.Blank >= vocab {
		return nil, fmt.Errorf("invalid blank ID")
	}
	ids := []int{o.Blank}
	for _, w := range o.Words {
		if w.Text == "" || len(w.Phones) == 0 {
			return nil, fmt.Errorf("empty phonetic target")
		}
		for _, p := range w.Phones {
			if p.ID < 0 || p.ID >= vocab || p.ID == o.Blank || p.Symbol == "" {
				return nil, fmt.Errorf("unknown phone in %s", w.Text)
			}
			ids = append(ids, p.ID, o.Blank)
		}
	}
	states := len(ids)
	if states == 1 || states/2 > n || states > math.MaxInt/n {
		return nil, fmt.Errorf("targets do not fit emission window")
	}
	prev, next := make([]float64, states), make([]float64, states)
	for j := range prev {
		prev[j] = math.Inf(-1)
	}
	prev[0] = 0
	back := make([]uint8, n*states)
	// Each CTC state can stay, advance one, or cross a blank between distinct phones.
	for i, row := range o.Logits {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(row) != vocab || !valid(o.Times[i+1]) || o.Times[i+1] <= o.Times[i] {
			return nil, fmt.Errorf("invalid emission row %d", i)
		}
		for _, v := range row {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 1) {
				return nil, fmt.Errorf("invalid logit at frame %d", i)
			}
		}
		for j, id := range ids {
			best, step := prev[j], 0
			if j >= 1 && prev[j-1] > best {
				best, step = prev[j-1], 1
			}
			if j >= 2 && id != o.Blank && id != ids[j-2] && prev[j-2] > best {
				best, step = prev[j-2], 2
			}
			next[j] = best + float64(row[id])
			back[i*states+j] = uint8(step)
		}
		prev, next = next, prev
	}
	state := states - 1
	if prev[state-1] > prev[state] {
		state--
	}
	if math.IsInf(prev[state], -1) {
		return nil, fmt.Errorf("no finite alignment path")
	}
	first, last := make([]int, states/2), make([]int, states/2)
	for i := n - 1; i >= 0; i-- {
		if state%2 == 1 {
			k := state / 2
			if last[k] == 0 {
				last[k] = i + 1
			}
			first[k] = i
		}
		state -= int(back[i*states+state])
	}
	out := make([]Word, len(o.Words))
	k := 0
	for i, w := range o.Words {
		word := Word{Text: w.Text, Start: o.Times[first[k]]}
		for _, p := range w.Phones {
			frame := first[k]
			row := o.Logits[frame]
			best := row[p.ID]
			for _, v := range row {
				best = max(best, v)
			}
			gap := float64(best) - float64(row[p.ID])
			word.End = o.Times[last[k]]
			vowel := p.Vowel
			word.Phones = append(word.Phones, Phone{p.Symbol, o.Times[frame], word.End, &vowel, &gap})
			k++
		}
		out[i] = word
	}
	return out, nil
}
