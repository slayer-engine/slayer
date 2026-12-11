package gpu

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/trace"
)

// HitKind is what a captured ray met first.
type HitKind uint8

const (
	// MetNothing is a ray that met no surface.
	MetNothing HitKind = iota
	// MetAnalytic is a sphere, a globe or a plane.
	MetAnalytic
	// MetMesh is a mesh, or a group of them.
	MetMesh
)

// CapturedHit is what one ray met first, as paint capture needs to start
// from it: which thing, by the number trace gives it (trace.SurfaceID,
// from one, by staging order), how far along the ray, and the normals the
// kernel has. The rest of a trace.SurfaceSample is worked out on the host
// from these.
type CapturedHit struct {
	Kind    HitKind
	Surface trace.SurfaceID
	// Depth is the distance along the ray, float32 as the kernel has it.
	Depth float64
	// Normal is the hit's normal in the world, as the kernel shades it;
	// Flat is a mesh's face normal in the world, before its corners bend
	// it, and nought for anything else.
	Normal, Flat maths.Vec
	// Local is the hit in the thing's own space.
	Local       maths.Vec
	Reflectance maths.Light
}

// captureWords is the kernel's numbers for a captured ray (capture.metal).
const captureWords = 15

// capturedKinds names what the kernel sends: nothing, an analytic shape, a
// mesh, or a height field or sea, which capture refuses.
const (
	captureNothing  = 0
	captureAnalytic = 1
	captureMesh     = 2
)

// surfaceOf is the staging number of what a kernel sample names, or an
// error where the number cannot be made: a place past the table, or a
// thing capture does not name.
func (encoded *scene) surfaceOf(kind float32, which float32) (trace.SurfaceID, error) {
	place := int(which)
	switch int(kind) {
	case captureAnalytic:
		if place < 0 || place >= len(encoded.sphereThings) {
			return 0, fmt.Errorf("gpu: capture met sphere %d of %d", place,
				len(encoded.sphereThings))
		}
		return trace.SurfaceID(encoded.sphereThings[place]), nil
	case captureMesh:
		if place < 0 || place >= len(encoded.placedThings) ||
			encoded.placedThings[place] == 0 {
			return 0, fmt.Errorf("gpu: capture met instance %d of %d", place,
				len(encoded.placedThings))
		}
		return trace.SurfaceID(encoded.placedThings[place]), nil
	}
	return 0, unsupported{"capture of a height field or a sea"}
}
