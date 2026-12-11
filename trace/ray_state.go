package trace

import "github.com/slayer-engine/scrith/trace/extant"

type HandID uint16

type WorldID uint16

const maxHands = 8

type rayState struct {
	portal  *portalEntry
	world   WorldID
	hands   [maxHands]HandID
	extant  extant.Kind
	stacked uint8
	depth   uint8
}

// value is the state held, or the default state when the pointer is nil.
func (state *rayState) value() rayState {
	if state == nil {
		return rayState{extant: extant.Ray3D}
	}
	return *state
}

// withState is the look in the next state, with no table to share it in.
func (seen look) withState(next rayState) look {
	return seen.withInterned(nil, next)
}

// withInterned is the look in the next state. States are immutable once
// made, and the table gives every ray that reaches one value the same
// pointer, so only the first ray to reach a state allocates it. The
// default state is a nil pointer and never touches the table.
func (seen look) withInterned(table *stateTable, next rayState) look {
	if next == (rayState{extant: extant.Ray3D}) {
		seen.state = nil
	} else if next != seen.state.value() {
		seen.state = table.state(next)
	}
	return seen
}
