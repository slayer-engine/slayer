package trace

import (
	"maps"
	"sync"
	"sync/atomic"
)

// maxInterned is how many distinct values one intern table keeps. A render
// reaches few distinct states: lamps times hands times portal depth. Past
// the cap a value is allocated as it was before the table, and counted.
const maxInterned = 4096

// interned maps a comparable value to its one canonical pointer, so every
// ray that reaches the same value holds the same immutable object.
//
// It is an immutable map behind an atomic pointer, copied on each first
// sight. A hit is an atomic load and a map read: no lock and no
// allocation, which a sync.Map cannot give, as its key boxes the value.
//
// A first sight takes the mutex, rechecks, and publishes a longer copy,
// so two workers reaching one new value still end with one pointer.
type interned[V comparable] struct {
	kept atomic.Pointer[map[V]*V]
	mu   sync.Mutex
	// overflow is how many values were asked for past the cap and so
	// allocated on their own.
	overflow atomic.Int64
}

// of is the canonical pointer for value. It never returns nil.
func (table *interned[V]) of(value V) *V {
	if kept := table.kept.Load(); kept != nil {
		if found, ok := (*kept)[value]; ok {
			return found
		}
	}
	return table.first(value)
}

// first is of's slow path: the value was not in the published map.
func (table *interned[V]) first(value V) *V {
	table.mu.Lock()
	defer table.mu.Unlock()
	var old map[V]*V
	if kept := table.kept.Load(); kept != nil {
		old = *kept
	}
	if found, ok := old[value]; ok {
		return found
	}
	if len(old) >= maxInterned {
		table.overflow.Add(1)
		return &value
	}
	grown := make(map[V]*V, len(old)+1)
	maps.Copy(grown, old)
	grown[value] = &value
	table.kept.Store(&grown)
	return &value
}

// stateTable is a render's intern tables for ray states and for the
// portal entries inside them. A state holds its entry by pointer, so the
// entries are shared too or equal states would never compare equal.
type stateTable struct {
	states  interned[rayState]
	entries interned[portalEntry]
}

// state is the canonical pointer for a state; a nil table allocates one.
func (t *stateTable) state(next rayState) *rayState {
	if t == nil {
		// A copy, so the parameter itself stays off the heap.
		fresh := next
		return &fresh
	}
	return t.states.of(next)
}

// entry is the canonical pointer for a portal entry; a nil table
// allocates one.
func (t *stateTable) entry(next portalEntry) *portalEntry {
	if t == nil {
		fresh := next
		return &fresh
	}
	return t.entries.of(next)
}

// table is the staged scene's intern table, or nil when it has no paint.
func (s *staged) table() *stateTable {
	if s.prepared == nil {
		return nil
	}
	return &s.prepared.states
}
