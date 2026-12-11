// Package multicam assembles four synchronized finished camera movies.
package multicam

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FourUp takes inputs in reading order. Input zero supplies the only audio.
// All camera files and the published result must span the same frame clock.
func FourUp(ctx context.Context, films [4]string, out string, cellWidth, cellHeight int) error {
	if cellWidth <= 0 || cellHeight <= 0 || cellWidth%2 != 0 || cellHeight%2 != 0 {
		return fmt.Errorf("four-up needs positive even cell dimensions")
	}
	if _, err := os.Lstat(out); err == nil {
		return fmt.Errorf("%s already exists", out)
	} else if !os.IsNotExist(err) {
		return err
	}
	var clock filmClock
	for i, p := range films {
		candidate, err := checkVideo(ctx, p, 0, 0)
		if err != nil {
			return fmt.Errorf("camera %d: %w", i+1, err)
		}
		if i == 0 {
			clock = candidate
		} else if !clock.matches(candidate) {
			return fmt.Errorf("camera %d does not match the master frame count and rate", i+1)
		}
	}
	master, err := audioSignature(ctx, films[0], clock)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(out), ".four-up-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "master.mp4")
	args := []string{"-nostdin", "-v", "error", "-xerror", "-filter_complex_threads", "1"}
	var filters []string
	for i, p := range films {
		args = append(args, "-i", p)
		filters = append(filters, fmt.Sprintf("[%d:v:0]scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2:reset_sar=1,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black,format=yuv420p[c%d]", i, cellWidth, cellHeight, cellWidth, cellHeight, i))
	}
	filters = append(filters, "[c0][c1][c2][c3]xstack=inputs=4:layout=0_0|w0_0|0_h0|w0_h0[v]")
	args = append(args, "-filter_complex", strings.Join(filters, ";"), "-map", "[v]", "-map", "0:a:0", "-map_metadata", "-1", "-fps_mode", "passthrough", "-c:v", "hevc_videotoolbox", "-profile:v", "main", "-b:v", "32M", "-tag:v", "hvc1", "-colorspace", "bt709", "-color_trc", "bt709", "-color_primaries", "bt709", "-c:a", "copy", "-movflags", "+faststart", "-n", tmp)
	if _, err := command(ctx, "ffmpeg", args...); err != nil {
		return err
	}
	outputClock, err := checkVideo(ctx, tmp, 2*cellWidth, 2*cellHeight)
	if err != nil {
		return err
	}
	if !clock.matches(outputClock) {
		return fmt.Errorf("assembled frame count or rate differs from the master")
	}
	assembled, err := audioSignature(ctx, tmp, clock)
	if err != nil {
		return err
	}
	if !bytes.Equal(master, assembled) {
		return fmt.Errorf("assembled audio packets or playback times differ from the original")
	}
	// Both paths share a filesystem. A simultaneous writer can never win by
	// replacing an already verified file at this destination.
	return os.Link(tmp, out)
}

// command runs an external media tool and fails if it exits nonzero or writes to stderr.
func command(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	if stderr.Len() != 0 {
		return nil, fmt.Errorf("%s: %s", name, strings.TrimSpace(stderr.String()))
	}
	return data, nil
}
