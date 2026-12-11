package trace

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/trace/extant"
)

func TestPrimaryRayState(t *testing.T) {
	seen, err := newView(thing.NewWorld(), maths.Subspace{}, nil, 0, 2, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	var asked look
	seen.start(&asked)
	if got := asked.state.value(); got != (rayState{extant: extant.Ray3D}) {
		t.Fatalf("default primary state = %+v", got)
	}
	seen.state = &rayState{world: 3, extant: extant.Voxel, hands: [maxHands]HandID{5, 4}, stacked: 2, depth: 1}
	fine, err := seen.fine().withInitialMedia([]InitialMedium{{Index: 1.3}})
	if err != nil {
		t.Fatal(err)
	}
	fine.start(&asked)
	if asked.state != seen.state || asked.holding != 1 || asked.inside[0].index != 1.3 {
		t.Fatalf("primary state = %+v, media = %v", asked.state, asked.inside[:asked.holding])
	}
}

func TestRayStateCopiesOnlyOnChange(t *testing.T) {
	var primary look
	plain := primary.state.value()
	if primary.withState(plain).state != nil {
		t.Fatal("default look acquired explicit state")
	}
	parent := primary.withState(rayState{world: 2, depth: 1})
	sibling := parent.mirrored(alongZ)
	if sibling.withState(parent.state.value()).state != parent.state {
		t.Fatal("unchanged sibling did not share inherited state")
	}
	cleared := sibling.withState(plain)
	if cleared.state != nil || sibling.state.value() != (rayState{world: 2, depth: 1}) {
		t.Fatal("returning to the default did not detach the changed leg")
	}
}

func TestRayStateIsInheritedByEachLeg(t *testing.T) {
	state := rayState{world: 6, extant: extant.Voxel, hands: [maxHands]HandID{3, 7}, stacked: 2, depth: 4}
	primary := look{state: &state, ray: alongZ}
	glass := &thing.Material{Index: 1.5}
	inside := primary.passed(alongZ, glass, primary.meets(glass))
	for name, leg := range map[string]look{
		"mirrored":             primary.mirrored(alongZ),
		"entered":              inside,
		"exited":               inside.passed(alongZ, glass, inside.meets(glass)),
		"internally reflected": inside.turnedBack(alongZ),
		"march segment":        inside.along(alongZ, 2),
		"diffuse bounce":       primary.leg(alongZ, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if leg.state.value() != state {
				t.Fatalf("leg state = %+v, want %+v", leg.state, state)
			}
			next := leg.state.value()
			next.hands[0] = 9
			changed := leg.withState(next)
			if changed.state.value() != next {
				t.Fatalf("changed state = %+v, want %+v", changed.state, next)
			}
			if primary.state.value().hands[0] != 3 || inside.state.value().hands[0] != 3 || leg.state.value().hands[0] != 3 {
				t.Fatal("changing a leg's hands changed another look")
			}
			unchanged := changed
			unchanged.state = leg.state
			if unchanged != leg {
				t.Fatal("state transition changed other leg data")
			}
			next.hands[0]++
			if changed.state.value().hands[0] != 9 {
				t.Fatal("changed leg retained the caller's hand stack")
			}
		})
	}
}
