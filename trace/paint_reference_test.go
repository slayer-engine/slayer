package trace

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// capturedReferences are the references the tracer itself captures of two
// spheres and the sky, every channel asked for, visible and distant: what
// a renderer from outside the package has to be able to make as well.
func capturedReferences(t *testing.T) (*Reference, *Reference, PaintView) {
	t.Helper()
	world := thing.NewWorld()
	for _, x := range []float64{-1.5, 1.5} {
		world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1},
			Material: &thing.Material{Colour: maths.Grey(0.5)},
			Motion:   thing.Still(maths.Subspace{Origin: maths.V(x, 0, -6)})})
	}
	size := image.Pt(12, 8)
	seen, err := newView(world, maths.Local(), film.Pinhole{Wide: 50 * maths.Degree},
		0, size.X, size.Y, 1)
	if err != nil {
		t.Fatal(err)
	}
	camera, err := paintViewOf(seen)
	if err != nil {
		t.Fatal(err)
	}
	scene := stage(world, 0)
	every := LayerSpec{Channels: allPaintChannels}
	refs, err := capturePaint(t.Context(), scene, seen, camera,
		CaptureSpec{Size: size, Visible: &every,
			Distant: &DistantSpec{LayerSpec: every}}, paintSurfaceIDs(scene))
	if err != nil {
		t.Fatal(err)
	}
	return refs.Visible, refs.Distant, camera
}

func TestNewReferenceTakesWhatCaptureMakes(t *testing.T) {
	visible, distant, _ := capturedReferences(t)
	surfaces, skies := 0, 0
	for _, ref := range []*Reference{visible, distant} {
		made, err := NewReference(ref.Size(), ref.pix, ref.limited)
		if err != nil {
			t.Fatalf("a captured reference was refused: %v", err)
		}
		for y := range ref.Size().Y {
			for x := range ref.Size().X {
				want, wantOK := ref.At(x, y)
				got, gotOK := made.At(x, y)
				if got != want || gotOK != wantOK {
					t.Fatalf("texel %d,%d came back as %+v, was %+v", x, y, got, want)
				}
				switch got.Hit.Kind {
				case HitSurface:
					surfaces++
				case HitSky:
					skies++
				}
			}
		}
	}
	// the fixture must offer both kinds, or acceptance proves little
	if surfaces == 0 || skies == 0 {
		t.Fatalf("fixture has %d surface and %d sky texels", surfaces, skies)
	}
}

func TestNewReferenceCopiesItsSamples(t *testing.T) {
	visible, _, _ := capturedReferences(t)
	samples := append([]ReferenceSample(nil), visible.pix...)
	made, err := NewReference(visible.Size(), samples, 0)
	if err != nil {
		t.Fatal(err)
	}
	samples[0] = ReferenceSample{Hit: SurfaceSample{Kind: 99}}
	if got, _ := made.At(0, 0); got != visible.pix[0] {
		t.Fatal("a reference changed when its caller reused the samples")
	}
}

func TestNewReferenceRefusesWhatCaptureWouldNot(t *testing.T) {
	visible, _, _ := capturedReferences(t)
	one := func(kind HitKind) ReferenceSample {
		for _, sample := range visible.pix {
			if sample.Hit.Kind == kind {
				return sample
			}
		}
		t.Fatalf("fixture has no texel of kind %d", kind)
		return ReferenceSample{}
	}
	surface, sky := one(HitSurface), one(HitSky)
	size := image.Pt(1, 1)
	mutate := func(base ReferenceSample, change func(*ReferenceSample)) ReferenceSample {
		change(&base)
		return base
	}
	nan := math.NaN()
	for name, test := range map[string]struct {
		size    image.Point
		samples []ReferenceSample
		limited int
		wants   string
	}{
		"no width":      {image.Pt(0, 1), nil, 0, "size"},
		"too many":      {image.Pt(1<<11, 1<<11), nil, 0, "size"},
		"short":         {image.Pt(2, 1), []ReferenceSample{surface}, 0, "takes 2"},
		"given up < 0":  {size, []ReferenceSample{surface}, -1, "given up"},
		"unknown kind":  {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Kind = 7 })}, 0, "kind 7"},
		"unknown bits":  {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Available |= 1 << 9 })}, 0, "no layer asks"},
		"missing, full": {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Kind = HitMissing })}, 0, "missing texel"},
		"wrong region":  {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Region++ })}, 0, "region after"},
		"surface zero":  {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Surface, s.Hit.Region = 0, 1 })}, 0, "surface 0"},
		"depth nan":     {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Depth = nan })}, 0, "depth"},
		"depth below 0": {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Depth = -1 })}, 0, "depth"},
		"point inf":     {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Point.X = math.Inf(1) })}, 0, "point"},
		"nought normal": {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.OutwardNormal = maths.Vec{} })}, 0, "normal"},
		"anchor away":   {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Anchor.SurfaceID++ })}, 0, "anchor"},
		"light nan":     {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Radiance.G = nan })}, 0, "radiance"},
		"unoffered":     {size, []ReferenceSample{mutate(surface, func(s *ReferenceSample) { s.Hit.Available &^= PaintReflectance })}, 0, "reflectance on a texel"},
		"sky depth":     {size, []ReferenceSample{mutate(sky, func(s *ReferenceSample) { s.Hit.Depth = 5 })}, 0, "depth"},
		"sky region":    {size, []ReferenceSample{mutate(sky, func(s *ReferenceSample) { s.Hit.Region = 2 })}, 0, "region"},
		"sky anchor":    {size, []ReferenceSample{mutate(sky, func(s *ReferenceSample) { s.Hit.Anchor.Kind = AnchorObjectPoint })}, 0, "direction"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := NewReference(test.size, test.samples, test.limited)
			if err == nil || got != nil || !strings.Contains(err.Error(), test.wants) {
				t.Fatalf("got %v, %v; want a refusal naming %q", got, err, test.wants)
			}
		})
	}
}

// anti-test of TestNewReferenceRefusesWhatCaptureWouldNot: each of its
// refusals is of a sample that differs from a good one by that one thing.
// The good ones pass, so none of the refusals is for something they share.
func TestNewReferenceTakesTheSamplesTheRefusalsAreMadeFrom(t *testing.T) {
	visible, _, _ := capturedReferences(t)
	for _, kind := range []HitKind{HitSurface, HitSky} {
		for _, sample := range visible.pix {
			if sample.Hit.Kind != kind {
				continue
			}
			if _, err := NewReference(image.Pt(1, 1), []ReferenceSample{sample}, 0); err != nil {
				t.Fatalf("a captured texel of kind %d was refused: %v", kind, err)
			}
			break
		}
	}
}

func TestPaintViewSaysWhatItLooksThrough(t *testing.T) {
	_, _, camera := capturedReferences(t)
	if camera.Lens().Wide != 50*maths.Degree || camera.Eye() != maths.Local() {
		t.Fatalf("view reads lens %+v, eye %+v", camera.Lens(), camera.Eye())
	}
}
