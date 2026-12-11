package stemperformance

import (
	"math"
	"slices"
	"sort"
	"strings"
)

// db converts linear power to decibels with a -120 dB floor.
func db(power float64) float64 { return 10 * math.Log10(max(1e-12, power)) }

// clamp restricts x to [0, 1].
func clamp(x float64) float64 { return min(1, max(0, x)) }

// round rounds x to four decimal places.
func round(x float64) float64 { return math.Floor(x*10000+.5) / 10000 }

// quantile returns the q-th empirical quantile of x.
func quantile(x []float64, q float64) float64 {
	copy := slices.Clone(x)
	slices.Sort(copy)
	return copy[int(math.Round(q*float64(len(copy)-1)))]
}

// periodicity returns the peak normalized autocorrelation across vocal pitch lags.
func periodicity(x []float64) float64 {
	best := 0.
	for lag := rate / 800; lag <= (rate+64)/65; lag += 4 {
		if len(x)-lag < rate*8/1000 {
			continue
		}
		var xy, xx, yy float64
		for i := lag; i < len(x); i += 4 {
			a, b := x[i], x[i-lag]
			xy += a * b
			xx += a * a
			yy += b * b
		}
		best = max(best, xy/math.Sqrt(xx*yy+1e-16))
	}
	return best
}

// analyze computes frame-level energy, voicing and jaw articulation tracks from PCM.
func (track *Track) analyze(x []float64) {
	energy := make([]float64, 0, (len(x)+hop-1)/hop)
	for i := 0; i < len(x); i += hop {
		span := x[i:min(len(x), i+hop)]
		var sum, squares float64
		for _, v := range span {
			sum += v
			squares += v * v
		}
		n := float64(len(span))
		energy = append(energy, db(squares/n-(sum/n)*(sum/n)))
	}
	peak := quantile(energy, .97)
	gate := max(-63, min(peak-23, quantile(energy, .12)+9))
	track.GateDb = round(gate)
	wi, held, last := 0, 0, ""
	for frame, e := range energy {
		i := frame * hop
		t := float64(i) / rate
		for wi < len(track.Words) && track.Words[wi].End <= t {
			wi++
		}
		var word, phone *string
		var explicit *bool
		sym := ""
		if wi < len(track.Words) && track.Words[wi].Start <= t {
			w := &track.Words[wi]
			word = &w.Text
			for j := range w.Phones {
				p := &w.Phones[j]
				if p.Start <= t && p.End > t {
					phone, explicit = &p.Phone, p.Vowel
					sym = strings.Map(func(r rune) rune {
						if strings.ContainsRune("ˈˌː", r) {
							return -1
						}
						return r
					}, p.Phone)
					break
				}
			}
		}
		period := periodicity(x[max(0, i-hop):min(len(x), i+2*hop)])
		level := clamp((e - gate) / max(12, peak-gate))
		voiced := level > .10 && period > .48
		vowel := strings.ContainsAny(sym, "aeiouæɐɑɒəɛɚɜɝɞɪɨʊʉʌɔøœy")
		if explicit != nil {
			vowel = *explicit
		}
		if !voiced || phone != nil && !vowel || sym != "" && last != "" && last != sym {
			held = 0
		}
		if voiced && (phone == nil || vowel) {
			held++
		}
		last = sym
		state := "unvoiced"
		gape := .10 + .68*level
		if !vowel && !voiced {
			gape *= .44
		}
		accent := clamp((level - .32) * 1.45)
		switch {
		case slices.Contains([]string{"p", "b", "m", "t", "d", "k", "ɡ", "g", "ʔ"}, sym):
			state, gape, accent = "closure", .07, 0
			if sym == "p" || sym == "b" || sym == "m" {
				gape = .012
			}
		case level < .08:
			state, gape, accent = "rest", .012, 0
		case held >= 12:
			state = "hold"
		case voiced:
			state = "voiced"
		}
		reach, lift := .15, .22
		if slices.Contains([]string{"t", "d", "n", "l", "s", "z", "θ", "ð"}, sym) {
			reach, lift = .52, .68
		}
		if vowel {
			lift = .48
		}
		track.Jaw = append(track.Jaw, Jaw{t, round(gape), round(accent), round(level * reach), round(level * lift)})
		track.Articulation = append(track.Articulation, Articulation{t, state, word, phone, voiced, round(period), round(e)})
	}
	lastKey := track.Jaw[len(track.Jaw)-1]
	lastKey.At = float64(len(x)) / rate
	track.Jaw = append(track.Jaw, lastKey)
}

// drums detects high-pass transient hits and returns timed drum events.
func drums(x []float64, start float64) []Event {
	a := math.Exp(-2 * math.Pi * 5500 / rate)
	var prev, first, prevFirst, second float64
	high := []float64{}
	for i := 0; i < len(x); i += hop {
		span := x[i:min(len(x), i+hop)]
		sum := 0.
		for _, v := range span {
			first = a * (first + v - prev)
			prev = v
			second = a * (second + first - prevFirst)
			prevFirst = first
			sum += second * second
		}
		high = append(high, sum/float64(len(span)))
	}
	mean := func(lo, hi int) float64 {
		lo = max(0, lo)
		hi = min(len(high), hi)
		var sum float64
		for i := lo; i < hi; i++ {
			sum += high[i]
		}
		return sum / float64(max(1, hi-lo))
	}
	front, pre := make([]float64, len(high)), make([]float64, len(high))
	for i := range high {
		front[i], pre[i] = mean(i, i+3), mean(i-7, i-1)
	}
	scale := max(1e-10, quantile(front, .98))
	hits := []int{}
	for i, f := range front {
		if f-pre[i] > .07*scale && db(f) > -64 && db(f)-db(pre[i]) > 4 {
			hits = append(hits, i)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { u, v := hits[i], hits[j]; return front[u]-pre[u] > front[v]-pre[v] })
	busy := make([]bool, len(high))
	events := []Event{}
	for _, i := range hits {
		if busy[i] {
			continue
		}
		for j := max(0, i-10); j < min(len(high), i+11); j++ {
			busy[j] = true
		}
		tail := db(mean(i+8, i+22))
		f := db(front[i])
		complete := i+22 <= len(high)
		kind := "bright-attack"
		if complete && tail-f > -13 {
			kind = "crash-candidate"
		}
		strength := clamp(.68*math.Sqrt(front[i]/scale) + .32*clamp((tail-f+24)/24))
		at := float64(i*hop) / rate
		events = append(events, Event{at, start + at, kind, round(strength), DrumEvidence{round(f), round(db(pre[i])), round(tail), complete, i >= 7, .01}})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At < events[j].At })
	return events
}
