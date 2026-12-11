package trace

import (
	"context"
	"image"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

type passFixture struct {
	spec    CaptureSpec
	prepare func(PaintInput) PaintSampler
}

func (fixture passFixture) Capture(PaintView) (CaptureSpec, error) {
	return fixture.spec, nil
}

func (fixture passFixture) Prepare(_ context.Context, input PaintInput) (PaintSampler, error) {
	return fixture.prepare(input), nil
}

func TestPaintPassComposesInkOverTheFlattenedBase(t *testing.T) {
	world := thing.NewWorld()
	request := PaintRequest{World: world, Size: image.Pt(3, 2), RaysPerSide: 2}
	base := Ink{Premultiplied: maths.RGB(0, 0, 0.5), Alpha: 1}
	marks := Ink{Premultiplied: maths.RGB(0.25, 0, 0), Alpha: 0.25}
	for _, trial := range []struct {
		name   string
		result PaintResult
		want   maths.Light
	}{
		{"ordinary", PaintResult{}, maths.Light{}},
		{"overpaint", PaintResult{Marks: marks}, maths.RGB(0.25, 0, 0)},
		{"pasterize", PaintResult{Base: base, Flatten: 1}, maths.RGB(0, 0, 0.5)},
		{"combined", PaintResult{Base: base, Flatten: 0.5, Marks: marks}, maths.RGB(0.25, 0, 0.1875)},
	} {
		t.Run(trial.name, func(t *testing.T) {
			pass := passFixture{prepare: func(PaintInput) PaintSampler {
				return func(query PaintQuery) PaintResult {
					if query.Hit.Kind != HitSky {
						t.Errorf("empty world produced hit %+v", query.Hit)
					}
					return trial.result
				}
			}}
			got, err := RenderPaintPass(t.Context(), request, pass)
			if err != nil {
				t.Fatal(err)
			}
			for _, pixel := range got.Pix {
				want := pixelOf(trial.want, 0, float32(math.Inf(1)))
				if pixel != want {
					t.Fatalf("got %+v, want %+v", pixel, want)
				}
			}
		})
	}
}

func TestPaintPassCapturesBehindAClosedForegroundSolid(t *testing.T) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Motion: resting(maths.V(0, 0, -2))})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: 1}, Motion: resting(maths.V(0, 0, -6))})
	request := PaintRequest{World: world, Lens: film.Pinhole{}, Size: image.Pt(1, 1), RaysPerSide: 1}
	layer := LayerSpec{Channels: PaintOutwardNormal}
	pass := passFixture{
		spec: CaptureSpec{Size: request.Size, Visible: &layer, Distant: &DistantSpec{LayerSpec: layer, Start: 2}},
		prepare: func(input PaintInput) PaintSampler {
			front, frontOK := input.Refs.Visible.At(0, 0)
			far, farOK := input.Refs.Distant.At(0, 0)
			if !frontOK || !farOK || front.Hit.Depth != 1 || far.Hit.Depth != 5 ||
				front.Hit.Region == far.Hit.Region || far.Hit.Available&PaintOutwardNormal == 0 ||
				far.Hit.OutwardNormal != maths.V(0, 0, 1) {
				t.Fatalf("visible %+v, distant %+v", front, far)
			}
			return func(query PaintQuery) PaintResult {
				if query.Hit.Region != front.Hit.Region || query.Hit.Depth != 1 {
					t.Errorf("final ray saw %+v", query.Hit)
				}
				return PaintResult{}
			}
		},
	}
	if _, err := RenderPaintPass(t.Context(), request, pass); err != nil {
		t.Fatal(err)
	}
}

func TestPaintPassRefusesInvalidSamplerInk(t *testing.T) {
	request := PaintRequest{World: thing.NewWorld(), Size: image.Pt(1, 1), RaysPerSide: 1}
	pass := passFixture{prepare: func(PaintInput) PaintSampler {
		return func(PaintQuery) PaintResult {
			return PaintResult{Marks: Ink{Premultiplied: maths.Grey(1)}}
		}
	}}
	if got, err := RenderPaintPass(t.Context(), request, pass); err == nil || got != (*frame.Frame)(nil) {
		t.Fatalf("malformed ink produced %v, %v", got, err)
	}
}

func TestPaintPassSamplerCoordinatesMatchTheFilteredRay(t *testing.T) {
	world := thing.NewWorld()
	world.Filter = thing.TentFilter
	request := PaintRequest{World: world, Eye: overTheScene,
		Lens: film.Pinhole{Wide: 75 * maths.Degree, Pixel: 1.2},
		Size: image.Pt(7, 3), RaysPerSide: 3}
	pass := passFixture{prepare: func(input PaintInput) PaintSampler {
		return func(query PaintQuery) PaintResult {
			uv, ok := input.View.Project(query.Ray.Point(5))
			const tolerance = 1e-12
			if !ok || math.Abs(uv.U-query.UV.U) > tolerance || math.Abs(uv.V-query.UV.V) > tolerance {
				t.Errorf("projected %v, want filtered sample %v", uv, query.UV)
			}
			return PaintResult{}
		}
	}}
	if _, err := RenderPaintPass(t.Context(), request, pass); err != nil {
		t.Fatal(err)
	}
}

func TestPaintPassHonorsCancellationBeforePreparing(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	request := PaintRequest{World: thing.NewWorld(), Size: image.Pt(1, 1), RaysPerSide: 1}
	pass := passFixture{prepare: func(PaintInput) PaintSampler {
		t.Fatal("preparation started after cancellation")
		return nil
	}}
	if _, err := RenderPaintPass(ctx, request, pass); err != context.Canceled {
		t.Fatalf("got %v, want cancellation", err)
	}
}

func TestPaintPassReturnsDistantCaptureCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	world := thing.NewWorld()
	seen, err := newView(world, maths.Local(), film.Pinhole{}, 0, 1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	camera, err := paintViewOf(seen)
	if err != nil {
		t.Fatal(err)
	}
	scene := stage(world, 0)
	refs, err := capturePaint(ctx, scene, seen, camera,
		CaptureSpec{Size: image.Pt(1, 1), Distant: &DistantSpec{Start: 1}},
		paintSurfaceIDs(scene))
	if err != context.Canceled || refs.Distant != nil {
		t.Fatalf("canceled distant capture gave %+v, %v", refs, err)
	}
}
