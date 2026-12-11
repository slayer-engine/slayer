package stage

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/elements/earth/terrain"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/scene/generate"
	"github.com/slayer-engine/slayer/set"
)

// reliefPatches stages the world’s authored local relief patches.
func reliefPatches(world *thing.World, said set.World, worn map[string]*thing.Material, shift maths.Vec) error {
	for _, patch := range said.ReliefPatches() {
		if err := reliefPatch(world, said, worn, patch, shift); err != nil {
			return fmt.Errorf("relief patch %s: %w", patch.Name(), err)
		}
	}
	return nil
}

// reliefPatch builds one relief mesh in its body frame using the named material.
func reliefPatch(world *thing.World, said set.World, worn map[string]*thing.Material, patch set.ReliefPatch, shift maths.Vec) error {
	material := worn[patch.Material()]
	if material == nil || material.Through != 0 || material.ClearMedium != nil || material.Glow != (maths.Light{}) {
		return fmt.Errorf("requires an opaque non-emitting material")
	}
	centre, err := said.AttachmentBodyCentre(patch.Body())
	if err != nil {
		return err
	}
	radius, stagedCentre, err := reliefRock(said, patch.Body(), shift, moved(centre, shift))
	if err != nil {
		return err
	}
	if math.Abs(patch.Radius()-radius) > .001 {
		return fmt.Errorf("sampled radius %.9g m differs from the staged sphere radius %.9g m", patch.Radius(), radius)
	}
	west, north, across, down, step := patch.Grid()
	samples, err := terrain.BuildWindow(west, north, across, down, step, func(column, row int) (float64, error) {
		return patch.Height(column, row), nil
	})
	if err != nil {
		return err
	}
	if got := fmt.Sprintf("%x", terrain.ReliefGridDigest(samples)); got != patch.GridDigest() {
		return fmt.Errorf("rendered height grid SHA-256 differs from the authored receipt")
	}
	surface, _, err := terrain.ReliefLandMesh(samples, patch.Radius())
	if err != nil {
		return err
	}
	basis := patch.Basis().Orientation()
	scale := 1 / said.Unit()
	if math.IsInf(scale, 0) || !(scale > 0) {
		return fmt.Errorf("invalid metre-to-world scale")
	}
	if loss := stagedCentre.Sub(moved(centre, shift)).Scale(said.Unit()).Len(); !(loss <= reliefToleranceMetres) {
		return fmt.Errorf("relief patch body centre differs from the attachment frame by more than one millimetre")
	}
	at, err := reliefFrame(stagedCentre, basis, radius, said.Unit())
	if err != nil {
		return err
	}
	if err := representableRelief(at, surface.Points()); err != nil {
		return err
	}
	part := world.Add(thing.Thing{Shape: surface, Material: material, Motion: thing.Still(at)})
	world.RecordAuthor(part, thing.AuthorRef{Collection: "scene.world.relief-patches", Name: patch.Name()})
	return nil
}

// reliefRock uses the same generated radius and shifted orbit as the staged rock.
func reliefRock(world set.World, name string, shift, centre maths.Vec) (float64, maths.Vec, error) {
	for _, authored := range world.Bodies() {
		if authored.Name() != name {
			continue
		}
		planet, generated := authored.Generated()
		if !generated {
			break
		}
		if authored.Circles() != "" {
			resolved, orbit, err := world.DropOrbit(authored, shift)
			if err != nil {
				return 0, maths.Vec{}, err
			}
			planet = resolved
			centre = orbit.At(0).Origin
		}
		model, err := generate.Make(planet)
		if err != nil {
			return 0, maths.Vec{}, err
		}
		if _, rock := model.Ground(); !rock {
			break
		}
		body, scale := dressed(authored, model, world)
		return body.Radius() * scale * world.Unit(), centre, nil
	}
	return 0, maths.Vec{}, fmt.Errorf("body %q must be a generated rock", name)
}

const reliefToleranceMetres = .001

// reliefFrame converts the patch’s metre coordinates to a chosen scene unit and centre.
func reliefFrame(centre maths.Vec, basis maths.Orientation, radius, unit float64) (maths.Subspace, error) {
	scale := 1 / unit
	anchorMetres := basis.Out(maths.V(0, radius, 0))
	origin := centre.Add(anchorMetres.Scale(scale))
	if loss := origin.Sub(centre).Scale(unit).Sub(anchorMetres).Len(); !(loss <= reliefToleranceMetres) {
		return maths.Subspace{}, fmt.Errorf("relief patch anchor loses more than one millimetre at this native world origin")
	}
	return maths.Subspace{Origin: origin, Orientation: basis, Scale: scale}, nil
}

// Check the selected native frame before a far global origin can round
// the sampled mesh away; CPU tests need the same metre geometry as local
// views. This is a representability check, not a ray-intersection bound.
func representableRelief(frame maths.Subspace, points []maths.Vec) error {
	for _, point := range points {
		if difference := frame.In(frame.Out(point)).Sub(point).Len(); !(difference <= reliefToleranceMetres) {
			return fmt.Errorf("relief patch coordinates lose more than one millimetre at this native world origin")
		}
	}
	return nil
}
