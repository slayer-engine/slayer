//go:build darwin

package gpu

import (
	_ "embed"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/scene/thing"
)

//go:embed capture.metal
var captureSource string

// captureKernel is the kernel entry that names the first hit of each ray.
const captureKernel = "capture"

// CaptureHits traces each of the rays, width by height of them in rows, to
// the first thing it meets in the world at a time, and says which thing and
// where. Meshes are met by the device's own ray hierarchy, as a picture's
// primary rays are (nativeTraversal), each candidate refined as theirs is.
// A scene the kernel cannot draw is refused by name, as a picture of it
// is. No light is traced.
func CaptureHits(world *thing.World, at time.Duration, width, height int,
	rays []maths.Ray) ([]CapturedHit, error) {
	return captureHits(world, at, width, height, rays, nativeTraversal)
}

// captureHits is CaptureHits by a traversal: the native one, or the
// software walk the tests hold it against.
func captureHits(world *thing.World, at time.Duration, width, height int,
	rays []maths.Ray, mode traversal) ([]CapturedHit, error) {
	return captureMeasured(world, at, width, height, rays, mode, nil)
}

// capturePaintHits is a paint capture's hits by the native walk, with the
// kernel's time and the rays counted into profile.
func capturePaintHits(world *thing.World, at time.Duration, width, height int, rays []maths.Ray, profile *Profile) ([]CapturedHit, error) {
	return captureMeasured(world, at, width, height, rays, nativeTraversal, profile)
}

// captureMeasured is captureHits, adding the kernel's time and the rays to
// profile when profile is not nil.
func captureMeasured(world *thing.World, at time.Duration, width, height int, rays []maths.Ray, mode traversal, profile *Profile) ([]CapturedHit, error) {
	if width < 1 || height < 1 || len(rays) != width*height {
		return nil, fmt.Errorf("gpu: capture of %d rays over %d by %d",
			len(rays), width, height)
	}
	encoded, err := encodeCells(world, maths.Subspace{}, nil, at, width, height)
	if err != nil {
		return nil, err
	}
	if encoded.cleared {
		return nil, unsupported{"capture through a clear surface"}
	}
	if _, err := encoded.bakeAll(); err != nil {
		return nil, err
	}
	encoded.rays.bytes = make([]byte, len(rays)*rayStride)
	for index, ray := range rays {
		putRay(encoded.rays.bytes[index*rayStride:], ray)
	}
	var firsts []byte
	if mode.primary() {
		firsts = encoded.nativeFirsts()
	}
	kernel, err := metal.OpenWith(encoded.settings, encoded.source(mode)+captureSource, captureKernel)
	if err != nil {
		return nil, err
	}
	defer kernel.Close()
	if mode != softwareTraversal {
		var spent timing
		if err := encoded.accelerate(kernel, &spent); err != nil {
			return nil, err
		}
	}
	inputs := encoded.inputs()
	if mode.primary() {
		inputs = append(inputs, firsts)
	}
	before := kernel.GPUTime()
	samples, err := kernel.Grid(width, height, rows, captureWords,
		inputs)
	if err != nil {
		return nil, err
	}
	if profile != nil {
		profile.CaptureGPU += kernel.GPUTime() - before
		profile.CaptureTexels += len(rays)
	}
	per := captureWords
	met := make([]CapturedHit, len(rays))
	for index := range met {
		sample := samples[index*per : index*per+captureWords]
		if int(sample[1]) == captureNothing {
			continue
		}
		surface, err := encoded.surfaceOf(sample[1], sample[2])
		if err != nil {
			return nil, err
		}
		vec := func(first int) maths.Vec {
			return maths.V(float64(sample[first]), float64(sample[first+1]),
				float64(sample[first+2]))
		}
		kind := MetAnalytic
		if int(sample[1]) == captureMesh {
			kind = MetMesh
		}
		met[index] = CapturedHit{Kind: kind, Surface: surface,
			Depth: float64(sample[0]), Normal: vec(3), Flat: vec(6),
			Local: vec(9), Reflectance: lightOf(sample[12:15])}
		if math.IsNaN(met[index].Depth) {
			return nil, fmt.Errorf("gpu: capture ray %d met at a depth that is not a number", index)
		}
	}
	return met, nil
}
