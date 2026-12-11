//go:build draw && darwin

package gpu

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/render/frame"
)

// The kernel's pictures with the shutter closed and no aperture are the
// ones it drew before it could open either, byte for byte.
//
// The hashes below were first recorded from the kernel at commit 15c2fe4c,
// the last before gpu/exposure.go, by running this test there with
// SLAYER_KERNEL_HASHES=print. There is one kernel in the tree; the old
// one is held here only as what it drew. A change that is meant to move
// these pictures records them again the same way and says so.
//
// Recorded again 2026-12-07, on rc-v0.1.13. Every one of the pictures had
// moved since v0.1.2, none re-recorded: the kernel changed on purpose in
// between (spheres and conifers under one box tree, the lamp lists, the
// lamp tree split at a medium's step, wrinkles fading finer than a pixel,
// a bend's place in its float's bits, a body's air and clouds asked by the
// kernel), and a change of the order of float arithmetic moves bytes. Two
// runs agreed byte for byte, and the hall's picture was within the
// kernel-against-tracer tolerance on 2026-11-28 (TestTheGPUDrawsTheHallAsSlayerDoes).
// From here these pins hold what the kernel draws now with the shutter
// closed; that it equals the kernel before the exposure can no longer be
// said of them, and is held by the parity tests against the tracer.
//
// And once more the same day, for the three pictures of the hall under its
// sky of a gradient (software, native shadows, native meshes): the kernel
// now turns the sky's looks as the tracer does (skylit, sky_turn), so every
// pixel's looks are its own seed's and each of its rays takes its part. The
// pictures that moved are those the sky lights; spheres alone, the fire and
// the hall under the star sky and a thin lens did not, their sky being all
// but one value. Two runs again agreed byte for byte.
//
// Each is the sha256 of every pixel's light, cover and depth as bits, in
// row order, of a picture 96 by 64 at two rays a side.
var closedHashes = map[string]string{
	"a lens given as rays":   "c307c0db1cfd4395b5cc4ab88e9a0432f2568c5af44d7c04f58863e11703213e",
	"native meshes":          "9e8d8c0fee8b4d8b8b111c37a9e3c49598834365a93114559303d48d678d78af",
	"native shadows":         "c73089ac353c8b3d2285858f20351d46b62560271a12f1ca801080c13c6228cf",
	"software":               "c73089ac353c8b3d2285858f20351d46b62560271a12f1ca801080c13c6228cf",
	"spheres alone":          "0fc0278cf2b2dd5baf167c6cf79795d67e2985253bb6eeadff9345b5de44a70c",
	"the fire, cached light": "cad8b6d2b3c724df1bb2edb63cf4930450accb671a93f5bff34992957190c6bc",
}

// printHashes is the variable that asks the test to say the hashes it
// finds and compare nothing.
const printHashes = "SLAYER_KERNEL_HASHES"

// givenAsRays is a lens whose rays the cpu makes and sends, whatever it
// wraps: the kernel knows no lens by this type.
type givenAsRays struct{ film.Sensor }

// frameHash is the sha256 of a frame's pixels as bits.
func frameHash(picture *frame.Frame) string {
	sum := sha256.New()
	var word [4]byte
	for _, pixel := range picture.Pix {
		for _, part := range []float32{pixel.R, pixel.G, pixel.B,
			pixel.Cover, pixel.Depth} {
			binary.LittleEndian.PutUint32(word[:], math.Float32bits(part))
			sum.Write(word[:])
		}
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// heldTo fails unless a picture's hash is the one recorded for its name,
// or says the hash where the test is asked to print.
func heldTo(t *testing.T, recorded map[string]string, name string,
	picture *frame.Frame) {
	t.Helper()
	got := frameHash(picture)
	if os.Getenv(printHashes) == "print" {
		t.Logf("\t%q: %q,", name, got)
		return
	}
	if want, known := recorded[name]; !known || got != want {
		t.Errorf("%s: the picture's hash is %s, and the kernel before "+
			"the exposure drew %q", name, got, want)
	}
}

// the hall, with its mesh, its mirror, its clear things and its two
// volumes, in each traversal; the fire with its smoke's cached light;
// spheres alone; and the hall through a lens sent as rays
func TestTheClosedKernelDrawsWhatItDrewBeforeTheExposure(t *testing.T) {
	const width, height, side = 96, 64, 2
	names := map[traversal]string{softwareTraversal: "software",
		nativeShadowTraversal: "native shadows",
		nativeTraversal:       "native meshes",
		cachedTraversal:       "the fire, cached light"}
	for _, mode := range traversalsChecked {
		if _, pinned := names[mode]; !pinned {
			continue // a mode added after 15c2fe4c has no picture from before
		}
		world, eye := sceneFor(t, mode)
		picture, _, err := perCalls[mode](world, eye, shotLens, frameStep,
			width, height, side)
		mustDevice(t, err)
		heldTo(t, closedHashes, names[mode], picture)
	}
	world, eye := orrery()
	picture, err := Sampled(world, eye, shotLens, 0, width, height, side)
	mustDevice(t, err)
	heldTo(t, closedHashes, "spheres alone", picture)
	world, eye = hall(t)
	picture, err = Sampled(world, eye, givenAsRays{thinLens(t)}, 0, width,
		height, side)
	mustDevice(t, err)
	heldTo(t, closedHashes, "a lens given as rays", picture)
}

// movedHashes are pictures the exposure moved on purpose: a thin lens
// with the shutter closed, whose rays the kernel now makes where the cpu
// made and sent them, within the exact tolerance of the old and not byte
// for byte (2026-11-12). They
// are held here as drawn since, so a later change to them is seen. The
// cpu tracer, which the proof path replays, is unchanged.
var movedHashes = map[string]string{
	"a thin lens in the kernel": "9a518d7103eee390978418f03f3e48b323adcc8f0514631bd906d33c82b84ce7",
}

func TestAClosedThinLensDrawsWhatItDrewWhenItMoved(t *testing.T) {
	const width, height, side = 96, 64, 2
	world, eye := hall(t)
	picture, err := Sampled(world, eye, thinLens(t), 0, width, height,
		side)
	mustDevice(t, err)
	heldTo(t, movedHashes, "a thin lens in the kernel", picture)
}
