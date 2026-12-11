package trace

import (
	"fmt"
	"image"
	"math"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// maxReferenceSamples is the most samples a capture holds between its
// layers: a spec's size is refused past it (CaptureSpec.validate), and so
// is a reference built from outside.
const maxReferenceSamples = 1 << 20

// allPaintChannels is every channel a layer may ask for.
const allPaintChannels = PaintRadiance | PaintOutwardNormal | PaintAnchor |
	PaintRadialCurvature | PaintReflectance

// NewReference is a Reference made by a renderer other than this package's,
// from the samples it found, row by row from the top left. It is the way a
// capture the GPU makes (gpu.CaptureHits) reaches the paint code, which
// reads References and nothing else.
//
// It is refused, by what is wrong, for a size that capture's own spec check
// refuses (below one, or past maxReferenceSamples for one layer), for a
// count of samples that is not the size's, for a count of given-up shapes
// below nought, and for any sample that capture itself would not make:
// see validSample. The samples are copied, so the caller may reuse its own.
func NewReference(size image.Point, samples []ReferenceSample,
	limited int) (*Reference, error) {
	if size.X < 1 || size.Y < 1 || size.X > maxReferenceSamples/size.Y {
		return nil, fmt.Errorf("trace: invalid paint reference size %v", size)
	}
	if len(samples) != size.X*size.Y {
		return nil, fmt.Errorf("trace: a paint reference of %v takes %d "+
			"samples, not %d", size, size.X*size.Y, len(samples))
	}
	if limited < 0 {
		return nil, fmt.Errorf("trace: a paint reference cannot have given up "+
			"%d shapes", limited)
	}
	for index, sample := range samples {
		if err := validSample(sample); err != nil {
			return nil, fmt.Errorf("trace: paint reference sample %d (column %d, row %d): %w",
				index, index%size.X, index/size.X, err)
		}
	}
	return &Reference{size: size, pix: append([]ReferenceSample(nil), samples...),
		limited: limited}, nil
}

// validSample says what is wrong with a sample, or nothing if capture could
// have made it. A texel with no data is exactly missingSample and no light.
// A sky texel is region one, at infinite depth, with at most light and its
// direction; a surface texel is its own number and the region after it, at a
// finite depth and point. A channel the sample does not say is available
// carries nothing, and one it does say carries finite numbers.
func validSample(sample ReferenceSample) error {
	hit := sample.Hit
	if hit.Available&^allPaintChannels != 0 {
		return fmt.Errorf("channels %b that no layer asks for", hit.Available)
	}
	switch hit.Kind {
	case HitMissing:
		if sample != (ReferenceSample{Hit: missingSample()}) {
			return fmt.Errorf("a missing texel that carries something")
		}
		return nil
	case HitSky:
		if hit.Region != 1 || hit.Surface != 0 || !math.IsInf(hit.Depth, 1) {
			return fmt.Errorf("a sky texel that is region %d, surface %d, "+
				"depth %g, not region 1, surface 0, depth +Inf", hit.Region,
				hit.Surface, hit.Depth)
		}
		if hit.Available&^(PaintRadiance|PaintAnchor) != 0 {
			return fmt.Errorf("a sky texel with channels %b past light and direction",
				hit.Available)
		}
		if hit.Available&PaintAnchor != 0 && (hit.Anchor.Kind != AnchorSkyDirection ||
			!finiteVec(hit.Anchor.Local)) {
			return fmt.Errorf("a sky texel whose anchor is not a finite direction")
		}
		if hit.Space != (maths.Subspace{}) || hit.Point != (maths.Vec{}) {
			return fmt.Errorf("a sky texel with a place")
		}
	case HitSurface:
		if hit.Surface == 0 || hit.Region != RegionID(hit.Surface+1) {
			return fmt.Errorf("a surface texel of surface %d in region %d, "+
				"not the region after it", hit.Surface, hit.Region)
		}
		if !finite(hit.Depth) || hit.Depth < 0 || !finiteVec(hit.Point) {
			return fmt.Errorf("a surface texel at depth %g, point %v", hit.Depth, hit.Point)
		}
		if hit.Available&PaintAnchor != 0 &&
			(hit.Anchor.Kind != AnchorObjectPoint && hit.Anchor.Kind != AnchorSurfaceUV ||
				hit.Anchor.SurfaceID != hit.Surface ||
				!finiteVec(hit.Anchor.Local) || !finite(hit.Anchor.UV.U, hit.Anchor.UV.V)) {
			return fmt.Errorf("a surface texel whose anchor is not on surface %d", hit.Surface)
		}
	default:
		return fmt.Errorf("a texel of kind %d", hit.Kind)
	}
	if hit.Available&PaintOutwardNormal != 0 {
		if !finiteVec(hit.OutwardNormal) || hit.OutwardNormal == (maths.Vec{}) ||
			!finiteVec(hit.LocalNormal) {
			return fmt.Errorf("an outward normal that is nought or not finite")
		}
	} else if hit.OutwardNormal != (maths.Vec{}) || hit.LocalNormal != (maths.Vec{}) {
		return fmt.Errorf("a normal on a texel that does not offer one")
	}
	if hit.Available&PaintAnchor == 0 && hit.Anchor != (Anchor{}) {
		return fmt.Errorf("an anchor on a texel that does not offer one")
	}
	if hit.Available&PaintRadialCurvature != 0 {
		if !finite(hit.Radial.Value, hit.Radial.Derivative) {
			return fmt.Errorf("a radial curvature that is not finite")
		}
	} else if hit.Radial != (RadialCurvature{}) {
		return fmt.Errorf("a radial curvature on a texel that does not offer one")
	}
	for _, channel := range []struct {
		bit   PaintChannels
		light maths.Light
		name  string
	}{{PaintRadiance, sample.Radiance, "radiance"},
		{PaintReflectance, sample.Reflectance, "reflectance"}} {
		if hit.Available&channel.bit != 0 {
			if !finite(channel.light.R, channel.light.G, channel.light.B) {
				return fmt.Errorf("%s that is not finite", channel.name)
			}
		} else if channel.light != (maths.Light{}) {
			return fmt.Errorf("%s on a texel that does not offer it", channel.name)
		}
	}
	return nil
}

// finiteVec is whether every part of a vector is a number.
func finiteVec(v maths.Vec) bool { return finite(v.X, v.Y, v.Z) }

// Lens is the pinhole the picture is seen through.
func (view PaintView) Lens() film.Pinhole { return view.lens }

// Eye is where the camera stands and which way it looks.
func (view PaintView) Eye() maths.Subspace { return view.eye }
