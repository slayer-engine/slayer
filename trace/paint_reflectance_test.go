package trace

import (
	"context"
	"image"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// reflectProbe is a hand that captures what it is told to and keeps the
// reference it is given and the last query it is asked.
type reflectProbe struct {
	spec    CaptureSpec
	mutex   sync.Mutex
	refs    PaintReferences
	query   HandQuery
	queried bool
}

// Capture asks for the probe's spec.
func (probe *reflectProbe) Capture(PaintView) (CaptureSpec, error) {
	return probe.spec, nil
}

// PrepareHand keeps the references and gives a sampler that keeps each
// query and paints nothing.
func (probe *reflectProbe) PrepareHand(_ context.Context,
	input PaintInput) (HandSampler, error) {
	probe.refs = input.Refs
	return func(q HandQuery) Deposit {
		probe.mutex.Lock()
		defer probe.mutex.Unlock()
		probe.query, probe.queried = q, true
		return Deposit{}
	}, nil
}

// reflectSurface is the colour of the plain material the tests use.
var reflectSurface = maths.RGB(0.2, 0.4, 0.6)

// reflectFirst and reflectSecond are the checker's two colours.
var reflectFirst, reflectSecond = maths.RGB(0.7, 0.1, 0.1), maths.RGB(0.1, 0.7, 0.1)

// reflectWorld is a sphere dead ahead of the one pixel view, lit from the
// eye's side by a sun of the given strength, with the given texture.
func reflectWorld(strength float64, paint texture.Texture) *thing.World {
	world := thing.NewWorld()
	world.Lamp(thing.Sun(maths.V(0, 0, 1), maths.Grey(strength)))
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1},
		Motion:   resting(maths.V(0, 0, -3)),
		Material: &thing.Material{Colour: reflectSurface, Texture: paint}})
	return world
}

// reflectDraw renders the one pixel view of a world through a probe with
// the given visible channels, stacked so its query is asked too.
func reflectDraw(t *testing.T, world *thing.World,
	channels PaintChannels) *reflectProbe {
	t.Helper()
	size := image.Pt(1, 1)
	probe := &reflectProbe{spec: CaptureSpec{Size: size,
		Visible: &LayerSpec{Channels: channels}}}
	request := PaintRequest{World: world, Lens: film.Pinhole{}, Size: size,
		RaysPerSide: 1}
	conf := Paint{Hands: []HandSpec{{Name: "probe", Hand: probe}},
		Stack: []HandID{1}}
	if _, err := RenderPaint(t.Context(), request, conf); err != nil {
		t.Fatal(err)
	}
	return probe
}

// reflectTexel is the probe's one visible texel.
func reflectTexel(t *testing.T, probe *reflectProbe) ReferenceSample {
	t.Helper()
	texel, held := probe.refs.Visible.At(0, 0)
	if !held {
		t.Fatal("the visible reference holds nothing at the centre")
	}
	return texel
}

// A capture's reflectance is the material's colour, with the channel
// said in Available.
func TestCapturedReflectanceIsTheMaterialColour(t *testing.T) {
	probe := reflectDraw(t, reflectWorld(1, nil), PaintReflectance)
	texel := reflectTexel(t, probe)
	if texel.Reflectance != reflectSurface {
		t.Fatalf("reflectance %v, want the material's %v", texel.Reflectance, reflectSurface)
	}
	if texel.Hit.Available&PaintReflectance == 0 {
		t.Fatal("a surface hit does not say PaintReflectance is available")
	}
}

// On a textured surface the capture's reflectance is the texture's, not
// the material's own colour.
func TestCapturedReflectanceIsTheTextureOnATexturedSurface(t *testing.T) {
	paint := texture.Checker(100, reflectFirst, reflectSecond)
	probe := reflectDraw(t, reflectWorld(1, paint), PaintReflectance)
	texel := reflectTexel(t, probe)
	if texel.Reflectance != reflectFirst && texel.Reflectance != reflectSecond {
		t.Fatalf("reflectance %v is neither of the texture's colours", texel.Reflectance)
	}
}

// The capture's reflectance is what a hand is asked with at the same
// hit, for a plain material and a textured one.
func TestCapturedReflectanceEqualsTheHandQueryAtTheSameHit(t *testing.T) {
	paint := texture.Checker(100, reflectFirst, reflectSecond)
	for name, world := range map[string]*thing.World{
		"material": reflectWorld(1, nil),
		"texture":  reflectWorld(1, paint)} {
		probe := reflectDraw(t, world, PaintReflectance)
		texel := reflectTexel(t, probe)
		if !probe.queried {
			t.Fatalf("%s: the hand was never asked", name)
		}
		if texel.Reflectance != probe.query.Reflectance {
			t.Errorf("%s: captured %v, the hand was asked with %v", name,
				texel.Reflectance, probe.query.Reflectance)
		}
	}
}

// A texture that paints the width of the pixel it is asked for gives the
// capture and the hand query the same, non-zero, reflectance. This is
// the guard on the footprint capture and shading each take: a checker
// at the drawn scale is the same at any footprint, so it cannot see one
// drift.
//
// The one pixel view is wider than a radian, so the world's own Pixel
// keeps the width asked below one: the hand mixes over a reflectance held
// to one (paint_clamp_test.go), and this is about the footprint, not that.
func TestCapturedReflectanceFollowsTheFootprintShadingAsks(t *testing.T) {
	world := reflectWorld(1, footprint{})
	world.Pixel = .5 // a width below one; chosen
	probe := reflectDraw(t, world, PaintReflectance)
	texel := reflectTexel(t, probe)
	if !probe.queried {
		t.Fatal("the hand was never asked")
	}
	if texel.Reflectance == (maths.Light{}) {
		t.Fatal("the texture was asked for no width at all")
	}
	if texel.Reflectance != probe.query.Reflectance {
		t.Fatalf("captured %v, the hand was asked with %v",
			texel.Reflectance, probe.query.Reflectance)
	}
}

// Sky and missing hits carry no reflectance, and Available says so.
func TestSkyAndMissingHitsCarryNoReflectance(t *testing.T) {
	sky := reflectTexel(t, reflectDraw(t, thing.NewWorld(), PaintReflectance))
	if sky.Hit.Kind != HitSky || sky.Hit.Available&PaintReflectance != 0 ||
		sky.Reflectance != (maths.Light{}) {
		t.Fatalf("sky texel %v reflectance %v, want sky with none", sky.Hit, sky.Reflectance)
	}
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: cubeStack(t, distantSteps), Material: matte})
	texel, held := distantTexelWith(t, world, 1000, PaintReflectance)
	if held || texel.Hit.Kind != HitMissing ||
		texel.Hit.Available&PaintReflectance != 0 || texel.Reflectance != (maths.Light{}) {
		t.Fatalf("missing texel %v reflectance %v, want missing with none",
			texel.Hit, texel.Reflectance)
	}
}

// distantTexelWith is the one texel of a one pixel distant capture with
// the given channels, and whether the reference holds it.
func distantTexelWith(t *testing.T, world *thing.World, start float64,
	channels PaintChannels) (ReferenceSample, bool) {
	t.Helper()
	size := image.Pt(1, 1)
	probe := &reflectProbe{spec: CaptureSpec{Size: size, Distant: &DistantSpec{
		LayerSpec: LayerSpec{Channels: channels}, Start: start}}}
	request := PaintRequest{World: world, Lens: film.Pinhole{}, Size: size,
		RaysPerSide: 1}
	conf := Paint{Hands: []HandSpec{{Name: "probe", Hand: probe}},
		Stack: []HandID{1}}
	if _, err := RenderPaint(t.Context(), request, conf); err != nil {
		t.Fatal(err)
	}
	return probe.refs.Distant.At(0, 0)
}

// Regression: a lamp at 0.3 and a lamp at 300 give the same reflectance
// and different radiance. Reflectance is what the surface is, never what
// the light made of it.
func TestReflectanceIsTheSameUnderAnyLampAndRadianceIsNot(t *testing.T) {
	const dim, bright = 0.3, 300.0 // defined: the two strengths the brief names
	channels := PaintReflectance | PaintRadiance
	low := reflectTexel(t, reflectDraw(t, reflectWorld(dim, nil), channels))
	high := reflectTexel(t, reflectDraw(t, reflectWorld(bright, nil), channels))
	if low.Reflectance != high.Reflectance {
		t.Errorf("reflectance moved with the lamp: %v and %v",
			low.Reflectance, high.Reflectance)
	}
	if low.Reflectance != reflectSurface {
		t.Errorf("reflectance %v, want the material's %v", low.Reflectance, reflectSurface)
	}
	if low.Radiance == high.Radiance {
		t.Errorf("radiance %v did not move with the lamp", low.Radiance)
	}
}

// A capture that does not ask for reflectance is as it was: the texel is
// the same but for the one channel, and carries none.
func TestCaptureWithoutReflectanceIsUnchanged(t *testing.T) {
	paint := texture.Checker(100, reflectFirst, reflectSecond)
	without := reflectTexel(t, reflectDraw(t, reflectWorld(1, paint), PaintRadiance))
	with := reflectTexel(t, reflectDraw(t, reflectWorld(1, paint),
		PaintRadiance|PaintReflectance))
	if without.Reflectance != (maths.Light{}) ||
		without.Hit.Available&PaintReflectance != 0 {
		t.Fatalf("an unasked capture carries reflectance %v, available %b",
			without.Reflectance, without.Hit.Available)
	}
	with.Hit.Available &^= PaintReflectance
	with.Reflectance = maths.Light{}
	if with != without {
		t.Fatalf("asking for reflectance changed the rest of the texel:\n%v\n%v", with, without)
	}
}
