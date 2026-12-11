package hand

import (
	"context"
	"fmt"
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/janearc/libtheme-css/spaces/ok"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/render/painting"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// The planner works in image space first: it reads the reference at a
// coarse scale before it reads it at a fine one. A blurred reference is
// that coarse reading.
//
// The kernel is a Gaussian with sigma half the radius, cut off at the
// radius, so a blur reaches r pixels each way and weights the centre most.
// Each tap is tested against the centre with render/painting's rule for
// one thing, so the average never crosses a silhouette.
//
// That test depends on the centre, so the blur is not separable: the cost
// is a tap for each pixel in a disc, about pi r^2 a pixel, not 2(2r+1).
// Rows are spread over the processors.

// maxPixels is the largest picture a blur takes, as render/painting's
// own limit on a reference, a little over a million pixels.
const maxPixels = 1 << 20

// maxBlurRadius is the largest radius a blur takes, in reference pixels.
// It bounds the kernel, which is a square of side 2r+1 numbers.
const maxBlurRadius = 256

// sigmaShare is the Gaussian's sigma as a share of the blur radius, so
// that the cut-off at the radius is two sigma, where the weight is 14%.
const sigmaShare = 0.5

// blurred is a reference whose radiance and reflectance are averaged
// over a radius, across samples of the same thing only. It is itself a
// painting.Reference, so Analyze reads a layer's flow at its own scale.
//
// At gives the centre's Hit unchanged, with Radiance the average of
// radiance and Reflectance the average of reflectance, each kept apart:
// Analyze's flow sees the blurred light, and the planner's error sees
// the blurred reflectance.
//
// A sample that lacks a channel, by its Hit's Available, is left out of
// that channel's average.
type blurred struct {
	ref         painting.Reference
	size        image.Point
	radius      float64
	found       []bool
	radiance    []maths.Light
	reflectance []maths.Light
	lab         []ok.OKLab
}

// kernel is the weights of a blur: a square of side 2*reach+1, zero
// outside the disc of the radius.
type kernel struct {
	reach  int
	side   int
	weight []float64
}

// source is a snapshot of a reference, taken once so the blur reads
// slices and not the interface at each tap.
type source struct {
	size    image.Point
	samples []trace.ReferenceSample
	found   []bool
}

// blur averages a reference over a radius in reference pixels. It refuses
// a nil reference, a radius that is negative, not finite or past
// maxBlurRadius, and a picture that is empty or past maxPixels. It stops
// at once, between rows, when the context ends.
func blur(ctx context.Context, ref painting.Reference,
	radius float64) (*blurred, error) {
	if ref == nil || !(radius >= 0) || radius > maxBlurRadius {
		return nil, fmt.Errorf("hand: blur needs a reference and a radius "+
			"from 0 to %d, got %v", maxBlurRadius, radius)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	size := ref.Size()
	if size.X < 1 || size.Y < 1 || size.X > maxPixels/size.Y {
		return nil, fmt.Errorf("hand: blur of a picture of size %v", size)
	}
	snap, err := snapshot(ctx, ref, size)
	if err != nil {
		return nil, err
	}
	return average(ctx, snap, ref, radius)
}

// snapshot reads every sample of a reference, checking the context at
// each row.
func snapshot(ctx context.Context, ref painting.Reference,
	size image.Point) (*source, error) {
	count := size.X * size.Y
	snap := &source{size: size, found: make([]bool, count),
		samples: make([]trace.ReferenceSample, count)}
	for y := range size.Y {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := range size.X {
			i := y*size.X + x
			snap.samples[i], snap.found[i] = ref.At(x, y)
		}
	}
	return snap, nil
}

// average builds the blurred reference from a snapshot, checking the
// context at each row.
func average(ctx context.Context, snap *source, ref painting.Reference,
	radius float64) (*blurred, error) {
	count := snap.size.X * snap.size.Y
	out := &blurred{ref: ref, size: snap.size, radius: radius,
		found: snap.found, radiance: make([]maths.Light, count),
		reflectance: make([]maths.Light, count), lab: make([]ok.OKLab, count)}
	weights := newKernel(radius)
	workers := min(runtime.GOMAXPROCS(0), snap.size.Y)
	failures := make([]error, workers)
	var next atomic.Int64
	var group sync.WaitGroup
	for worker := range workers {
		group.Go(func() {
			for y := int(next.Add(1)) - 1; y < snap.size.Y; y = int(next.Add(1)) - 1 {
				if failures[worker] = ctx.Err(); failures[worker] != nil {
					return
				}
				out.row(snap, weights, y)
			}
		})
	}
	group.Wait()
	for _, err := range failures {
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// row averages one row of a snapshot into the blurred reference. Rows
// write apart from each other, so any number may run at once.
func (b *blurred) row(snap *source, weights kernel, y int) {
	for x := range snap.size.X {
		i := y*snap.size.X + x
		if !snap.found[i] {
			continue
		}
		b.radiance[i], b.reflectance[i] = snap.mean(weights, x, y)
		b.lab[i] = pigment.Lab(b.reflectance[i])
	}
}

// newKernel makes the weights for a radius. A radius of zero is the
// identity.
func newKernel(radius float64) kernel {
	reach := int(math.Ceil(radius))
	side := 2*reach + 1
	k := kernel{reach: reach, side: side, weight: make([]float64, side*side)}
	sigma := sigmaShare * radius
	for dy := -reach; dy <= reach; dy++ {
		for dx := -reach; dx <= reach; dx++ {
			distance := float64(dx*dx + dy*dy)
			switch {
			case distance > radius*radius:
			case sigma == 0:
				k.weight[(dy+reach)*side+dx+reach] = 1
			default:
				k.weight[(dy+reach)*side+dx+reach] =
					math.Exp(-distance / (2 * sigma * sigma))
			}
		}
	}
	return k
}

// mean is the weighted average of radiance and of reflectance around
// (x, y), over the taps that are on the same thing as the centre and have
// the channel. A channel no tap has is zero.
func (s *source) mean(k kernel, x, y int) (maths.Light, maths.Light) {
	i := y*s.size.X + x
	centre := &s.samples[i].Hit
	sum := accumulator{centre: &s.samples[i]}
	for dy := max(-k.reach, -y); dy <= min(k.reach, s.size.Y-1-y); dy++ {
		for dx := max(-k.reach, -x); dx <= min(k.reach, s.size.X-1-x); dx++ {
			w := k.weight[(dy+k.reach)*k.side+dx+k.reach]
			j := i + dy*s.size.X + dx
			if w == 0 || !s.found[j] {
				continue
			}
			if j == i || painting.Compatible(centre, &s.samples[j].Hit) {
				sum.add(&s.samples[j], w)
			}
		}
	}
	return sum.result()
}

// accumulator is the running weighted sums of a mean, one for each
// channel, with the weight each channel has gathered. The sums are of
// each tap's difference from the centre, so a flat area averages to its
// own value exactly: an average of equal lights that differs in the last
// bit would give a flat area a flow, because coherence ignores scale.
type accumulator struct {
	centre                    *trace.ReferenceSample
	light, colour             maths.Light
	lightWeight, colourWeight float64
}

// add takes a sample into the sums at a weight, for each channel the
// sample has.
func (a *accumulator) add(sample *trace.ReferenceSample, weight float64) {
	if sample.Hit.Available&trace.PaintRadiance != 0 {
		offset := sample.Radiance.Add(a.centre.Radiance.Scale(-1))
		a.light = a.light.Add(offset.Scale(weight))
		a.lightWeight += weight
	}
	if sample.Hit.Available&trace.PaintReflectance != 0 {
		offset := sample.Reflectance.Add(a.centre.Reflectance.Scale(-1))
		a.colour = a.colour.Add(offset.Scale(weight))
		a.colourWeight += weight
	}
}

// result is the radiance and the reflectance: the centre's value plus
// the weighted mean of the differences. A channel no tap has is zero.
func (a *accumulator) result() (maths.Light, maths.Light) {
	return shifted(a.centre.Radiance, a.light, a.lightWeight),
		shifted(a.centre.Reflectance, a.colour, a.colourWeight)
}

// shifted is a base plus a weighted sum over its weight, or zero when the
// weight is zero.
func shifted(base, sum maths.Light, weight float64) maths.Light {
	if weight == 0 {
		return maths.Light{}
	}
	return base.Add(sum.Scale(1 / weight))
}

// Size is the size of the source reference.
func (b *blurred) Size() image.Point { return b.size }

// At is the centre's Hit unchanged, with the averaged radiance and
// reflectance. It is false where the source has no sample.
func (b *blurred) At(x, y int) (trace.ReferenceSample, bool) {
	if !image.Pt(x, y).In(image.Rectangle{Max: b.size}) {
		return trace.ReferenceSample{}, false
	}
	i := y*b.size.X + x
	if !b.found[i] {
		return trace.ReferenceSample{}, false
	}
	centre, _ := b.ref.At(x, y)
	centre.Radiance, centre.Reflectance = b.radiance[i], b.reflectance[i]
	return centre, true
}

// colour is the blurred reflectance at (x, y) in OKLab, with the hit
// there. It is false off the picture, where the source has no sample and
// where the sample has no reflectance.
func (b *blurred) colour(x, y int) (trace.SurfaceSample, ok.OKLab, bool) {
	sample, found := b.At(x, y)
	if !found || sample.Hit.Available&trace.PaintReflectance == 0 {
		return trace.SurfaceSample{}, ok.OKLab{}, false
	}
	return sample.Hit, b.lab[y*b.size.X+x], true
}
