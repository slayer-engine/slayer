package trace

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"sync/atomic"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/thing"
)

type PaintPass interface {
	Capture(PaintView) (CaptureSpec, error)
	Prepare(context.Context, PaintInput) (PaintSampler, error)
}

type PaintSampler func(PaintQuery) PaintResult

type Ink struct {
	Premultiplied maths.Light
	Alpha         float64
}

type PaintResult struct {
	Base    Ink
	Flatten float64
	Marks   Ink
}

type PaintQuery struct {
	UV     UV
	Ray    maths.Ray
	Hit    SurfaceSample
	Traced frame.Pixel
}

type PaintRequest struct {
	World        *thing.World
	Eye          maths.Subspace
	Lens         film.Sensor
	At           time.Duration
	Size         image.Point
	Keeping      Keeping
	Region       image.Rectangle
	ExactSamples int
	RaysPerSide  int
	InitialMedia []InitialMedium
}

// RenderPaintPass draws a request with one paint pass and no hands, a
// painting that only recolours the picture. It refuses a nil pass, and
// otherwise returns what RenderPaint does.
func RenderPaintPass(ctx context.Context, req PaintRequest, pass PaintPass) (*frame.Frame, error) {
	if pass == nil {
		return nil, errors.New("trace: a paint pass is required")
	}
	return RenderPaint(ctx, req, Paint{Pass: pass})
}

type UV struct{ U, V float64 }

type PaintView struct {
	lens film.Pinhole
	eye  maths.Subspace
	size image.Point
	at   time.Duration
	half maths.Vec
}

// paintViewOf makes the camera a paint pass is shown from a view. The
// lens must be a pinhole, or absent for the default, and its projection
// must be finite. Anything else is refused.
func paintViewOf(seen view) (PaintView, error) {
	var lens film.Pinhole
	switch chosen := seen.lens.(type) {
	case nil:
	case film.Pinhole:
		lens = chosen
	case *film.Pinhole:
		if chosen == nil {
			return PaintView{}, errors.New("trace: a paint pass needs a defined pinhole")
		}
		lens = *chosen
	default:
		return PaintView{}, errors.New("trace: a paint pass needs a pinhole")
	}
	corner := lens.RayThrough(0, 0, -0.5, -0.5, seen.width, seen.height, maths.Band{}).Dir
	half := maths.V(corner.X/corner.Z, -corner.Y/corner.Z, 0)
	if !finite(half.X, half.Y) || half.X <= 0 || half.Y <= 0 {
		return PaintView{}, errors.New("trace: a paint pass needs a finite pinhole projection")
	}
	return PaintView{lens: lens, eye: seen.eye, size: image.Pt(seen.width, seen.height),
		at: seen.at, half: half}, nil
}

// Size is the width and height of the picture, in pixels.
func (view PaintView) Size() image.Point { return view.size }

// Moment is the time of the frame, as an offset on the scene's clock.
func (view PaintView) Moment() time.Duration { return view.at }

// RayAt is the ray the camera sends through a point of the picture, with
// each coordinate from zero to one across the picture. It returns false
// for a point outside the picture or one that is not finite.
func (view PaintView) RayAt(uv UV) (maths.Ray, bool) {
	if view.size.X <= 0 || !finite(uv.U, uv.V) || uv.U < 0 || uv.U > 1 || uv.V < 0 || uv.V > 1 {
		return maths.Ray{}, false
	}
	return film.LookThrough(view.eye, view.lens, 0, 0,
		uv.U*float64(view.size.X)-0.5, uv.V*float64(view.size.Y)-0.5,
		view.size.X, view.size.Y, maths.Band{}), true
}

// Project is where a point in the world falls on the picture, from zero to
// one across it, the inverse of RayAt. It returns false for a point at or
// behind the camera or one that is not finite. The result may lie outside
// the picture.
func (view PaintView) Project(point maths.Vec) (UV, bool) {
	local := view.eye.Orientation.In(point.Sub(view.eye.Origin))
	if view.size.X <= 0 || local.Z >= 0 || !finite(local.X, local.Y, local.Z) {
		return UV{}, false
	}
	uv := UV{U: 0.5 + local.X/(-2*local.Z*view.half.X),
		V: 0.5 - local.Y/(-2*local.Z*view.half.Y)}
	return uv, finite(uv.U, uv.V)
}

type preparedPaint struct {
	sample   PaintSampler
	hands    []preparedHand
	regions  []LensRegion
	camera   PaintView
	moments  map[time.Duration]WorldID
	ids      paintIDs
	channels PaintChannels
	// fault is the first reason the paint was refused, nil while none was;
	// the render fails with it once its workers stop (staged.refusal).
	fault atomic.Pointer[string]
	// states shares the ray states of this render, one pointer each.
	states stateTable
}

// composite lays a sampler's result over the light a ray traced. The base
// ink replaces the traced light by its flatten weight, then the marks go
// on top. An invalid result, or light that is not finite, marks the render
// invalid and leaves the original light.
func (paint *preparedPaint) composite(result PaintResult, original maths.Light) maths.Light {
	if why := result.fault(); why != "" {
		paint.refuse("a paint sampler gave " + why)
		return original
	}
	if result.Flatten*result.Base.Alpha == 0 && result.Marks.Alpha == 0 {
		return original
	}
	base := original.Scale(1 - result.Flatten*result.Base.Alpha).Add(result.Base.Premultiplied.Scale(result.Flatten))
	light := base.Scale(1 - result.Marks.Alpha).Add(result.Marks.Premultiplied)
	if !finite(light.R, light.G, light.B) || max(light.R, light.G, light.B) > math.MaxFloat32 {
		paint.refuse(fmt.Sprintf("the painted light %v is not finite, or "+
			"past float32", light))
		return original
	}
	return light
}

// refuse marks the paint invalid, keeping the first reason given: the
// render fails with it once its workers stop. A later reason is dropped,
// so the error names what went wrong first.
func (paint *preparedPaint) refuse(why string) {
	paint.fault.CompareAndSwap(nil, &why)
}

// fault says what is wrong with a result, or nothing when it is valid: a
// flatten weight from zero to one, and a base and marks that are both
// valid inks.
func (result PaintResult) fault() string {
	if !validUnit(result.Flatten) {
		return fmt.Sprintf("a flatten weight of %v", result.Flatten)
	}
	if why := result.Base.fault(); why != "" {
		return "a base ink with " + why
	}
	if why := result.Marks.fault(); why != "" {
		return "marks with " + why
	}
	return ""
}

// validUnit reports whether a value lies from zero to one. NaN does not.
func validUnit(value float64) bool { return value >= 0 && value <= 1 }

// valid reports whether an ink has an alpha from zero to one and light
// that is finite and not negative, with no light at all when alpha is
// zero, so premultiplied light never outweighs its alpha.
func (ink Ink) valid() bool { return ink.fault() == "" }

// fault says what is wrong with an ink, or nothing when it is valid.
func (ink Ink) fault() string {
	light := ink.Premultiplied
	switch {
	case !validUnit(ink.Alpha):
		return fmt.Sprintf("an alpha of %v", ink.Alpha)
	case !nonnegativeLight(light):
		return fmt.Sprintf("light %v, not finite and not negative", light)
	case ink.Alpha == 0 && light != (maths.Light{}):
		return fmt.Sprintf("light %v at no alpha", light)
	}
	return ""
}

// errInvalidPaint is the error a render whose paint was refused fails
// with, the first reason after it.
var errInvalidPaint = errors.New("trace: paint sampler returned invalid ink or flatten weight")
