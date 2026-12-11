package hand

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/internal/pigment"
)

// A medium is a hand that paints with planned strokes. When a render
// prepares it, it asks for the visible reference, plans strokes from it
// by Hertzmann's layered planner, lifts them onto the surfaces they
// were planned on, and indexes them by surface. Every hit then asks the
// index which strokes cover its point, and the strokes lay a film
// through the medium's brush and composer.
//
// Watercolor is the one medium built: a brush of seven controls, and a
// glaze that lets overlapping strokes darken one another.
//
// The plan's settings are not profile keys in this step. They are the
// constants below, chosen once for the soft wash of the seawall study,
// and a later step may open them.

const (
	// kindWatercolor is the kind of the watercolor hand.
	kindWatercolor = "watercolor"

	// watercolorPalette is the chart watercolor uses when none is named.
	watercolorPalette = "wn-professional-water-colour"

	// highestControl is the top of every control but intensity.
	highestControl = 1.0
	// highestIntensity is the top of intensity. The study's firm edge
	// uses 1.22, so the range goes to 2 and leaves room above it.
	highestIntensity = 2.0

	// longestSide is the most pixels the reference has on its long side.
	// The planner works in reference pixels, and the blur is linear in
	// them, so a larger picture costs more than it paints better.
	longestSide = 640

	// facingLimit is the cosine below which a stroke does not paint a
	// face: sixty degrees from the way its seed looked. A stroke across
	// a sphere then stops short of the turn, where its flat path would
	// no longer lie along the paint.
	facingLimit = 0.5

	// washThreshold is the OKLab distance from the target under which a
	// place is left alone. It is a few just-noticeable steps, so only
	// colour a viewer could tell apart is painted again.
	washThreshold = 0.05
	// washMinLength and washMaxLength bound a stroke's samples. One
	// sample is a dab, which a flat area needs: nothing flows there, and
	// without dabs it would stay bare paper.
	washMinLength = 1
	washMaxLength = 32
	// washCurvature is how far each step bends toward the flow. Hertzmann
	// filters at this strength to keep a stroke from jittering.
	washCurvature = 0.8
	// washCoherence is the flow coherence under which there is no flow.
	washCoherence = 0.2
	// washGradient is the luminance gradient under which there is no
	// flow, so a flat sky is not combed.
	washGradient = 0.01
	// washGrid is the seed spacing as a share of the layer's radius.
	washGrid = 1.0
	// washBudget is the most strokes of a plan. It is far above what a
	// reference of longestSide asks for, and is a guard and not a limit.
	washBudget = 200000
	// washSeed is the plan's seed. The strokes are the same in every
	// render of the same reference, so frames agree.
	washSeed uint64 = 0x5a17c0de
)

// washRadii are the layers' radii in reference pixels, coarse to fine:
// broad washes first and small ones over them, as the study lays them.
var washRadii = []float64{16, 8, 4}

// watercolorDefaults are the profile keys of watercolor and their
// defaults, which are the soft wash of the seawall study. Tooth is one,
// the paper's full grain, which the study's curves are written for.
var watercolorDefaults = map[string]float64{
	"hardness":  0.17,
	"splay":     0.68,
	"density":   0.55,
	"intensity": 0.91,
	"rim":       0.23,
	"tooth":     1,
	"wobble":    0.20,
	"cover":     1,
}

// medium is a hand that lays planned strokes with one medium. The name
// "painting" is the imported render/painting, so it is not used.
type medium struct {
	palette   *pigment.Palette
	plan      plan
	brush     brush
	compose   composer
	facing    float64
	cover     float64
	intensity float64
	longest   int // the reference's long side, in pixels
	// families is how many hue families a gamut chosen for the picture
	// has; nought paints with the palette's nearest pigment, as
	// watercolor does
	families int
	// ground is laid under everything the hand paints, when it is set
	ground *maths.Light
	// impasto sets each stroke's relief by its paint's lightness, when
	// families is set (oil); watercolor leaves relief at one
	impasto float64
	// shaped works out each stroke's thrust shape, for a brush that lays
	// splabs along it (oil)
	shaped bool
	// separation is the least hue, in degrees, between a gamut's families,
	// and broken how far each stroke's paint steps from its neighbours'
	// (doc/painting-review/glossary.md); both oil's
	separation, broken float64
	// stratification is how far a stratified gamut pulls the picture's
	// chroma apart about its middle, from -1 to 1 (oil's)
	stratification float64
	stratified     bool
}

// newWatercolor makes the watercolor hand from a palette name, empty for
// the medium's own chart, and a profile over watercolorDefaults. It
// refuses an unknown palette, an unknown key, and a value outside its
// range, naming the key.
func newWatercolor(name string, profile map[string]float64) (*medium, error) {
	if name == "" {
		name = watercolorPalette
	}
	palette, err := pigment.Lookup(name)
	if err != nil {
		return nil, fmt.Errorf("hand: unknown palette %q", name)
	}
	values, err := readProfile(profile, watercolorDefaults)
	if err != nil {
		return nil, err
	}
	if err := checkControls(values); err != nil {
		return nil, err
	}
	return &medium{
		palette: palette,
		plan:    watercolorPlan(),
		brush: watercolorBrush(values["hardness"], values["splay"],
			values["density"], values["rim"], values["tooth"],
			values["wobble"]),
		compose:   glaze,
		facing:    facingLimit,
		cover:     values["cover"],
		intensity: values["intensity"],
		longest:   longestSide,
	}, nil
}

// checkControls refuses a control outside its range, naming the key:
// zero to one, and for intensity zero to two. The values are finite.
func checkControls(values map[string]float64) error {
	for key, value := range values {
		high := highestControl
		if key == "intensity" {
			high = highestIntensity
		}
		if value < 0 || value > high {
			return fmt.Errorf("hand: %s %v must be from 0 to %v", key, value,
				high)
		}
	}
	return nil
}

// watercolorPlan is the plan watercolor draws its strokes with.
func watercolorPlan() plan {
	return plan{radii: washRadii, threshold: washThreshold,
		minLength: washMinLength, maxLength: washMaxLength,
		curvature: washCurvature, coherence: washCoherence,
		gradient: washGradient, grid: washGrid, budget: washBudget,
		seed: washSeed}
}

// KeyedBySurface says the medium keeps its strokes by SurfaceID, which
// holds only within one staged world. The paint refuses a moment portal
// beside such a hand, since another moment is another staged world.
func (h *medium) KeyedBySurface() bool { return true }

// Capture asks for the visible reference with radiance, reflectance,
// anchors and outward normals, at most longest pixels on its long side.
func (h *medium) Capture(view trace.PaintView) (trace.CaptureSpec, error) {
	return trace.CaptureSpec{
		Size: fitted(view.Size(), h.longest),
		Visible: &trace.LayerSpec{Channels: trace.PaintRadiance |
			trace.PaintReflectance | trace.PaintAnchor |
			trace.PaintOutwardNormal},
	}, nil
}

// fitted is a size scaled down, keeping its shape, until its long side is
// no more than longest. A smaller size is left as it is.
func fitted(size image.Point, longest int) image.Point {
	extent := max(size.X, size.Y)
	if extent <= longest {
		return size
	}
	scale := float64(longest) / float64(extent)
	return image.Pt(max(1, int(math.Round(float64(size.X)*scale))),
		max(1, int(math.Round(float64(size.Y)*scale))))
}

// PrepareHand plans the strokes from the visible reference, seen from
// the view's eye, strengthens each stroke's layer by intensity, and
// builds the index the sampler reads. Its overflow joins the process's
// one slayer_paint_overflow_total, registered the first time a hand is
// prepared.
//
// It refuses a missing reference and a view with no eye, and stops when
// the context ends. The index is only read after it is built, so workers
// may share it.
func (h *medium) PrepareHand(
	ctx context.Context, input trace.PaintInput,
) (trace.HandSampler, error) {
	reference := input.Refs.Visible
	if reference == nil {
		return nil, errors.New("hand: watercolor needs a visible reference")
	}
	eye, found := input.View.RayAt(trace.UV{U: middleOfView, V: middleOfView})
	if !found {
		return nil, errors.New("hand: the view has no eye")
	}
	paints, err := h.paintsFor(reference)
	if err != nil {
		return nil, err
	}
	strokes, _, err := h.plan.strokes(ctx, reference, eye.At,
		input.View.PixelAngle(reference.Size()), paints)
	if err != nil {
		return nil, err
	}
	if name := os.Getenv(planVariable); name != "" {
		if err := planTo(name, reference.Size(), strokes); err != nil {
			return nil, err
		}
	}
	for i := range strokes {
		strokes[i].paint = strokes[i].paint.intensified(h.intensity)
		if h.families > 0 {
			strokes[i].relief = standing(strokes[i].paint.reflectance, h.impasto)
		}
		if h.shaped {
			strokes[i].shape = shapeOf(strokes[i].path, strokes[i].facing,
				strokes[i].radius, strokes[i].seed)
		}
	}
	index, err := newStrokeIndex(strokes, h.brush, h.compose, h.facing,
		h.cover)
	if err != nil {
		return nil, err
	}
	observeOverflow()
	if h.ground != nil {
		return onGround(*h.ground, index.deposit), nil
	}
	return index.deposit, nil
}

// paintsFor is the mixer a plan over a reference lays its strokes with:
// the palette's nearest pigment, or, for a medium with families, a gamut of
// that many chosen from the reference's own colours.
func (h *medium) paintsFor(reference *trace.Reference) (mixer, error) {
	if h.families == 0 {
		return nearestOf{h.palette}, nil
	}
	gamut, err := h.palette.GamutOf(reflectancesOf(reference), h.families, h.separation)
	if err != nil {
		return nil, err
	}
	if h.stratified {
		if err := gamut.Stratify(h.stratification); err != nil {
			return nil, err
		}
	}
	return gamutPaints{gamut: gamut, broken: h.broken}, nil
}

// middleOfView is the middle of the picture, from zero to one across it.
const middleOfView = 0.5
