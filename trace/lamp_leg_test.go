package trace

import (
	"image"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/render/frame"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

// legSize is the frame the lamp leg checks draw, in pixels.
var legSize = image.Pt(96, 64) // picked: a mirror and floor with room

// legRays is the rays per pixel side of the lamp leg checks.
const legRays = 2 // picked: the least that averages

// legWorld is a diffuse floor and a mirror ball under a spot and a
// flood. The spot carries carries, or nothing when carries is nil.
func legWorld(carries *film.Carries) *thing.World {
	const (
		radius   = 0.9 // picked: a ball that fills much of the frame
		strength = 30  // picked: the spot's strength, as the proof's
		cone     = .9  // picked: wide enough to light the ball and floor
		flood    = .05 // picked: dim fill, so the spot decides the look
	)
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: shape.Plane{}, Material: matte})
	world.Add(thing.Thing{Shape: shape.Sphere{Radius: radius},
		Motion: resting(maths.V(0, radius, 0)), Material: &thing.Material{Gloss: 1}})
	at := maths.V(-1.8, 2.8, 1.5)
	var spot film.Emitter = film.Spot{At: at, Strength: maths.Grey(strength),
		Aim: maths.V(0, .4, 0).Sub(at).Unit(), Cone: cone}
	if carries != nil {
		spot = film.Carry(spot, *carries)
	}
	world.Lamp(spot)
	world.Lamp(film.Flood{Strength: maths.Grey(flood)})
	return world
}

// legPaint is two hands under the stack's base, the second of them
// painting every ray when every is true.
func legPaint(every bool) Paint {
	return Paint{Stack: []HandID{1}, Hands: []HandSpec{
		{Name: "base", Hand: lampProofFilm{maths.RGB(.1, .2, .7), .8}},
		{Name: "top", Hand: lampProofFilm{maths.RGB(1, .1, .05), .8}, AllRays: every}}}
}

// legDraw is the leg world through RenderPaint with conf.
func legDraw(t testing.TB, carries *film.Carries, conf Paint) *frame.Frame {
	t.Helper()
	request := PaintRequest{World: legWorld(carries),
		Eye:  lookingAt(maths.V(0, 2.2, 5), maths.V(0, .5, 0)),
		Lens: film.Pinhole{Wide: standingWide}, Size: legSize, RaysPerSide: legRays}
	drawn, err := RenderPaint(t.Context(), request, conf)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// legSkipping draws like legDraw, with the skip on or off.
func legSkipping(t testing.TB, skip bool, carries *film.Carries, conf Paint) *frame.Frame {
	t.Helper()
	conf.lampEveryLeg = !skip
	return legDraw(t, carries, conf)
}

// TestLampLegSkipPrimaryOnlyIsBitForBit draws a carrying lamp with a
// primary-only hand, skipping and not, and wants the same frame.
func TestLampLegSkipPrimaryOnlyIsBitForBit(t *testing.T) {
	t.Parallel()
	name := "top"
	carries := &film.Carries{Hand: &name}
	conf := legPaint(false)
	plain := legSkipping(t, true, nil, conf)
	kept := legSkipping(t, false, carries, conf)
	skipped := legSkipping(t, true, carries, conf)
	if at := standingSame(kept, skipped); at >= 0 {
		t.Fatal("skipping changed pixel", at)
	}
	if standingSame(plain, kept) < 0 {
		t.Fatal("the lamp's hand changed nothing, so the check shows nothing")
	}
}

// TestLampLegSkipStillRunsForEveryRayHand is the anti-test: a hand that
// paints every ray keeps lampAt on later legs, and shows in the picture.
func TestLampLegSkipStillRunsForEveryRayHand(t *testing.T) {
	t.Parallel()
	name := "top"
	carries := &film.Carries{Hand: &name}
	every := legPaint(true)
	primary := legPaint(false)
	plain := legSkipping(t, true, nil, every)
	skipped := legSkipping(t, true, carries, every)
	if at := standingSame(legSkipping(t, false, carries, every), skipped); at >= 0 {
		t.Fatal("skipping changed pixel", at)
	}
	if standingSame(plain, skipped) < 0 {
		t.Fatal("no difference from the version without the lamp")
	}
	if standingSame(legSkipping(t, true, carries, primary), skipped) < 0 {
		t.Fatal("an every-ray hand painted no more than a primary one")
	}
}

// replacePaint holds an every-ray job hand under the stack's base and
// a primary-only hand for a lamp to carry.
func replacePaint() Paint {
	return Paint{Stack: []HandID{1}, Hands: []HandSpec{
		{Name: "base", Hand: lampProofFilm{maths.RGB(.1, .2, .7), .8}, AllRays: true},
		{Name: "top", Hand: lampProofFilm{maths.RGB(1, .1, .05), .8}}}}
}

// TestLampLegSkipReplaceIsBitForBit draws a lamp that replaces the
// stack with a primary-only hand, over a job hand that paints every
// ray, skipping and not, and wants the same frame. The anti-test is
// that the lamp is seen: without it the frame differs.
func TestLampLegSkipReplaceIsBitForBit(t *testing.T) {
	t.Parallel()
	name := "top"
	carries := &film.Carries{Hand: &name, Stack: extant.StackReplace}
	conf := replacePaint()
	plain := legSkipping(t, true, nil, conf)
	kept := legSkipping(t, false, carries, conf)
	skipped := legSkipping(t, true, carries, conf)
	if at := standingSame(kept, skipped); at >= 0 {
		t.Fatal("skipping changed pixel", at)
	}
	if standingSame(plain, kept) < 0 {
		t.Fatal("the replacing lamp changed nothing, so the check shows nothing")
	}
}

// TestLampLegSkipStillRunsForTheVoxelExtant is the second anti-test: a
// lamp carrying the voxel extant is never settled on a later leg.
func TestLampLegSkipStillRunsForTheVoxelExtant(t *testing.T) {
	t.Parallel()
	kind := extant.Voxel
	carries := &film.Carries{Extant: &kind}
	conf := Paint{VoxelCell: .3} // picked: coarse, so the cells show
	draw := func(skip bool, carries *film.Carries) *frame.Frame {
		conf.lampEveryLeg = !skip
		world := legWorld(carries)
		world.Things = world.Things[1:] // a voxel cannot cast a plane
		request := PaintRequest{World: world,
			Eye:  lookingAt(maths.V(0, 2.2, 5), maths.V(0, .5, 0)),
			Lens: film.Pinhole{Wide: standingWide}, Size: legSize, RaysPerSide: legRays}
		drawn, err := RenderPaint(t.Context(), request, conf)
		if err != nil {
			t.Fatal(err)
		}
		return drawn
	}
	plain := draw(true, nil)
	skipped := draw(true, carries)
	if at := standingSame(draw(false, carries), skipped); at >= 0 {
		t.Fatal("skipping changed pixel", at)
	}
	if standingSame(plain, skipped) < 0 {
		t.Fatal("no difference from the version without the lamp")
	}
	state := unwrapLamps(legWorld(carries).Lamps)
	if err := state.resolve(nil, false); err != nil || state.primaryOnly {
		t.Fatal("voxel lamp counted primary only", err)
	}
}

// TestLampStatesSettled checks what resolve and settled decide.
func TestLampStatesSettled(t *testing.T) {
	t.Parallel()
	name := "top"
	for _, every := range []bool{false, true} {
		state := unwrapLamps(legWorld(&film.Carries{Hand: &name}).Lamps)
		if err := state.resolve(legPaint(every).Hands, false); err != nil {
			t.Fatal(err)
		}
		if state.primaryOnly == every {
			t.Fatal("primary only is", state.primaryOnly, "for every ray", every)
		}
		later := look{onward: true}
		if state.settled(later) == every {
			t.Fatal("later leg settled is", state.settled(later), every)
		}
		if state.settled(look{}) {
			t.Fatal("the eye's own ray settled without the hand held")
		}
		held := look{state: &rayState{hands: [maxHands]HandID{1, 2}, stacked: 2}}
		if !state.settled(held) {
			t.Fatal("a ray that holds the hand is not settled")
		}
	}
	replacing := unwrapLamps(legWorld(&film.Carries{Hand: &name,
		Stack: extant.StackReplace}).Lamps)
	if err := replacing.resolve(legPaint(false).Hands, false); err != nil {
		t.Fatal(err)
	}
	if replacing.primaryOnly || replacing.settled(look{onward: true}) {
		t.Fatal("a replacing lamp counted primary only")
	}
	bothHeld := look{state: &rayState{hands: [maxHands]HandID{1, 2}, stacked: 2}}
	if replacing.settled(bothHeld) {
		t.Fatal("a replacing lamp settled on a ray that holds its hand")
	}
	state := unwrapLamps(legWorld(&film.Carries{Hand: &name, Accrue: true}).Lamps)
	if err := state.resolve(legPaint(false).Hands, false); err != nil {
		t.Fatal(err)
	}
	held := look{state: &rayState{hands: [maxHands]HandID{2}, stacked: 1}}
	if state.settled(held) {
		t.Fatal("an accruing lamp settled on a ray that holds its hand")
	}
}

// TestLampStatesEveryLegNeverSettles checks that the per-render
// everyLeg option turns the skip off and touches no other state.
func TestLampStatesEveryLegNeverSettles(t *testing.T) {
	t.Parallel()
	name := "top"
	kept := unwrapLamps(legWorld(&film.Carries{Hand: &name}).Lamps)
	skipped := unwrapLamps(legWorld(&film.Carries{Hand: &name}).Lamps)
	hands := legPaint(false).Hands
	if kept.resolve(hands, true) != nil || skipped.resolve(hands, false) != nil {
		t.Fatal("resolve failed")
	}
	later := look{onward: true}
	if kept.settled(later) || !skipped.settled(later) {
		t.Fatal("everyLeg did not decide the skip for its own states only")
	}
}

// BenchmarkLampLegs draws the leg world, a carrying lamp with a primary
// hand, a mirror and a diffuse floor, with the lamp leg skip on and off.
func BenchmarkLampLegs(b *testing.B) {
	name := "top"
	carries := &film.Carries{Hand: &name}
	conf := legPaint(false)
	for _, skip := range []bool{false, true} {
		label := "before"
		if skip {
			label = "after"
		}
		b.Run(label, func(b *testing.B) {
			conf.lampEveryLeg = !skip
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				legDraw(b, carries, conf)
			}
		})
	}
}
