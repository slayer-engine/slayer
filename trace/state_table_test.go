package trace

import (
	"sync"
	"testing"
)

// TestRaysReachingOneStateShareOnePointer checks that two looks that
// arrive at the same state, one after the other and from many workers at
// once, hold the same pointer, and that the default state stays nil.
func TestRaysReachingOneStateShareOnePointer(t *testing.T) {
	var table stateTable
	var first, second look
	next := rayState{world: 2, depth: 1}
	a := first.withInterned(&table, next)
	b := second.withInterned(&table, next)
	if a.state == nil || a.state != b.state {
		t.Fatalf("pointers %p and %p, want one shared", a.state, b.state)
	}
	if first.withInterned(&table, first.state.value()).state != nil {
		t.Fatal("the default state took a pointer")
	}
	const workers = 16
	got := make([]*rayState, workers)
	var group sync.WaitGroup
	for i := range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			var own look
			got[i] = own.withInterned(&table, rayState{world: 9}).state
		}()
	}
	group.Wait()
	for _, pointer := range got {
		if pointer != got[0] {
			t.Fatal("workers reaching one state got different pointers")
		}
	}
}

// TestInternPastTheCapStillRenders checks that past the cap a state is
// still returned, equal in value, and counted as an overflow.
func TestInternPastTheCapStillRenders(t *testing.T) {
	var table stateTable
	for i := range maxInterned {
		table.state(rayState{world: WorldID(i + 1)})
	}
	extra := rayState{world: WorldID(maxInterned + 1)}
	first, second := table.state(extra), table.state(extra)
	if *first != extra || *second != extra {
		t.Fatal("an overflow state changed its value")
	}
	if first == second {
		t.Fatal("an overflow state was kept past the cap")
	}
	if table.states.overflow.Load() != 2 {
		t.Fatalf("overflow = %d, want 2", table.states.overflow.Load())
	}
}
