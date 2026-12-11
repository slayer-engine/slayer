//go:build darwin && draw

package gpu

import (
	"image"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/trace"
	"github.com/slayer-engine/slayer/trace/hand"
)

// oilOn draws paintSpheres in the oil hand at a broken colour, on the CPU
// and on the GPU.
func oilOn(t *testing.T, broken float64) (cpu, device *frame.Frame, req trace.PaintRequest) {
	t.Helper()
	return oilOnWorld(t, paintSpheres(), broken)
}

// bandedSpheres is paintSpheres banded by latitude in the given paints.
func bandedSpheres(paints ...maths.Light) *thing.World {
	world := paintSpheres()
	for i := range world.Things {
		world.Things[i].Material.Texture = texture.Banded{Paints: paints}
	}
	return world
}

// oilOnWorld draws a world in the oil hand at a broken colour, on the CPU
// and on the GPU.
func oilOnWorld(t *testing.T, world *thing.World, broken float64) (cpu, device *frame.Frame, req trace.PaintRequest) {
	t.Helper()
	oil, err := hand.New("oil", "", map[string]float64{"broken": broken})
	if err != nil {
		t.Fatal(err)
	}
	conf := trace.Paint{Hands: []trace.HandSpec{{Name: "oil", Hand: oil}}, Stack: []trace.HandID{1}}
	req = trace.PaintRequest{World: world, Lens: film.Pinhole{}, Size: image.Pt(270, 240), RaysPerSide: 1}
	cpu, err = trace.RenderPaint(t.Context(), req, conf)
	if err != nil {
		t.Fatal(err)
	}
	device, _, err = PaintFrame(t.Context(), NativeMeshes, false, req, conf)
	if err != nil {
		t.Fatal(err)
	}
	return cpu, device, req
}

// TestGPUOilMatchesCPU holds the GPU's oil to the CPU's, as watercolor's
// is held, on four flat spheres with no texture and no air.
func TestGPUOilMatchesCPU(t *testing.T) {
	cpu, device, req := oilOn(t, 1)
	found := compare(cpu, device, req.Size.X, req.Size.Y)
	t.Logf("oil at broken 1, gpu against cpu: %+v", found)
	for _, problem := range findings(found, exact) {
		t.Error(problem)
	}
}

// TestGPUOilShowsBrokenColour holds that broken colour changes the GPU's
// picture as much as it changes the CPU's: the two draws at broken nought
// and one differ on the GPU by at least half what they differ on the CPU,
// and the CPU's differ at all.
func TestGPUOilShowsBrokenColour(t *testing.T) {
	cpuSmooth, deviceSmooth, req := oilOn(t, 0)
	cpuBroken, deviceBroken, _ := oilOn(t, 1)
	onCPU := compare(cpuSmooth, cpuBroken, req.Size.X, req.Size.Y)
	onGPU := compare(deviceSmooth, deviceBroken, req.Size.X, req.Size.Y)
	t.Logf("broken nought against one, cpu: %+v", onCPU)
	t.Logf("broken nought against one, gpu: %+v", onGPU)
	if onCPU.mean == 0 {
		t.Fatal("broken colour changes nothing on the cpu")
	}
	if onGPU.mean < onCPU.mean/2 {
		t.Errorf("broken colour moves the gpu's picture %.6f on average, the cpu's %.6f",
			onGPU.mean, onCPU.mean)
	}
}

// TestGPUOilShowsBrokenColourOnATexture is the same on textured spheres:
// sand and umber bands, and the same bands with the sand above one, as
// Caprica's texture says (1.26 to 1.43, 2026-12-07).
func TestGPUOilShowsBrokenColourOnATexture(t *testing.T) {
	for _, tc := range []struct {
		name string
		sand maths.Light
	}{{"sand", maths.RGB(.62, .42, .25)}, {"sand over one", maths.RGB(1.4, 1.0, .6)}} {
		umber := maths.RGB(.12, .08, .05)
		cpuSmooth, deviceSmooth, req := oilOnWorld(t, bandedSpheres(tc.sand, umber), 0)
		cpuBroken, deviceBroken, _ := oilOnWorld(t, bandedSpheres(tc.sand, umber), 1)
		onCPU := compare(cpuSmooth, cpuBroken, req.Size.X, req.Size.Y)
		onGPU := compare(deviceSmooth, deviceBroken, req.Size.X, req.Size.Y)
		parity := compare(cpuBroken, deviceBroken, req.Size.X, req.Size.Y)
		t.Logf("%s: broken nought against one, cpu mean %.4f largest %.4f; gpu mean %.4f largest %.4f; gpu against cpu %.6f",
			tc.name, onCPU.mean, onCPU.largest, onGPU.mean, onGPU.largest, parity.mean)
		if onCPU.mean == 0 || onGPU.mean < onCPU.mean/2 {
			t.Errorf("%s: broken colour moves the cpu's picture %.4f and the gpu's %.4f",
				tc.name, onCPU.mean, onGPU.mean)
		}
	}
}
