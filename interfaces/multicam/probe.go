package multicam

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
)

type mediaStream struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Channels   int    `json:"channels"`
	Start      *int64 `json:"start_pts"`
	Duration   *int64 `json:"duration_ts"`
	Base       string `json:"time_base"`
	Rate       string `json:"avg_frame_rate"`
	SampleRate string `json:"sample_rate"`
}

type filmClock struct {
	count  int
	period *big.Rat
}

// time returns the exact presentation timestamp of frame in seconds.
func (clock filmClock) time(frame int) *big.Rat {
	return new(big.Rat).Mul(clock.period, new(big.Rat).SetInt64(int64(frame)))
}

// matches reports whether clock has the same frame count and exact frame period as other.
func (clock filmClock) matches(other filmClock) bool {
	return clock.count == other.count && clock.period.Cmp(other.period) == 0
}

// A container may use a different integer time base after remuxing.
func secondsAt(ticks *int64, unit *big.Rat) *big.Rat {
	if ticks == nil {
		return nil
	}
	return new(big.Rat).Mul(unit, new(big.Rat).SetInt64(*ticks))
}

// checkVideo probes path and verifies a single constant-rate zero-based video stream.
func checkVideo(ctx context.Context, path string, width, height int) (filmClock, error) {
	data, err := command(ctx, "ffprobe", "-v", "error", "-select_streams", "v", "-show_streams", "-show_frames", "-show_entries", "stream=width,height,start_pts,duration_ts,time_base,avg_frame_rate:frame=best_effort_timestamp", "-of", "json", path)
	if err != nil {
		return filmClock{}, err
	}
	var report struct {
		Streams []mediaStream
		Frames  []struct {
			At *int64 `json:"best_effort_timestamp"`
		}
	}
	if err = json.Unmarshal(data, &report); err != nil {
		return filmClock{}, err
	}
	if len(report.Streams) != 1 || len(report.Frames) == 0 {
		return filmClock{}, fmt.Errorf("%s needs one nonempty video stream", path)
	}
	s := report.Streams[0]
	rate, ok := new(big.Rat).SetString(s.Rate)
	if !ok || rate.Sign() <= 0 {
		return filmClock{}, fmt.Errorf("%s has invalid frame rate %q", path, s.Rate)
	}
	unit, ok := new(big.Rat).SetString(s.Base)
	if !ok || unit.Sign() <= 0 {
		return filmClock{}, fmt.Errorf("%s has invalid time base %q", path, s.Base)
	}
	clock := filmClock{len(report.Frames), new(big.Rat).Inv(rate)}
	duration := secondsAt(s.Duration, unit)
	if s.Start == nil || *s.Start != 0 || duration == nil || duration.Cmp(clock.time(clock.count)) != 0 {
		return filmClock{}, fmt.Errorf("%s must start at zero and have a whole number of constant-rate frames", path)
	}
	if width != 0 && (s.Width != width || s.Height != height) {
		return filmClock{}, fmt.Errorf("%s is %dx%d, expected %dx%d", path, s.Width, s.Height, width, height)
	}
	for i, f := range report.Frames {
		t := secondsAt(f.At, unit)
		if t == nil || t.Cmp(clock.time(i)) != 0 {
			return filmClock{}, fmt.Errorf("%s frame %d is off its %s fps clock", path, i, s.Rate)
		}
	}
	return clock, nil
}

// audioSignature probes path for a matching stereo audio track and returns its packet hashes.
func audioSignature(ctx context.Context, path string, clock filmClock) ([]byte, error) {
	data, err := command(ctx, "ffprobe", "-v", "error", "-select_streams", "a", "-show_streams", "-show_entries", "stream=channels,sample_rate,start_pts,duration_ts,time_base", "-of", "json", path)
	if err != nil {
		return nil, err
	}
	var report struct{ Streams []mediaStream }
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	if len(report.Streams) != 1 {
		return nil, fmt.Errorf("%s needs one master audio track", path)
	}
	s := report.Streams[0]
	unit, ok := new(big.Rat).SetString(s.Base)
	sampleRate, err := strconv.ParseInt(s.SampleRate, 10, 32)
	if !ok || unit.Sign() <= 0 || err != nil || sampleRate <= 0 || s.Channels != 2 || s.Start == nil || *s.Start != 0 || s.Duration == nil {
		return nil, fmt.Errorf("%s needs a zero-based stereo sample clock", path)
	}
	// A fractional frame rate can end between two audio samples. The closest
	// sample is the only allowed rounding; packet identity is checked separately.
	delta := new(big.Rat).Sub(secondsAt(s.Duration, unit), clock.time(clock.count))
	if delta.Abs(delta).Cmp(big.NewRat(1, 2*sampleRate)) > 0 {
		return nil, fmt.Errorf("%s audio and picture endpoints differ by more than half a sample", path)
	}
	packets, err := command(ctx, "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_packets", "-show_data_hash", "sha256", "-show_entries", "packet=pts_time,duration_time,data_hash:packet_side_data=skip_samples,discard_padding", "-of", "compact=p=0:nk=1", path)
	if err == nil && len(packets) == 0 {
		return nil, fmt.Errorf("%s audio contains no packets", path)
	}
	return packets, err
}
