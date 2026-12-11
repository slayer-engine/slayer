package session

import (
	"context"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

type previewOrbit struct{ yaw, pitch float64 }

// FrameOrbit draws a still from a temporary angle around its authored camera
// target, keeping the same stage, subject, lighting and lens.
func (session *Session) FrameOrbit(ctx context.Context, index int, ask Ask,
	yaw, pitch float64) (Drawn, error) {
	if session.closed {
		return Drawn{}, errClosed
	}
	if _, still := session.source.(stillFramer); !still || session.given.detail != nil {
		return Drawn{}, fmt.Errorf("orbit requires a still with a static set camera")
	}
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.IsNaN(pitch) || math.IsInf(pitch, 0) {
		return Drawn{}, fmt.Errorf("orbit angles must be finite")
	}
	ask.orbit = previewOrbit{yaw, pitch}
	return session.Frame(ctx, index, ask)
}

// apply rotates the eye around its aim point while preserving its distance.
func (orbit previewOrbit) apply(given *asked, plan sequencePlan) error {
	if orbit == (previewOrbit{}) {
		return nil
	}
	if given.eye == nil || given.shotFocus == nil || plan.camera != nil ||
		given.faceFitted || len(given.initialMedia) != 0 {
		return fmt.Errorf("orbit requires a static set camera with an authored aim point and no initial media")
	}
	eye, focus := *given.eye, *given.shotFocus
	offset := eye.Origin.Sub(focus)
	radius := offset.Len()
	if radius == 0 || math.IsNaN(radius) || math.IsInf(radius, 0) {
		return fmt.Errorf("the camera needs an aim point away from its eye to orbit")
	}
	vertical := offset.Dot(maths.Up)
	flat := offset.Sub(maths.Up.Scale(vertical))
	pitch := math.Atan2(vertical, flat.Len())
	if flat.Len() < radius*1e-12 {
		flat = eye.Orientation.Out(maths.XAxis).Cross(maths.Up)
	}
	flat = maths.Rotation(maths.Up, orbit.yaw*maths.Degree).Out(flat.Unit())
	const poleLimit = 89 * maths.Degree
	pitch = max(-poleLimit, min(poleLimit, pitch+orbit.pitch*maths.Degree))
	eye.Origin = focus.Add(flat.Scale(radius * math.Cos(pitch))).Add(maths.Up.Scale(radius * math.Sin(pitch)))
	eye.Orientation = maths.LookAt(eye.Origin, focus)
	given.eye = &eye
	return nil
}
