// Package school supplies staging-time bounds and deterministic fish proxies
// for a school in layered absorbing water.
package school

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/slayer/vaults"
)

// Layer represents water from the preceding layer boundary to MaxZ, in
// meters. Extinction is a nonnegative absorption coefficient in inverse meters.
type Layer struct {
	MaxZ, Extinction float64
}

// Range encloses a nonnegative quantity, endpoints inclusive.
type Range struct {
	Min, Max float64
}

// Fish is the absorption proxy stored in each generated locket. Generated
// fish occupy disjoint interiors. Interpret each interval as half-open at
// its maximum so touching or degenerate boxes cannot add extinction.
type Fish struct {
	Bounds     maths.Box
	Extinction float64
}

// School describes the procedural defaults and the enclosing water. All
// coordinates are static in the school frame for the lifetime of a frame.
type School struct {
	scope          vaults.Scope
	version        string
	bounds         maths.Box
	count          int
	fishExtinction float64
	water          []Layer
}

// New requires the layers to cover the school box in strictly increasing
// Z order. Fish proxies each occupy the middle of a separate X interval.
func New(scope vaults.Scope, version string, bounds maths.Box, fishCount int, fishExtinction float64, water []Layer) (*School, error) {
	if scope.World == "" || version == "" || fishCount < 0 ||
		!nonnegative(fishExtinction) || len(water) == 0 || !positiveSpan(bounds.Min.X, bounds.Max.X) ||
		!positiveSpan(bounds.Min.Y, bounds.Max.Y) || !positiveSpan(bounds.Min.Z, bounds.Max.Z) {
		return nil, errors.New("invalid school recipe")
	}
	boundary := bounds.Min.Z
	for _, layer := range water {
		if !positiveSpan(boundary, layer.MaxZ) || layer.MaxZ > bounds.Max.Z || !nonnegative(layer.Extinction) {
			return nil, errors.New("invalid school water layer")
		}
		boundary = layer.MaxZ
	}
	if boundary != bounds.Max.Z {
		return nil, errors.New("school water layers must cover its bounds")
	}
	return &School{
		scope: scope, version: version, bounds: bounds, count: fishCount,
		fishExtinction: fishExtinction, water: append([]Layer(nil), water...),
	}, nil
}

// positiveSpan requires a strictly ordered interval with a finite width.
func positiveSpan(lo, hi float64) bool {
	return hi > lo && nonnegative(hi-lo)
}

// nonnegative reports whether a quantity is finite and at least zero.
func nonnegative(value float64) bool {
	return value >= 0 && !math.IsInf(value, 0)
}

// Bounds encloses all procedural defaults and water. Check that the frame
// has no overlay before using it to exclude a contribution.
func (s *School) Bounds() maths.Box { return s.bounds }

// Frame is the scope's loaded overlay for a single staging frame. Clean
// state can be evicted with Vault().Evict(). A new frame reloads edits.
type Frame struct {
	vault  *vaults.Vault
	school *School
}

// Open loads the overlay without materializing any fish.
func (s *School) Open(ctx context.Context, store vaults.Store) (*Frame, error) {
	v, err := vaults.Open(ctx, s.scope, s.version, schoolGenerator{s}, store)
	if err != nil {
		return nil, err
	}
	return &Frame{v, s}, nil
}

// Vault returns the frame's handle for opening or editing fish lockets.
func (f *Frame) Vault() *vaults.Vault { return f.vault }

// FishKey identifies a fish by its zero-based index under the school's path.
func FishKey(index int) string { return "fish-" + strconv.Itoa(index) }

type schoolGenerator struct{ *School }

// Generate enumerates the school’s seeded defaults in stable slot order.
func (g schoolGenerator) Generate(ctx context.Context, scope vaults.Scope, version string) ([]vaults.Entry, error) {
	var entries []vaults.Entry
	for index := 0; index < g.count; index++ {
		key := FishKey(index)
		state, _, err := g.LookupDefault(ctx, scope, version, key)
		if err != nil {
			return nil, err
		}
		entries = append(entries, vaults.Entry{Key: key, State: state})
	}
	return entries, nil
}

// LookupDefault resolves a single school slot without generating the full population.
func (g schoolGenerator) LookupDefault(ctx context.Context, scope vaults.Scope, version, key string) (vaults.TemporalState, bool, error) {
	if err := ctx.Err(); err != nil {
		return vaults.TemporalState{}, false, err
	}
	if len(key) < len("fish-0") || key[:len("fish-")] != "fish-" {
		return vaults.TemporalState{}, false, nil
	}
	index, err := strconv.Atoi(key[len("fish-"):])
	if err != nil || index < 0 || index >= g.count || FishKey(index) != key {
		return vaults.TemporalState{}, false, nil
	}

	value, err := json.Marshal(g.fishAt(scope, version, index))
	return vaults.TemporalState{Frame: scope.Parent, Value: value}, err == nil, err
}

// fishAt is the seeded default of one fish slot, made from nothing but
// its scope, the recipe version and its index.
func (s *School) fishAt(scope vaults.Scope, version string, index int) Fish {
	seed := vaults.GeneratorSeed(scope, FishKey(index), version)
	rng := rand.New(rand.NewPCG(seed, seed^0x589965cc75374cc3))
	x0 := mix(s.bounds.Min.X, s.bounds.Max.X, float64(index)/float64(s.count))
	x1 := mix(s.bounds.Min.X, s.bounds.Max.X, float64(index+1)/float64(s.count))
	y := .125 + .5*rng.Float64()
	z := .125 + .5*rng.Float64()
	return Fish{Bounds: maths.Box{
		Min: maths.V(mix(x0, x1, .25), mix(s.bounds.Min.Y, s.bounds.Max.Y, y), mix(s.bounds.Min.Z, s.bounds.Max.Z, z)),
		Max: maths.V(mix(x0, x1, .75), mix(s.bounds.Min.Y, s.bounds.Max.Y, y+.25), mix(s.bounds.Min.Z, s.bounds.Max.Z, z+.25)),
	}, Extinction: s.fishExtinction}
}

// mix interpolates a slot coordinate and clamps it to the authored interval.
func mix(lo, hi, fraction float64) float64 {
	return max(lo, min(hi, lo+(hi-lo)*fraction))
}
