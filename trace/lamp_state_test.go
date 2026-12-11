package trace

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

func lampCoverage(s *staged, p, n maths.Vec) int {
	count := 0
	for i := range 128 {
		if s.chooseLamp(look{seed: 572, parts: 128, part: i}, p, n) != nil {
			count++
		}
	}
	return count
}

func TestPoweredLampShareAndSoftEdge(t *testing.T) {
	name := "oil"
	w := thing.NewWorld()
	spot := film.Spot{At: maths.Up, Aim: maths.Up.Neg(), Strength: maths.Grey(math.Pi), Cone: .6}
	build := func(soft float64) *staged {
		spot.Soft = soft
		w.Lamps = []thing.Lamp{film.Carry(spot, film.Carries{Hand: &name})}
		return stage(w, 0)
	}
	edge := maths.V(math.Tan(.5), 0, 0)
	hard := build(0)
	soft := build(.2)
	if lampCoverage(hard, edge, maths.Up) != 128 || lampCoverage(soft, edge, maths.Up) != 64 || lampCoverage(soft, maths.V(1, 0, 0), maths.Up) != 0 {
		t.Fatal("cone did not select full, half and no samples")
	}
	w.Lamp(film.Flood{Strength: maths.Grey(3)})
	lit := stage(w, 0)
	if n := lampCoverage(lit, maths.Vec{}, maths.Up); n != 32 {
		t.Fatal("direct light share", n)
	}
	w.Add(thing.Thing{Shape: shape.Sphere{Radius: .1}, Motion: resting(maths.V(0, .5, 0))})
	if n := lampCoverage(stage(w, 0), maths.Vec{}, maths.Up); n != 0 {
		t.Fatal("paint entered umbra", n)
	}
}

func TestPoweredLampBouncedReach(t *testing.T) {
	name := "oil"
	world := whiteRoom(t, true, true, 1)
	sun := world.Lamps[0]
	ray := maths.NewRay(roomMiddle, ceilingPoint.Sub(roomMiddle).Unit())
	seen := look{ray: ray, shifted: true, parts: 1}
	count := func(reach film.Reach) int {
		world.Lamps[0] = film.Carry(sun, film.Carries{Hand: &name, Reach: reach})
		s := stage(world, 0)
		met, ok := s.crowd.first(ray, 0)
		if !ok {
			t.Fatal("no ceiling")
		}
		p := ray.Point(met.dist)
		n := met.normal(p, ray.Dir)
		selected := 0
		for i := range 64 {
			seen.seed = uint32(i)
			if s.chooseLamp(seen, p, n) != nil {
				selected++
			}
		}
		return selected
	}
	if direct, bounced := count(film.ReachDirect), count(film.ReachBounced); direct != 0 || bounced == 0 {
		t.Fatalf("ceiling: direct %d bounced %d", direct, bounced)
	}
	world.Bounces = 0
	if n := count(film.ReachBounced); n != 0 {
		t.Fatal("disabled diffuse transport painted ceiling", n)
	}
}

func TestPoweredLampPushReplaceAndValidation(t *testing.T) {
	name := "oil"
	seen := look{state: &rayState{hands: [maxHands]HandID{3}, stacked: 1}}
	s := new(staged)
	for _, stack := range []extant.Stacking{extant.StackPush, extant.StackReplace} {
		source := stateLamp{Carries: film.Carries{Hand: &name, Stack: stack}, hand: 2}
		got := s.applyLamp(seen, &source).state
		if stack == extant.StackPush && (got.stacked != 2 || got.hands[0] != 3 || got.hands[1] != 2) || stack == extant.StackReplace && (got.stacked != 1 || got.hands[0] != 2) {
			t.Fatal(got)
		}
		if seen.state.stacked != 1 || seen.state.hands[0] != 3 {
			t.Fatal("mutated caller")
		}
	}
	w := thing.NewWorld()
	w.Lamp(film.Carry(fill, film.Carries{Hand: &name}))
	state := stage(w, 0).lampStates
	if state.resolve([]HandSpec{{Name: "sand"}}, false) == nil {
		t.Fatal("accepted unknown hand")
	}
}

// litBounces applies the lamp at each of bounces lit hits, one after
// another, and returns the ray state at the end.
func litBounces(s *staged, lamp *stateLamp, bounces int) rayState {
	seen := look{state: &rayState{}}
	for range bounces {
		seen = s.applyLamp(seen, lamp)
	}
	return seen.state.value()
}

func TestLampHandOnceWithoutAccrue(t *testing.T) {
	name := "oil"
	source := stateLamp{Carries: film.Carries{Hand: &name}, hand: 2}
	got := litBounces(new(staged), &source, 3)
	if got.stacked != 1 || got.hands[0] != 2 {
		t.Fatal(got)
	}
	under := look{state: &rayState{hands: [maxHands]HandID{1, 2}, stacked: 2}}
	if kept := new(staged).applyLamp(under, &source).state.value(); kept.stacked != 2 {
		t.Fatal("pushed a hand already in the stack", kept)
	}
}

func TestLampHandEveryHitWithAccrue(t *testing.T) {
	name := "oil"
	source := stateLamp{Carries: film.Carries{Hand: &name, Accrue: true}, hand: 2}
	got := litBounces(new(staged), &source, 3)
	if got.stacked != 3 || got.hands[0] != 2 || got.hands[1] != 2 || got.hands[2] != 2 {
		t.Fatal(got)
	}
}

func TestLampFullStackUnderAccrueIsNotInvalid(t *testing.T) {
	name := "oil"
	source := stateLamp{Carries: film.Carries{Hand: &name, Accrue: true}, hand: 2}
	s := &staged{prepared: new(preparedPaint)}
	got := litBounces(s, &source, maxHands+2)
	if got.stacked != maxHands || s.prepared.fault.Load() != nil {
		t.Fatal(got, s.prepared.fault.Load())
	}
}

func TestLampReplaceStillReplacesWithAccrue(t *testing.T) {
	name := "oil"
	for _, accrue := range []bool{false, true} {
		source := stateLamp{Carries: film.Carries{Hand: &name, Stack: extant.StackReplace, Accrue: accrue}, hand: 2}
		under := look{state: &rayState{hands: [maxHands]HandID{2, 3}, stacked: 2}}
		got := new(staged).applyLamp(under, &source).state.value()
		if got.stacked != 1 || got.hands[0] != 2 {
			t.Fatal(accrue, got)
		}
	}
}

func TestPoweredLampVoxelInterval(t *testing.T) {
	spot := film.Spot{Aim: maths.V(0, 0, 1), Cone: math.Pi / 4}
	ray := maths.NewRay(maths.V(-5, 0, 2), maths.V(1, 0, 0))
	a, b, ok := lampInterval(spot, ray, 0, 10)
	if !ok || math.Abs(a-3) > 1e-10 || math.Abs(b-7) > 1e-10 {
		t.Fatalf("cone interval [%g,%g] %v", a, b, ok)
	}
	ray.At.Z = -2
	if _, _, ok := lampInterval(spot, ray, 0, 10); ok {
		t.Fatal("searched cone behind lamp")
	}
}
