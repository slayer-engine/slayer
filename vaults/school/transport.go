package school

import (
	"context"
	"errors"
	"math"
)

// ErrUnproven indicates that the model cannot certify the supplied paths.
var ErrUnproven = errors.New("school transport is unproven")

// ErrBudget indicates that the layer evaluation budget was exhausted.
var ErrBudget = errors.New("school transport budget exceeded")

// Transmission encloses the transmittance of every ray in a footprint.
//
// lengths must contain a certified per-layer path-length interval in meters
// covering every ray in the footprint. The caller's transport legs must be
// contained within this model; other media and geometry are outside this
// result. budget is the maximum number of layers examined. The lower optical
// depth uses only water. The upper optical depth allows each ray to be inside
// a fish for its full in-water path. No fish lockets are opened.
func (s *School) Transmission(ctx context.Context, frame *Frame, lengths []Range, budget uint64) (Range, error) {
	if err := ctx.Err(); err != nil {
		return Range{}, err
	}
	if !s.pristine(frame) || len(lengths) != len(s.water) {
		return Range{}, ErrUnproven
	}
	if uint64(len(s.water)) > budget {
		return Range{}, ErrBudget
	}
	fish := s.fishExtinction
	if s.count == 0 {
		fish = 0
	}
	var minDepth, maxDepth float64
	for i, layer := range s.water {
		if err := ctx.Err(); err != nil {
			return Range{}, err
		}
		length := lengths[i]
		if !nonnegative(length.Min) || !nonnegative(length.Max) || length.Min > length.Max {
			return Range{}, ErrUnproven
		}
		if length.Max == 0 {
			continue
		}
		if layer.Extinction > 0 && length.Min > 0 {
			minDepth = down(minDepth + down(layer.Extinction*length.Min))
		}
		if layer.Extinction > 0 || fish > 0 {
			maxDepth = up(maxDepth + up(up(layer.Extinction+fish)*length.Max))
		}
	}
	return Range{expBelow(maxDepth), expAbove(minDepth)}, nil
}

// pristine checks that the frame still uses the school’s unmodified procedural state.
func (s *School) pristine(frame *Frame) bool {
	if frame == nil || frame.school != s || frame.vault == nil {
		return false
	}
	overlay, err := frame.vault.HasOverlay()
	return err == nil && !overlay
}

// down rounds a nonzero bound toward negative infinity and preserves exact zero.
func down(x float64) float64 {
	if x == 0 {
		return 0
	}
	return math.Nextafter(x, math.Inf(-1))
}

// up rounds a bound toward positive infinity.
func up(x float64) float64 {
	return math.Nextafter(x, math.Inf(1))
}

// For finite x, (1-x/n)^n <= exp(-x) <= (1+x/n)^-n when 0 <= x <= n.
// Power-of-two n permits interval calculation by repeated squaring using
// IEEE-754 arithmetic. The n-step enclosure is used instead of assuming
// a particular libm accuracy.
const expSteps = 14

// expBelow computes a lower bound on exp(-x), preserving its exact value at zero.
func expBelow(x float64) float64 {
	if x == 0 {
		return 1
	}
	if x >= 1<<expSteps {
		return 0
	}
	factor := down(1 - up(math.Ldexp(x, -expSteps)))
	for i := 0; i < expSteps; i++ {
		factor = down(factor * factor)
	}
	return factor
}

// expAbove computes an upper bound on exp(-x), preserving its exact value at zero.
func expAbove(x float64) float64 {
	if x == 0 {
		return 1
	}
	factor := up(1 / down(1+down(math.Ldexp(x, -expSteps))))
	for i := 0; i < expSteps && factor < 1; i++ {
		factor = up(factor * factor)
	}
	return min(factor, 1)
}
