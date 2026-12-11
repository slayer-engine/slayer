package vaults

import "encoding/json"

// SceneTick is a signed tick relative to an authored scene epoch. The world
// supplies the epoch and tick duration.
type SceneTick int64

// TemporalState holds caller-defined state at an authored scene tick. Frame
// identifies the entity whose local reference frame the value uses. An
// empty Frame uses the world's reference frame. Vaults stores these fields
// without converting coordinates, advancing state or modeling causality.
type TemporalState struct {
	Epoch SceneTick
	Frame ID
	Value json.RawMessage
}
