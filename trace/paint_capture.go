package trace

import (
	"context"
	"fmt"
	"image"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

type RegionID uint32

type SurfaceID uint64

type PaintChannels uint32

const (
	PaintRadiance PaintChannels = 1 << iota
	PaintOutwardNormal
	PaintAnchor
	PaintRadialCurvature
	// PaintReflectance asks for the surface's colour as shading sees it,
	// before any light, hand or lamp: ReferenceSample.Reflectance.
	PaintReflectance
)

type CaptureSpec struct {
	Size    image.Point
	Visible *LayerSpec
	Distant *DistantSpec
}

type LayerSpec struct {
	Channels PaintChannels
}

type DistantSpec struct {
	LayerSpec
	Start    float64
	Surfaces []SurfaceID
}

type HitKind uint8

const (
	HitMissing HitKind = iota
	HitSky
	HitSurface
)

type AnchorKind uint8

const (
	AnchorNone AnchorKind = iota
	AnchorSurfaceUV
	AnchorObjectPoint
	AnchorSkyDirection
)

type Anchor struct {
	Kind      AnchorKind
	SurfaceID SurfaceID
	Local     maths.Vec
	UV        UV
}

type RadialCurvature struct{ Value, Derivative float64 }

type SurfaceSample struct {
	Radial        RadialCurvature
	LocalNormal   maths.Vec
	Space         maths.Subspace
	Kind          HitKind
	Region        RegionID
	Surface       SurfaceID
	Depth         float64
	Point         maths.Vec
	Available     PaintChannels
	OutwardNormal maths.Vec
	Anchor        Anchor
}

type ReferenceSample struct {
	Hit      SurfaceSample
	Radiance maths.Light
	// Reflectance is what the surface is here, the colour a hand's query
	// carries. It is set only where Hit.Available has PaintReflectance.
	Reflectance maths.Light
}

type Reference struct {
	size image.Point
	pix  []ReferenceSample
	// limited is how many times a distant search gave up a shape at
	// distantSteps; zero for any other layer.
	limited int
}

// Size is the width and height of the reference in samples.
func (ref *Reference) Size() image.Point { return ref.size }

// At is the sample at a column and row, and whether that place is inside.
func (ref *Reference) At(x, y int) (ReferenceSample, bool) {
	if !image.Pt(x, y).In(image.Rectangle{Max: ref.size}) {
		return ReferenceSample{}, false
	}
	pixel := ref.pix[y*ref.size.X+x]
	return pixel, pixel.Hit.Kind != HitMissing
}

type PaintReferences struct {
	Visible *Reference
	Distant *Reference
}

type PaintInput struct {
	View PaintView
	Refs PaintReferences
}

type paintIDs map[*thing.Thing]SurfaceID

// paintSurfaceIDs numbers the things of a staged scene by staging order.
func paintSurfaceIDs(scene *staged) paintIDs {
	ids := make(paintIDs, len(scene.crowd.things))
	for index, placed := range scene.crowd.things {
		ids[placed.thing] = SurfaceID(index + 1)
	}
	return ids
}

// validate refuses a capture spec with unknown channels or a bad size.
func (spec CaptureSpec) validate() error {
	const channels = allPaintChannels
	layers := 0
	if spec.Visible != nil {
		layers++
		if spec.Visible.Channels & ^channels != 0 {
			return fmt.Errorf("trace: unsupported visible paint channels")
		}
	}
	if spec.Distant != nil {
		layers++
		if spec.Distant.Channels & ^channels != 0 || !finite(spec.Distant.Start) || spec.Distant.Start < 0 {
			return fmt.Errorf("trace: invalid distant paint capture")
		}
	}
	if layers > 0 && (spec.Size.X < 1 || spec.Size.Y < 1 ||
		spec.Size.X > maxReferenceSamples/layers/spec.Size.Y) {
		return fmt.Errorf("trace: invalid paint reference size %v for %d layers", spec.Size, layers)
	}
	return nil
}

// missingSample is the surface sample of a texel that has no data: kind
// missing and region zero, with nothing available. A reference reads it
// as absent, and a consumer falls back to the traced light there.
func missingSample() SurfaceSample {
	return SurfaceSample{Kind: HitMissing, Region: 0}
}

// paintSurface is the surface sample of a ray's hit, or of the sky if it
// found nothing, with the channels asked for filled in.
func paintSurface(ray maths.Ray, met hit, found bool, ids paintIDs, channels PaintChannels) SurfaceSample {
	if !found {
		sky := SurfaceSample{Kind: HitSky, Region: 1, Depth: math.Inf(1)}
		if channels&PaintAnchor != 0 {
			sky.Anchor = Anchor{Kind: AnchorSkyDirection, Local: ray.Dir}
			sky.Available |= PaintAnchor
		}
		return sky
	}
	point := ray.Point(met.dist)
	id := ids[met.thing.thing]
	surface := SurfaceSample{Kind: HitSurface, Surface: id, Space: met.thing.at, Region: RegionID(id + 1), Point: point, Depth: met.dist}
	if channels&PaintOutwardNormal != 0 {
		surface.OutwardNormal = met.paintNormal(point)
		if surface.OutwardNormal != (maths.Vec{}) {
			surface.LocalNormal = met.thing.at.Orientation.In(surface.OutwardNormal)
			surface.Available |= PaintOutwardNormal
		}
	}
	if channels&PaintAnchor != 0 {
		surface.Anchor = Anchor{Kind: AnchorObjectPoint, SurfaceID: id, Local: met.paintPoint(met.thing.at.In(point))}
		surface.Available |= PaintAnchor
	}
	met.paintCurvature(&surface, ray, channels)
	return surface
}

// paintNormal is the unflipped outward normal of the hit at a world point.
func (met hit) paintNormal(point maths.Vec) maths.Vec {
	placed := met.thing
	if met.on.meshed {
		_, flat := met.sides(placed.thing.Shape.(*mesh.Mesh))
		return flat
	}
	if met.on.grouped {
		return placed.at.Orientation.Out(met.on.normal).Unit()
	}
	local := placed.at.In(point)
	return placed.at.Orientation.Out(shape.GeometricNormal(placed.solid(), local)).Unit()
}

// capturePaint captures the layers of a spec over a view.
func capturePaint(ctx context.Context, scene *staged, seen view, camera PaintView,
	spec CaptureSpec, ids paintIDs) (PaintReferences, error) {
	var refs PaintReferences
	var err error
	if spec.Visible != nil {
		refs.Visible, err = capturePaintLayer(ctx, scene, seen, camera, spec.Size,
			ids, *spec.Visible, func(ray maths.Ray) (hit, bool, bool) {
				met, found := scene.crowd.first(ray, 0)
				return met, found, false
			})
		if err != nil {
			return PaintReferences{}, err
		}
	}
	if spec.Distant != nil {
		take, limited, selectErr := distantPaintHits(scene, *spec.Distant, ids, spec.Size)
		if selectErr != nil {
			return PaintReferences{}, selectErr
		}
		refs.Distant, err = capturePaintLayer(ctx, scene, seen, camera, spec.Size,
			ids, spec.Distant.LayerSpec, take)
		if refs.Distant != nil {
			refs.Distant.limited = *limited
		}
	}
	return refs, err
}

// capturePaintLayer captures one layer of a spec over a view. The take
// gives a ray's hit, whether it found one, and whether the search gave
// up so the ray's answer is unknown. A texel whose ray cannot be formed
// is missing too. A cancelled capture returns no reference at all, so
// no half filled texel is ever seen.
func capturePaintLayer(ctx context.Context, scene *staged, seen view,
	camera PaintView, size image.Point, ids paintIDs, layer LayerSpec,
	take func(maths.Ray) (hit, bool, bool)) (*Reference, error) {
	ref := &Reference{size: size, pix: make([]ReferenceSample, size.X*size.Y)}
	wide := seen.wide() * float64(seen.width) / float64(size.X)
	for y := range size.Y {
		for x := range size.X {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			ray, formed := camera.RayAt(UV{U: (float64(x) + 0.5) / float64(size.X),
				V: (float64(y) + 0.5) / float64(size.Y)})
			if !formed {
				ref.pix[y*size.X+x] = ReferenceSample{Hit: missingSample()}
				continue
			}
			met, found, unknown := take(ray)
			if unknown {
				ref.pix[y*size.X+x] = ReferenceSample{Hit: missingSample()}
				continue
			}
			pixel := ReferenceSample{Hit: paintSurface(ray, met, found, ids, layer.Channels)}
			asked := look{ray: ray, pixel: wide, grain: wide, part: 0, parts: 1,
				inside: seen.inside, holding: seen.holding}
			if layer.Channels&PaintRadiance != 0 {
				drawn, _ := surfaceHit(scene, asked, met, found)
				pixel.Radiance = drawn.Light()
				pixel.Hit.Available |= PaintRadiance
			}
			if layer.Channels&PaintReflectance != 0 && found {
				pixel.Reflectance = capturedColour(asked, met)
				pixel.Hit.Available |= PaintReflectance
			}
			ref.pix[y*size.X+x] = pixel
		}
	}
	return ref, scene.refusal()
}

// capturedColour is the colour shading would use at a hit seen by a
// look, which is what a hand's query carries as Reflectance. It takes the
// same groundOf as surfaceReady and calls the same surfaceColour. Fibre, which shading draws apart, gives the
// material's colour, as the stack's fibre path hands its hands.
func capturedColour(seen look, met hit) maths.Light {
	ground := groundOf(seen, met)
	if ground.material.Fibre != nil {
		return ground.material.Colour
	}
	return surfaceColour(ground.material, met.thing.paint, ground.chart,
		ground.point, ground.faced, seen.ray, ground.footprint)
}

// distantPaintHits is the search of the distant capture: for a ray, the
// first front face entry at or beyond Start among the selected opaque
// surfaces. The count it gives back is how many times a shape ran out
// of distantSteps without settling, and is read once the capture is done.
// A ray with no entry found, on which a shape gave up, is unknown: its
// third answer is true, since the sky was not seen either.
func distantPaintHits(scene *staged, spec DistantSpec, ids paintIDs,
	size image.Point) (func(maths.Ray) (hit, bool, bool), *int, error) {
	const maxCandidateVisits = 1 << 25
	limited := new(int)
	selected := make(map[SurfaceID]bool, len(spec.Surfaces))
	for _, id := range spec.Surfaces {
		if id == 0 || uint64(id) > uint64(len(scene.crowd.things)) {
			return nil, nil, fmt.Errorf("trace: unknown distant paint surface %d", id)
		}
		selected[id] = true
	}
	var candidates []placedThing
	for _, placed := range scene.crowd.things {
		material := placed.thing.Material
		if placed.thing.Clear() || paned(&placed) ||
			material != nil && (material.Fibre != nil || material.Through > 0) {
			continue
		}
		if len(selected) == 0 || selected[ids[placed.thing]] {
			candidates = append(candidates, placed)
		}
	}
	if len(candidates) > maxCandidateVisits/size.X/size.Y {
		return nil, nil, fmt.Errorf("trace: distant paint capture exceeds %d candidate visits", maxCandidateVisits)
	}
	return func(ray maths.Ray) (hit, bool, bool) {
		best := hit{dist: nowhere}
		unsettled := false
		for _, placed := range candidates {
			met, found, gaveUp := placed.distantEntry(ray, spec.Start, best.dist)
			if gaveUp {
				*limited++
				unsettled = true
			}
			if found {
				best = met
			}
		}
		entered := best.thing.thing != nil
		return best, entered, unsettled && !entered
	}, limited, nil
}

// distantSteps is the most hits of one shape that the distant capture
// follows along one ray looking for an entry. Picked: a torus or a
// folded wall is crossed a handful of times, and a mesh that folds more
// than this many times along one ray is given up on, not followed.
const distantSteps = 16

// distantEntry is the first front face entry of a thing at or beyond
// start and nearer than below, which is what the distant capture takes.
// It asks for hit after hit, each a paneStep past the last, so an entry
// before start, or an exit, does not hide a later entry into the same
// solid. An exit is passed over, judged by the geometric normal. The
// last answer is whether it took distantSteps hits without settling.
func (placed placedThing) distantEntry(ray maths.Ray, start,
	below float64) (hit, bool, bool) {
	near := 0.0
	for range distantSteps {
		along, on, met := placed.reach(ray, near, below)
		if !met {
			return hit{}, false, false
		}
		near = along + paneStep
		if along < start {
			continue
		}
		entry := hit{thing: placed, dist: along, on: on}
		if entry.paintNormal(ray.Point(along)).Dot(ray.Dir) <= 0 {
			return entry, true, false
		}
	}
	return hit{}, false, true
}
