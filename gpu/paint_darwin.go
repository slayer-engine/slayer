//go:build darwin

package gpu

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/slayer/trace"
)

// PaintFrame shades the hands' pigment and relief on the device. A record
// belongs to one primary sample, including at silhouette pixels.
func PaintFrame(ctx context.Context, mode Mode, restir bool, req trace.PaintRequest, conf trace.Paint) (*frame.Frame, Profile, error) {
	selected, err := traversalFor(mode)
	if err != nil {
		return nil, Profile{}, err
	}
	view, err := trace.NewPaintView(req)
	if err != nil {
		return nil, Profile{}, err
	}
	cap := Profile{}
	sampler, err := trace.PrepareSurfaceHands(ctx, conf, view, func(spec trace.CaptureSpec) (trace.PaintReferences, error) {
		return capturePaintMeasured(ctx, req.World, view, spec, &cap)
	})
	if err != nil {
		return nil, cap, err
	}
	side := max(1, req.RaysPerSide)
	w, h, err := checkedFineSize(req.Size.X, req.Size.Y, side)
	if err != nil {
		return nil, cap, err
	}
	if w*h > math.MaxInt32/filmBytes {
		return nil, cap, fmt.Errorf("gpu paint: a film of %d by %d fine "+
			"samples is over the kernel's two gigabytes of input", w, h)
	}
	started := time.Now()
	channels := trace.PaintReflectance | trace.PaintOutwardNormal | trace.PaintAnchor
	places, err := newPaintPlaces(req, w)
	if err != nil {
		return nil, cap, err
	}
	rays := make([]maths.Ray, w*h)
	ramp, spread := req.World.Filter.Ramp()
	uvAt := func(i int) trace.UV {
		x, y := i%w, i/w
		var dx, dy float64
		if side > 1 && spread && !restir {
			dx, dy = film.Within(x, y, side, ramp)
		}
		return trace.UV{U: (float64(x) + .5 + dx) / float64(w), V: (float64(y) + .5 + dy) / float64(h)}
	}
	for i := range rays {
		uv := uvAt(i)
		rays[i] = film.LookThrough(req.Eye, view.Lens(), 0, 0, uv.U*float64(req.Size.X)-.5, uv.V*float64(req.Size.Y)-.5, req.Size.X, req.Size.Y, maths.Band{})
	}
	hits, err := captureMeasured(req.World, req.At, w, h, rays, nativeTraversal, &cap)
	if err != nil {
		return nil, cap, err
	}
	cap.CaptureWall += time.Since(started)
	painted := make([]byte, w*h*filmBytes)
	err = laySamples(ctx, w, painted, func(i int) (trace.SurfaceFilm, error) {
		if hits[i].Kind == MetNothing {
			return trace.SurfaceFilm{}, nil
		}
		sample, err := referenceHit(places, req.At, channels, rays[i], hits[i])
		if err != nil {
			return trace.SurfaceFilm{}, err
		}
		return sampler(trace.HandQuery{UV: uvAt(i), Ray: rays[i], Hit: sample.Hit, Reflectance: sample.Reflectance})
	})
	if err != nil {
		return nil, cap, err
	}
	var pic *frame.Frame
	var measured Profile
	if restir {
		// session refuses restir with paint (its resampling does not read
		// the film); a direct caller is refused the same way here
		return nil, cap, unsupported{"painting with restir"}
	}
	start := time.Now()
	var spent timing
	pic, spent, err = sampledPaintGrid(req.World, req.Eye, req.Lens, req.At, req.Size.X, req.Size.Y, side, selected, cellsFor(selected), req.InitialMedia, painted)
	measured = spent.profile(time.Since(start))
	measured.CaptureWall, measured.CaptureGPU, measured.CaptureTexels = cap.CaptureWall, cap.CaptureGPU, cap.CaptureTexels
	if err != nil {
		return nil, measured, fmt.Errorf("gpu paint: %w", err)
	}
	return pic, measured, ctx.Err()
}

// filmBytes is one fine sample's paint as the kernel reads it: eight
// float32s, colour, relief normal, height and cover (trace.metal).
const filmBytes = 8 * 4

// laySamples fills film with lay's paint for every fine sample of a frame
// width samples wide, rows shared among GOMAXPROCS workers, each sample at
// its own place. The hands' samplers are safe to share, as trace's own
// workers share them. The first error stops the rest and is returned, and
// so is the context's end.
func laySamples(ctx context.Context, width int, film []byte,
	lay func(int) (trace.SurfaceFilm, error)) error {
	rows := len(film) / filmBytes / width
	var next atomic.Int64
	var failed atomic.Pointer[error]
	stop := func(err error) { failed.CompareAndSwap(nil, &err) }
	var group sync.WaitGroup
	for range max(1, min(runtime.GOMAXPROCS(0), rows)) {
		group.Go(func() {
			for {
				row := int(next.Add(1)) - 1
				if row >= rows || failed.Load() != nil {
					return
				}
				if err := ctx.Err(); err != nil {
					stop(err)
					return
				}
				for i := row * width; i < (row+1)*width; i++ {
					laid, err := lay(i)
					if err != nil {
						stop(err)
						return
					}
					at := film[i*filmBytes:]
					for word, v := range [...]float64{laid.Colour.R,
						laid.Colour.G, laid.Colour.B, laid.Normal.X,
						laid.Normal.Y, laid.Normal.Z, laid.Height,
						laid.Cover} {
						binary.LittleEndian.PutUint32(at[word*4:],
							math.Float32bits(float32(v)))
					}
				}
			}
		})
	}
	group.Wait()
	if err := failed.Load(); err != nil {
		return *err
	}
	return nil
}
