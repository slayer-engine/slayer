package set

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// FramedWorldShot resolves a fixed body-local camera in a coordinate system
// centred on its eye. The returned shift translates native world positions
// into that same frame. Ordinary cameras return false.
func (s Set) FramedWorldShot(name string) (Shot, maths.Vec, bool, error) {
	for _, camera := range s.cameras {
		if camera.name == name && camera.body != "" {
			shot, shift, err := s.framedWorldShot(camera)
			if err != nil {
				return Shot{}, maths.Vec{}, true, fmt.Errorf("camera %s: %w", name, err)
			}
			return shot, shift, true, nil
		}
	}
	return Shot{}, maths.Vec{}, false, nil
}

// framedWorldShot resolves the camera’s body-relative origin and builds its orientation in world axes.
func (s Set) framedWorldShot(camera camera) (Shot, maths.Vec, error) {
	world, has := s.World()
	if !has {
		return Shot{}, maths.Vec{}, fmt.Errorf("body-local camera requires a world")
	}
	unit := world.Unit()
	centre, err := world.AttachmentBodyCentre(camera.body)
	if err != nil {
		return Shot{}, maths.Vec{}, err
	}
	eye := fromMap(*camera.at)
	look := fromMap(*camera.lookAt)
	// Difference the offsets in metres before converting to native
	// units. Adding either to the global centre first can lose the
	// look direction even in double precision.
	focus := look.Sub(eye).Scale(1 / unit)
	offset := eye.Scale(1 / unit)
	origin := centre.Add(offset)
	if !focus.Finite() || !origin.Finite() {
		return Shot{}, maths.Vec{}, fmt.Errorf("body-local camera produces non-finite world coordinates")
	}
	// The world builder accepts one float64 translation. Refuse a
	// frame when combining the centre and offset would displace the
	// authored eye by more than one millimetre.
	const eyeToleranceMetres = 0.001
	if origin.Sub(centre).Sub(offset).Len()*unit > eyeToleranceMetres {
		return Shot{}, maths.Vec{}, fmt.Errorf("body-local camera offset exceeds one millimetre of world-coordinate rounding")
	}
	// Construct the orientation in metres and keep focus in the
	// renderer's native world units.
	shot, err := camera.fixedEye(maths.Vec{}, look.Sub(eye))
	shot.focus = focus
	return shot, origin.Neg(), err
}

// FixedBodyCentre resolves the centre of a world body eligible to anchor
// fixed spatial offsets in world-aligned axes.
func (world World) FixedBodyCentre(name string) (maths.Vec, error) {
	for _, body := range world.bodies {
		if body.Name() != name {
			continue
		}
		if _, flowing := body.Flowing(); flowing || body.Circles() != "" {
			return maths.Vec{}, fmt.Errorf("attachment requires a fixed-centre, non-flowing body: %q", name)
		}
		return body.Middle(), nil
	}
	return maths.Vec{}, fmt.Errorf("world has no body %q", name)
}

// AttachmentBodyCentre resolves a world-aligned frame at the authored
// epoch. It accepts a body circling a lava drop, but never advances time.
func (world World) AttachmentBodyCentre(name string) (maths.Vec, error) {
	for _, body := range world.bodies {
		if body.Name() == name && body.Circles() != "" {
			if _, flowing := body.Flowing(); flowing {
				return maths.Vec{}, fmt.Errorf("attachment cannot use flowing body %q", name)
			}
			_, orbit, err := world.DropOrbit(body, maths.Vec{})
			if err != nil {
				return maths.Vec{}, err
			}
			return orbit.At(0).Origin, nil
		}
	}
	return world.FixedBodyCentre(name)
}

// UsesOrbitingAttachment reports whether the selected view or any actor
// relies on an orbit evaluated at the authored epoch.
func (s Set) UsesOrbitingAttachment(cameraName string) bool {
	world, has := s.World()
	if !has {
		return false
	}
	if cameraName == "" && len(s.cameras) != 0 {
		cameraName = s.cameras[0].name
	}
	for _, body := range world.bodies {
		if body.Circles() == "" {
			continue
		}
		for _, camera := range s.cameras {
			if camera.name == cameraName && camera.body == body.Name() {
				return true
			}
		}
		for _, box := range world.Boxes() {
			if box.Body() == body.Name() {
				return true
			}
		}
		for _, actor := range s.Things() {
			if actor.Body() == body.Name() {
				return true
			}
		}
	}
	return false
}

// UsesSurfaceFrame reports authored fixed-epoch tangent frames on geometry.
// Ordinary world-aligned attachments use their existing timing contract.
func (s Set) UsesSurfaceFrame() bool {
	for _, actor := range s.things {
		if actor.surface != nil {
			return true
		}
	}
	if world, has := s.World(); has {
		for _, box := range world.boxes {
			if box.surface != nil {
				return true
			}
		}
	}
	return false
}

// CameraBody returns the native world body anchoring the named camera.
func (s Set) CameraBody(name string) string {
	for _, camera := range s.cameras {
		if camera.name == name {
			return camera.body
		}
	}
	return ""
}

// CameraUsesOrbitingBody reports whether the named camera is attached to a
// body whose position changes with the scene clock.
func (s Set) CameraUsesOrbitingBody(name string) bool {
	world, exists := s.World()
	if exists {
		anchor := s.CameraBody(name)
		for _, body := range world.bodies {
			if body.Name() == anchor {
				return body.Circles() != ""
			}
		}
	}
	return false
}
