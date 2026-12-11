package set

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

const bodyLocalCameraSet = `$schema: https://github.com/janearc/slayer/schemas/ecosystem-v2.json
scene:
  name: Local precision
  setting: space
  seed: 19
  light: none
  film: {width: 32, height: 24, wide: 40, rays: 1}
  world:
    unit: 1000000
    bodies:
      giant: {template: jupiter, middle: [4000000, 0, 0], detail: 3}
  cameras:
    near:
      location: {body: giant, at: [0, 0, 0]}
      orientation: {look_at: [0.000001, 0, 0]}
`

func TestBodyLocalCameraPreservesDirectionBelowGlobalPrecision(t *testing.T) {
	read, err := Read("local.yaml", []byte(bodyLocalCameraSet))
	if err != nil {
		t.Fatal(err)
	}
	if pending := read.Unrendered(); len(pending) != 0 {
		t.Fatalf("body-local camera must be drawable through the world session: %v", pending)
	}
	shot, shift, framed, err := read.FramedWorldShot("near")
	if !framed || err != nil {
		t.Fatalf("framed=%v: %v", framed, err)
	}
	if eye, focus := shot.Eye(), shot.Focus(); eye.Origin != (maths.Vec{}) ||
		focus != maths.V(1e-12, 0, 0) ||
		eye.Orientation.Out(maths.ZAxis.Neg()).Sub(maths.XAxis).Len() > 1e-12 {
		t.Fatalf("local eye/focus: %v, %v", eye, focus)
	}
	if shift != maths.V(-4000000, 0, 0) {
		t.Fatalf("shift: %v", shift)
	}
	if _, err := read.Shot("near", nil); err == nil || !strings.Contains(err.Error(), "world-frame staging") {
		t.Fatalf("ordinary shot resolver got %v", err)
	}
}

func TestBodyLocalCameraRefusesAnUnrepresentableEye(t *testing.T) {
	source := strings.NewReplacer(
		"[4000000, 0, 0]", "[4000000000, 0, 0]",
		"body: giant, at: [0, 0, 0]", "body: giant, at: [0.2, 0, 0]",
	).Replace(bodyLocalCameraSet)
	read, err := Read("local.yaml", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := read.FramedWorldShot("near"); err == nil || !strings.Contains(err.Error(), "rounding") {
		t.Fatalf("rounded frame got %v", err)
	}
}

func TestBodyLocalCameraKeepsExplicitUpNearTheViewingAxis(t *testing.T) {
	source := strings.NewReplacer(
		"look_at: [0.000001, 0, 0]", "look_at: [1, 0.02, 0.014], up: [1, 0, 0]",
	).Replace(bodyLocalCameraSet)
	read, err := Read("roll.yaml", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	shot, _, _, err := read.FramedWorldShot("near")
	if err != nil {
		t.Fatal(err)
	}
	forward := maths.V(1, 0.014, -0.02).Unit()
	want := maths.XAxis.Sub(forward.Scale(maths.XAxis.Dot(forward))).Unit()
	got := shot.Eye().Orientation.Out(maths.YAxis)
	if got.Sub(want).Len() > 1e-12 {
		t.Fatalf("camera up %v, want projected authored up %v", got, want)
	}
}

func TestBodyLocalCameraKeepsAuthoredRollNearRadialView(t *testing.T) {
	source := strings.Replace(bodyLocalCameraSet,
		"look_at: [0.000001, 0, 0]", "look_at: [-1000, 0, 10], up: [1, 0, 0]", 1)
	read, err := Read("local.yaml", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	shot, _, framed, err := read.FramedWorldShot("near")
	if !framed || err != nil {
		t.Fatalf("framed=%v: %v", framed, err)
	}
	eye := shot.Eye()
	const tolerance = 1e-12
	forward := maths.V(-1000, 10, 0).Unit()
	if got := eye.Forward(); got.Sub(forward).Len() > tolerance {
		t.Fatalf("forward = %+v, want %+v", got, forward)
	}
	// The authored +X up is nearly antiparallel to the line of sight.
	// Its projection into the image plane must still set the roll.
	wantUp := maths.V(10, 1000, 0).Unit()
	if got := eye.Orientation.Out(maths.YAxis); got.Sub(wantUp).Len() > tolerance {
		t.Fatalf("image up = %+v, want authored up projected to %+v", got, wantUp)
	}
}
