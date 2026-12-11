package hand

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/slayer/trace"
)

// kindGrid is the kind of the grid hand.
const kindGrid = "grid"

// unbuilt lists the paint media that are named but not built yet.
var unbuilt = []string{"acrylic", "gouache", "aerosol", "ink"}

// New binds a hand of a kind, with the named palette and a profile of
// numbers. An empty palette selects the kind's own chart. A kind that is
// known but not built gives an error saying so, and an unknown kind, an
// unknown palette, an unknown profile key or a value that is not finite
// is refused.
func New(kind, palette string, profile map[string]float64) (trace.Hand, error) {
	switch kind {
	case kindGrid:
		made, err := newGrid(palette, profile)
		if err != nil {
			return nil, err
		}
		return made, nil
	case kindWatercolor:
		made, err := newWatercolor(palette, profile)
		if err != nil {
			return nil, err
		}
		return made, nil
	case kindOil:
		made, err := newOil(palette, profile)
		if err != nil {
			return nil, err
		}
		return made, nil
	}
	if slices.Contains(unbuilt, kind) {
		return nil, fmt.Errorf("hand: %s is not built yet", kind)
	}
	return nil, fmt.Errorf("hand: unknown kind %q", kind)
}

// readProfile gives the values of a profile over the defaults of a kind.
// It refuses a key the defaults do not name and a value that is not
// finite, naming the first such key in alphabetical order.
func readProfile(
	profile, defaults map[string]float64,
) (map[string]float64, error) {
	values := make(map[string]float64, len(defaults))
	for key, value := range defaults {
		values[key] = value
	}
	keys := make([]string, 0, len(profile))
	for key := range profile {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if _, known := defaults[key]; !known {
			return nil, fmt.Errorf("hand: unknown profile key %q", key)
		}
		value := profile[key]
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("hand: profile key %q is not finite", key)
		}
		values[key] = value
	}
	return values, nil
}
