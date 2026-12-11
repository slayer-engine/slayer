// Package caprica adapts authored Caprica catalogue records to persistent
// vault scopes and the frame query. It stages metadata for inspection.
package caprica

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/slayer/set"
	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
	"github.com/slayer-engine/slayer/vaults/gadget"
	"github.com/slayer-engine/slayer/vaults/query"
)

// Payload describes one catalogue occurrence. Position and Radius use the
// set's native world units. A nil radius leaves visibility unknown. Orbit,
// when present, is relative to the state's elapsed scene tick. Scale is
// authored metadata. The named view controls this catalogue's traversal.
// For fish slots, Seed is a catalogue seed and RendererSeed is the
// authored seed of the complete Slayer school.
//
// AttachmentBody explicitly associates Position with the named body's
// world-aligned frame at the state tick for an orbital preview.
type Payload struct {
	Kind           string              `json:"kind"`
	Scale          vaults.Scale        `json:"scale,omitempty"`
	Selector       string              `json:"selector,omitempty"`
	Asset          authoring.AssetPath `json:"asset,omitempty"`
	Species        string              `json:"species,omitempty"`
	SchoolCount    int                 `json:"school_count,omitempty"`
	Seed           uint64              `json:"seed,omitempty"`
	RendererSeed   *uint64             `json:"renderer_seed,omitempty"`
	Roles          query.Role          `json:"roles,omitempty"`
	Position       *maths.Vec          `json:"position,omitempty"`
	AttachmentBody string              `json:"attachment_body,omitempty"`
	Radius         *float64            `json:"radius,omitempty"`
	Orbit          *thing.Orbit        `json:"orbit,omitempty"`
}

// Entry is an overlay-ready payload at an elapsed tick relative to the
// authored scene epoch. It can be written with Vault.Put and Vault.Commit.
func (p Payload) Entry(key string, at time.Duration) (vaults.Entry, error) {
	if p.Kind == "" {
		return vaults.Entry{}, fmt.Errorf("caprica: payload %q needs a kind", key)
	}
	value, err := json.Marshal(p)
	if err != nil {
		return vaults.Entry{}, fmt.Errorf("caprica: payload %q: %w", key, err)
	}
	return vaults.Entry{Key: key, State: vaults.TemporalState{Epoch: vaults.SceneTick(at), Value: value}}, nil
}

// positionAt returns a fixed position or evaluates the orbit at the requested time.
func (p Payload) positionAt(epoch int64, at time.Duration) *maths.Vec {
	if p.Orbit == nil {
		return p.Position
	}
	// A nanosecond duration can represent each endpoint while subtraction
	// overflows. Preserve exact elapsed ticks within the supported range.
	elapsed := int64(at) - epoch
	if (int64(at) < epoch) != (elapsed < 0) {
		return nil
	}
	position := p.Orbit.At(time.Duration(elapsed)).Origin
	return &position
}

type scopedEntity struct {
	key    string
	entity authoring.Entity
}

type scopedGenerator struct {
	key  string
	spec authoring.Generator
}

// Catalog opens scopes on demand. Each Select uses fresh overlay snapshots
// for the scopes it reaches. Independent scope commits can interleave with
// a query, so a query is not a multi-scope transaction.
type Catalog struct {
	world      string
	scene      set.Set
	setWorld   set.World
	store      vaults.Store
	cameras    map[string]authoring.Camera
	pins       map[string]string
	entityIDs  map[string]vaults.ID
	authored   map[string]authoring.Entity
	fixed      map[vaults.ID]bool
	parents    map[string]vaults.ID
	children   map[vaults.ID][]scopedEntity
	generators map[vaults.ID]scopedGenerator
}

// New validates an authored catalogue alongside its already read Slayer set.
func New(doc authoring.Document, scene set.Set, store vaults.Store) (*Catalog, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	sceneWorld, ok := scene.World()
	if !ok || store == nil {
		return nil, fmt.Errorf("caprica: catalogue needs a world set and vault store")
	}
	cat := &Catalog{
		world: doc.World, scene: scene, setWorld: sceneWorld, store: store,
		cameras: maps.Clone(doc.Cameras), pins: make(map[string]string),
		entityIDs: make(map[string]vaults.ID), parents: make(map[string]vaults.ID),
		authored: maps.Clone(doc.Entities), fixed: make(map[vaults.ID]bool),
		children: make(map[vaults.ID][]scopedEntity), generators: make(map[vaults.ID]scopedGenerator),
	}
	var identify func(string) vaults.ID
	identify = func(key string) vaults.ID {
		if key == "" {
			return ""
		}
		if id, existing := cat.entityIDs[key]; existing {
			return id
		}
		parent := identify(doc.Entities[key].Parent)
		id := vaults.Identify(cat.scope(parent), key)
		cat.parents[key] = parent
		cat.entityIDs[key] = id
		return id
	}
	for _, key := range slices.Sorted(maps.Keys(doc.Entities)) {
		identify(key)
		parent := cat.parents[key]
		cat.children[parent] = append(cat.children[parent], scopedEntity{key: key, entity: doc.Entities[key]})
		if owner := doc.Entities[key].Parent; owner != "" {
			for doc.Entities[owner].Parent != "" {
				owner = doc.Entities[owner].Parent
			}
			cat.fixed[cat.entityIDs[key]] = cat.orbitingEntity(owner)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(doc.Generators)) {
		spec := doc.Generators[name]
		const maxFishSlots = 5000
		if spec.Kind != "fish" || spec.Seed == nil || spec.Count == nil || *spec.Count == 0 || *spec.Count > maxFishSlots {
			return nil, fmt.Errorf("caprica: generator %q needs kind fish, a seed, and 1 to %d slots", name, maxFishSlots)
		}
		parent := identify(spec.Parent)
		if _, exists := cat.generators[parent]; exists {
			return nil, fmt.Errorf("caprica: scope %q has more than one generator", spec.Parent)
		}
		seed, count := *spec.Seed, *spec.Count
		spec.Seed, spec.Count = &seed, &count
		cat.generators[parent] = scopedGenerator{key: name, spec: spec}
	}
	names := scene.Cameras()
	for name, camera := range cat.cameras {
		if !slices.Contains(names, camera.Name) {
			return nil, fmt.Errorf("caprica: view %q names absent set camera %q", name, camera.Name)
		}
		camera.Anchor = slices.Clone(camera.Anchor)
		camera.Dependencies = slices.Clone(camera.Dependencies)
		cat.cameras[name] = camera
	}
	for name, pin := range doc.Pins {
		cat.pins[name] = pin.Entity
	}
	return cat, nil
}

// scope pairs the catalogue’s world with the given parent.
func (cat *Catalog) scope(parent vaults.ID) vaults.Scope {
	return vaults.Scope{World: cat.world, Parent: parent}
}

// OpenScope loads one editable overlay. An empty parent is the world root.
func (cat *Catalog) OpenScope(ctx context.Context, parent vaults.ID) (*vaults.Vault, error) {
	version := "caprica-catalogue-v1"
	if generator, ok := cat.generators[parent]; ok {
		version = generator.spec.Version
	}
	return vaults.Open(ctx, cat.scope(parent), version, cat, cat.store)
}

// ID resolves an authored key to its stable scope-derived identity.
func (cat *Catalog) ID(key string) (vaults.ID, bool) {
	id, found := cat.entityIDs[key]
	return id, found
}

// OpenGadget opens the assembly named by a local gadget catalogue entity.
// Its revision is the set reader's digest of the recipe and dependencies.
func (cat *Catalog) OpenGadget(ctx context.Context, key string) (*gadget.Locket, error) {
	if _, found := cat.authored[key]; !found {
		return nil, fmt.Errorf("catalogue entity %q is not a gadget", key)
	}
	handle, err := cat.OpenScope(ctx, cat.parents[key])
	if err != nil {
		return nil, err
	}
	child, found, err := handle.Lookup(ctx, key)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("catalogue gadget %q is absent", key)
	}
	var entity Payload
	if err := json.Unmarshal(child.State.Value, &entity); err != nil {
		return nil, fmt.Errorf("decode gadget %q: %w", key, err)
	}
	if entity.Kind != "gadget" || entity.Selector == "" {
		return nil, fmt.Errorf("catalogue entity %q is not a gadget", key)
	}
	for _, actor := range cat.scene.Things() {
		if actor.Name() != entity.Selector {
			continue
		}
		recipe, found := cat.scene.Recipe(actor.Recipe())
		if !found || recipe.Kind() != manufacture.GadgetAssemblyKind || actor.Body() != "" {
			return nil, fmt.Errorf("catalogue entity %q needs a local gadget assembly", key)
		}
		kind, err := recipe.Construction()
		if err != nil {
			return nil, err
		}
		provider, err := manufacture.GadgetAssemblyProvider(*kind)
		if err != nil {
			return nil, err
		}
		return gadget.Open(ctx, cat.scope(cat.entityIDs[key]), recipe.Digest(), cat.store, provider)
	}
	return nil, fmt.Errorf("catalogue gadget %q has no actor %q", key, entity.Selector)
}

// CommitPin materializes the current value of a named authored pin in its
// overlay. A stored tombstone stays authoritative.
func (cat *Catalog) CommitPin(ctx context.Context, name string) (vaults.ID, error) {
	key, found := cat.pins[name]
	if !found {
		return "", fmt.Errorf("caprica: no pin %q", name)
	}
	handle, err := cat.OpenScope(ctx, cat.parents[key])
	if err != nil {
		return "", err
	}
	child, present, err := handle.Lookup(ctx, key)
	if err != nil {
		return "", err
	}
	if !present {
		return "", fmt.Errorf("caprica: pin %q refers to hidden entity %q", name, key)
	}
	if !child.Procedural {
		return child.ID, nil
	}
	if err := handle.Put(child.Entry); err != nil {
		return "", err
	}
	if err := handle.Commit(ctx); err != nil {
		return "", err
	}
	return child.ID, nil
}

// Generate produces defaults for a procedural parent in the catalogue’s own world.
func (cat *Catalog) Generate(ctx context.Context, scope vaults.Scope, version string) ([]vaults.Entry, error) {
	if scope.World != cat.world {
		return nil, fmt.Errorf("caprica: generator received foreign world %q", scope.World)
	}
	entities := cat.children[scope.Parent]
	entries := make([]vaults.Entry, 0, len(entities))
	for _, definition := range entities {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		payload, err := cat.payload(definition)
		if err != nil {
			return nil, err
		}
		entry, err := payload.Entry(definition.key, 0)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if generator, ok := cat.generators[scope.Parent]; ok {
		return cat.addGenerated(ctx, entries, scope.Parent, generator, version)
	}
	return entries, nil
}
