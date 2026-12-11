package hand_test

import (
	"context"
	"image"
	"maps"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

// TestNewAcceptsTheGrid proves the grid binds with no profile, with an
// empty one and with every key at its default.
func TestNewAcceptsTheGrid(t *testing.T) {
	defaults := map[string]float64{"cell": 0.3, "bevel": 0.08, "cover": 1}
	for name, profile := range map[string]map[string]float64{
		"nil": nil, "empty": {}, "defaults": defaults,
	} {
		if _, err := hand.New("grid", "", profile); err != nil {
			t.Errorf("%s profile: %v", name, err)
		}
	}
}

// TestNewRefuses proves the refusals: an unknown kind, each unbuilt kind,
// an unknown palette, an unknown key, and values that are not usable.
func TestNewRefuses(t *testing.T) {
	cases := map[string]struct {
		kind, palette string
		profile       map[string]float64
		message       string
	}{
		"unknown kind":    {"fresco", "", nil, `unknown kind "fresco"`},
		"empty kind":      {"", "", nil, "unknown kind"},
		"unknown palette": {"grid", "no-such", nil, `unknown palette "no-such"`},
		"unknown key":     {"grid", "", map[string]float64{"size": 1}, `"size"`},
		"nan cell":        {"grid", "", map[string]float64{"cell": math.NaN()}, "not finite"},
		"infinite cover":  {"grid", "", map[string]float64{"cover": math.Inf(1)}, "not finite"},
		"negative cell":   {"grid", "", map[string]float64{"cell": -1}, "cell"},
		"zero cell":       {"grid", "", map[string]float64{"cell": 0}, "cell"},
		"bevel of half":   {"grid", "", map[string]float64{"bevel": 0.5}, "bevel"},
		"negative bevel":  {"grid", "", map[string]float64{"bevel": -0.1}, "bevel"},
		"cover over one":  {"grid", "", map[string]float64{"cover": 1.5}, "cover"},
		"cover under":     {"grid", "", map[string]float64{"cover": -0.5}, "cover"},
	}
	for name, c := range cases {
		got, err := hand.New(c.kind, c.palette, c.profile)
		if err == nil || got != nil {
			t.Errorf("%s: want a refusal, got %v, %v", name, got, err)
			continue
		}
		if !strings.Contains(err.Error(), c.message) {
			t.Errorf("%s: %q lacks %q", name, err, c.message)
		}
	}
}

// TestUnbuiltKindsSaySo proves each paint medium is named and refused
// plainly, and is not mistaken for an unknown kind.
func TestUnbuiltKindsSaySo(t *testing.T) {
	for _, kind := range []string{
		"acrylic", "gouache", "aerosol", "ink",
	} {
		_, err := hand.New(kind, "", nil)
		want := kind + " is not built yet"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", kind, err, want)
		}
	}
}

// recorder is a hand that wraps another and keeps the sampler the other
// prepared, and every distinct reflectance the sampler gave a hit on the
// floor, so a test can ask it questions after a render. Workers call the
// sampler together, so the record is held under a lock.
type recorder struct {
	inner   trace.Hand
	sampler trace.HandSampler
	lock    sync.Mutex
	floor   map[maths.Light]bool
}

func (r *recorder) Capture(view trace.PaintView) (trace.CaptureSpec, error) {
	return r.inner.Capture(view)
}

func (r *recorder) PrepareHand(
	ctx context.Context, input trace.PaintInput,
) (trace.HandSampler, error) {
	sampler, err := r.inner.PrepareHand(ctx, input)
	r.sampler = func(query trace.HandQuery) trace.Deposit {
		given := sampler(query)
		if query.Hit.Kind == trace.HitSurface &&
			math.Abs(query.Hit.Point.Y) < floorLevel {
			r.lock.Lock()
			r.floor[given.Reflectance] = true
			r.lock.Unlock()
		}
		return given
	}
	return r.sampler, err
}

// floorGrey is the reflectance of the grey floor of the lighting tests.
const floorGrey = 0.8

// floorLevel is how far from the plane of the floor, in metres, a hit
// still counts as on it.
const floorLevel = 1e-6

// request is a small scene: a coloured ball on a coloured floor under a
// spot, seen from above and in front.
func request() trace.PaintRequest {
	return lit(30, maths.RGB(.2, .6, .3))
}

// lit is the small scene with a floor of a colour under a spot of a
// strength.
func lit(strength float64, colour maths.Light) trace.PaintRequest {
	world := thing.NewWorld()
	floor := &thing.Material{Name: "floor", Colour: colour}
	ball := &thing.Material{Name: "ball", Colour: maths.RGB(.8, .2, .1)}
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: floor})
	world.Add(thing.Thing{
		Shape:    shape.Sphere{Radius: .5},
		Motion:   thing.Still(maths.Subspace{Origin: maths.V(0, .5, 0)}),
		Material: ball,
	})
	from := maths.V(0, 3, 5)
	aim := maths.V(0, 0, 0).Sub(maths.V(-2, 4, 2)).Unit()
	world.Lamp(film.Spot{At: maths.V(-2, 4, 2), Aim: aim,
		Strength: maths.Grey(strength), Cone: .9})
	world.Lamp(film.Flood{Strength: maths.Grey(.05)})
	return trace.PaintRequest{
		World: world,
		Eye: maths.Subspace{Origin: from,
			Orientation: maths.LookAt(from, maths.Vec{})},
		Size:        image.Pt(48, 32),
		RaysPerSide: 1,
	}
}

// paintWith draws the request with one hand on the stack.
func paintWith(t *testing.T, h trace.Hand) *frame.Frame {
	t.Helper()
	return paintRequest(t, request(), h)
}

// paintRequest draws a request with one hand on the stack.
func paintRequest(
	t *testing.T, req trace.PaintRequest, h trace.Hand,
) *frame.Frame {
	t.Helper()
	conf := trace.Paint{
		Hands: []trace.HandSpec{{Name: "grid", Hand: h}},
		Stack: []trace.HandID{1},
	}
	got, err := trace.RenderPaint(t.Context(), req, conf)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// differs reports whether two frames differ at any pixel.
func differs(a, b *frame.Frame) bool {
	for index := range a.Pix {
		if a.Pix[index] != b.Pix[index] {
			return true
		}
	}
	return false
}

// sampler renders once with a recorder and returns the grid's sampler.
func sampler(t *testing.T, profile map[string]float64) trace.HandSampler {
	t.Helper()
	inner, err := hand.New("grid", "", profile)
	if err != nil {
		t.Fatal(err)
	}
	recording := &recorder{inner: inner, floor: map[maths.Light]bool{}}
	paintWith(t, recording)
	if recording.sampler == nil {
		t.Fatal("the render never prepared the hand")
	}
	return recording.sampler
}

// floorReflectance is the reflectance floorHit gives a hit on the floor.
var floorReflectance = maths.RGB(.2, .6, .3)

// floorHit is a hit on the floor at a place, seen from the middle of the
// picture, on a surface of floorReflectance.
func floorHit(x, z float64) trace.HandQuery {
	return trace.HandQuery{
		UV:          trace.UV{U: .5, V: .5},
		Reflectance: floorReflectance,
		Hit: trace.SurfaceSample{
			Kind:          trace.HitSurface,
			Point:         maths.V(x, 0, z),
			OutwardNormal: maths.V(0, 1, 0),
			Available:     trace.PaintOutwardNormal,
		},
	}
}

// inRange reports whether a deposit has finite values within the ranges
// the paint accepts.
func inRange(d trace.Deposit) bool {
	light := d.Reflectance
	values := []float64{light.R, light.G, light.B, d.Cover,
		d.Normal.X, d.Normal.Y, d.Normal.Z}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return min(light.R, light.G, light.B) >= 0 &&
		max(light.R, light.G, light.B) <= 1 && d.Cover >= 0 && d.Cover <= 1
}

// TestSamplerHoldsACellFlat proves two hits in one cell, on a surface of
// one reflectance, get one pigment.
func TestSamplerHoldsACellFlat(t *testing.T) {
	sample := sampler(t, nil)
	one, other := sample(floorHit(.31, .61)), sample(floorHit(.55, .89))
	if one.Cover != 1 || one.Reflectance == (maths.Light{}) {
		t.Fatalf("a hit on the floor left no paint: %+v", one)
	}
	if one.Reflectance != other.Reflectance {
		t.Errorf("one cell, two colours: %v and %v",
			one.Reflectance, other.Reflectance)
	}
}

// TestCellsOfAVaryingSurfaceGetDifferentPigments proves two cells on a
// surface whose reflectance varies across it, dark in one and light in
// the other, get different pigments.
func TestCellsOfAVaryingSurfaceGetDifferentPigments(t *testing.T) {
	sample := sampler(t, nil)
	dark, light := floorHit(.31, .61), floorHit(1.51, .61)
	dark.Reflectance, light.Reflectance = maths.Grey(.05), maths.Grey(.8)
	if sample(dark).Reflectance == sample(light).Reflectance {
		t.Error("a dark cell and a light cell got the same pigment")
	}
}

// floorPigments renders the grey floor under a spot of a strength and
// gives every distinct reflectance the grid deposited on the floor.
func floorPigments(t *testing.T, strength float64) map[maths.Light]bool {
	t.Helper()
	inner, err := hand.New("grid", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	recording := &recorder{inner: inner, floor: map[maths.Light]bool{}}
	paintRequest(t, lit(strength, maths.Grey(floorGrey)), recording)
	return recording.floor
}

// TestPigmentIgnoresHowBrightlyTheSurfaceIsLit proves a surface of one
// reflectance, lit dimly and lit brightly, gets the same pigments, and
// that they are light ones, as a grey of 0.8 is. A pigment chosen from
// the light leaving the surface would follow the lamp.
func TestPigmentIgnoresHowBrightlyTheSurfaceIsLit(t *testing.T) {
	dim, bright := floorPigments(t, .3), floorPigments(t, 300)
	if len(dim) == 0 {
		t.Fatal("no hit on the floor was painted")
	}
	if !maps.Equal(dim, bright) {
		t.Errorf("the pigment follows the lamp: dim %v, bright %v",
			dim, bright)
	}
	for light := range dim {
		if light.G < floorGrey/2 {
			t.Errorf("a grey of %v got a dark pigment %v", floorGrey, light)
		}
	}
}

// TestSamplerLeavesSkyAlone proves a sky hit and a missing hit give the
// zero deposit.
func TestSamplerLeavesSkyAlone(t *testing.T) {
	sample := sampler(t, nil)
	for _, kind := range []trace.HitKind{trace.HitSky, trace.HitMissing} {
		query := floorHit(.4, .7)
		query.Hit.Kind = kind
		if got := sample(query); got != (trace.Deposit{}) {
			t.Errorf("kind %d: want the zero deposit, got %+v", kind, got)
		}
	}
}

// TestSamplerDepositsAreValid proves every deposit over a sweep of the
// floor, with and without bevel, is finite and in range, and that the
// bevel bends the normal near a cell's edge and leaves its middle alone.
func TestSamplerDepositsAreValid(t *testing.T) {
	flat := sampler(t, map[string]float64{"bevel": 0})
	bevelled := sampler(t, map[string]float64{"cell": .5, "bevel": .2})
	for x := -2.0; x <= 2; x += .07 {
		for z := -1.0; z <= 2; z += .07 {
			for _, sample := range []trace.HandSampler{flat, bevelled} {
				if d := sample(floorHit(x, z)); !inRange(d) {
					t.Fatalf("invalid deposit at %v, %v: %+v", x, z, d)
				}
			}
		}
	}
	if got := flat(floorHit(.31, .61)).Normal; got != (maths.Vec{}) {
		t.Errorf("no bevel should leave the normal alone, got %v", got)
	}
	middle := bevelled(floorHit(.75, .75)).Normal
	edge := bevelled(floorHit(.51, .75)).Normal
	if middle.X != 0 || middle.Z != 0 {
		t.Errorf("the middle of a cell leans: %v", middle)
	}
	if edge.X >= 0 || edge.Y <= 0 {
		t.Errorf("a cell's low edge should lean to -x and stay up: %v", edge)
	}
}

// TestRenderWithTheGrid proves a render through the paint differs from
// the plain one.
func TestRenderWithTheGrid(t *testing.T) {
	plain, err := trace.RenderPaint(t.Context(), request(), trace.Paint{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := hand.New("grid", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !differs(plain, paintWith(t, h)) {
		t.Error("the grid left the picture as it was")
	}
}

// TestRenderWithNoCoverIsPlain is the anti-test: a grid of cover zero
// paints nothing, so the frame equals the plain one bit for bit.
func TestRenderWithNoCoverIsPlain(t *testing.T) {
	plain, err := trace.RenderPaint(t.Context(), request(), trace.Paint{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := hand.New("grid", "", map[string]float64{"cover": 0})
	if err != nil {
		t.Fatal(err)
	}
	if differs(plain, paintWith(t, h)) {
		t.Error("a grid of no cover changed the picture")
	}
}

// reflectanceSteps is how many distinct reflectances the benchmark
// cycles through, so the nearest search is not met with one colour.
const reflectanceSteps = 64

// BenchmarkSamplerPerHit measures one hit through the grid's sampler,
// which finds the nearest pigment for the hit's reflectance.
func BenchmarkSamplerPerHit(b *testing.B) {
	made, err := hand.New("grid", "", nil)
	if err != nil {
		b.Fatal(err)
	}
	sample, err := made.PrepareHand(b.Context(), trace.PaintInput{})
	if err != nil {
		b.Fatal(err)
	}
	queries := make([]trace.HandQuery, reflectanceSteps)
	for index := range queries {
		share := float64(index) / reflectanceSteps
		queries[index] = floorHit(share, 1-share)
		queries[index].Reflectance = maths.RGB(share, 1-share, share/2)
	}
	b.ResetTimer()
	for index := range b.N {
		sample(queries[index%reflectanceSteps])
	}
}
