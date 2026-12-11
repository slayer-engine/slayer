// Package vaults combines procedural children with a scope's durable edits.
package vaults

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"unicode/utf8"
)

var (
	// ErrConflict reports that another writer committed the scope since it was loaded.
	ErrConflict = errors.New("vault revision changed")
	// ErrCommitUncertain reports that the store could not determine whether the
	// requested overlay became durable. Reload and reconcile before writing again.
	ErrCommitUncertain = errors.New("vault commit outcome is uncertain")
	// ErrDirty reports that eviction would discard uncommitted edits.
	ErrDirty = errors.New("vault has uncommitted edits")
	// ErrEvicted reports an operation on a vault that has been evicted.
	ErrEvicted = errors.New("vault has been evicted")
)

// ID is the stable identity of a child.
type ID string

// Scope is the set of direct children of Parent in World. An empty Parent
// denotes the world root. A child ID can become the parent of another scope.
type Scope struct {
	World  string
	Parent ID
}

// Identify derives an ID from the exact world, parent and key bytes.
// Generator versions, temporal state and iteration order do not enter identity.
func Identify(scope Scope, key string) ID {
	return ID(hex.EncodeToString(hashTuple("slayer-vault-child-v1", scope.World, string(scope.Parent), key)))
}

// GeneratorSeed derives a deterministic 64-bit seed for a generator key in a
// scope at the given implementation version. The first eight bytes of the
// domain-separated SHA-256 digest are interpreted in big-endian order.
func GeneratorSeed(scope Scope, key, version string) uint64 {
	return binary.BigEndian.Uint64(hashTuple("slayer-vault-generator-seed-v1", scope.World, string(scope.Parent), key, version))
}

// hashTuple hashes a domain and length-delimited components to distinguish tuple boundaries.
func hashTuple(domain string, parts ...string) []byte {
	hash := sha256.New()
	hash.Write([]byte(domain))
	for _, part := range parts {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(part)))
		hash.Write(size[:])
		hash.Write([]byte(part))
	}
	return hash.Sum(nil)
}

// Entry supplies state for a key within a scope.
type Entry struct {
	Key   string
	State TemporalState
}

// Child is a visible entry with its derived ID and its source.
type Child struct {
	ID ID
	Entry
	Procedural bool
}

// Record is a durable replacement or a tombstone for a child key. A
// tombstone continues to mask its key when the generator version changes.
type Record struct {
	State     TemporalState
	Tombstone bool
}

// Snapshot is the durable overlay. An absent scope has an empty revision and
// no records. Generated defaults are never persisted in this overlay.
type Snapshot struct {
	Revision string
	Records  map[string]Record
}

// Generator computes one scope's direct defaults from its input. Implementations
// must return unique keys and deterministic state for the same scope and version.
// Generate may be retried after an error.
type Generator interface {
	Generate(ctx context.Context, scope Scope, version string) ([]Entry, error)
}

// DirectGenerator optionally computes one default without listing the scope.
// LookupDefault must agree with Generate for the same scope, version and key.
type DirectGenerator interface {
	Generator
	LookupDefault(ctx context.Context, scope Scope, version, key string) (TemporalState, bool, error)
}

// Store loads a scope and atomically replaces its overlay only if the current
// revision matches expectedRevision. Commit must return ErrConflict (possibly
// wrapped) on mismatch. Each successful commit returns a fresh nonempty
// revision. If an error leaves the outcome unknown, Commit must return
// ErrCommitUncertain (possibly wrapped) and an empty revision. Other errors
// guarantee that the attempted write did not change the stored overlay.
//
// Stores must support concurrent calls from separate vault handles.
type Store interface {
	Load(ctx context.Context, scope Scope) (Snapshot, error)
	Commit(ctx context.Context, scope Scope, expectedRevision string, records map[string]Record) (newRevision string, err error)
}

// Vault is a handle on one scope. Calls on a handle are serialized, including
// calls to its Store and Generator, which must not reenter the handle.
type Vault struct {
	mu        sync.Mutex
	scope     Scope
	version   string
	generator Generator
	store     Store
	revision  string
	records   map[string]Record
	defaults  map[string]TemporalState
	points    map[string]TemporalState
	dirty     bool
	evicted   bool
	commitErr error
}

// Open loads the durable overlay. Generation is deferred until a read needs
// defaults. A nil generator is valid for scopes containing only stored entries.
func Open(ctx context.Context, scope Scope, version string, generator Generator, store Store) (*Vault, error) {
	if scope.World == "" || !utf8.ValidString(scope.World) || !utf8.ValidString(string(scope.Parent)) {
		return nil, errors.New("vault scope needs a UTF-8 world and parent, with a nonempty world")
	}
	if store == nil {
		return nil, errors.New("vault needs a store")
	}
	if generator != nil && version == "" {
		return nil, errors.New("vault generator needs a version")
	}
	snapshot, err := store.Load(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("load vault: %w", err)
	}
	for key, record := range snapshot.Records {
		if err := validateEntry(key, record.State); err != nil {
			return nil, fmt.Errorf("load vault: %w", err)
		}
	}
	return &Vault{
		scope: scope, version: version, generator: generator, store: store,
		revision: snapshot.Revision, records: cloneRecords(snapshot.Records),
	}, nil
}

// Lookup returns the visible child for key. A stored record or tombstone
// answers the lookup without invoking the generator.
func (v *Vault) Lookup(ctx context.Context, key string) (Child, bool, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return Child{}, false, ErrEvicted
	}
	if err := validateKey(key); err != nil {
		return Child{}, false, err
	}
	if record, known := v.records[key]; known {
		if record.Tombstone {
			return Child{}, false, nil
		}
		return v.child(key, record.State, false), true, nil
	}
	if generator, ok := v.generator.(DirectGenerator); ok && v.defaults == nil {
		if state, found := v.points[key]; found {
			return v.child(key, state, true), true, nil
		}
		state, found, err := generator.LookupDefault(ctx, v.scope, v.version, key)
		if err != nil {
			return Child{}, false, fmt.Errorf("generate vault default: %w", err)
		}
		if !found {
			return Child{}, false, nil
		}
		if err := validateEntry(key, state); err != nil {
			return Child{}, false, fmt.Errorf("generate vault default: %w", err)
		}
		if v.points == nil {
			v.points = make(map[string]TemporalState)
		}
		v.points[key] = cloneState(state)
		return v.child(key, state, true), true, nil
	}
	if err := v.generate(ctx); err != nil {
		return Child{}, false, err
	}
	state, found := v.defaults[key]
	if !found {
		return Child{}, false, nil
	}
	return v.child(key, state, true), true, nil
}

// List returns direct children in key order. Stored entries replace defaults
// with the same key and tombstones hide both stored and generated children.
func (v *Vault) List(ctx context.Context) ([]Child, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return nil, ErrEvicted
	}
	if err := v.generate(ctx); err != nil {
		return nil, err
	}
	children := make([]Child, 0, len(v.defaults)+len(v.records))
	for key, state := range v.defaults {
		if _, known := v.records[key]; !known {
			children = append(children, v.child(key, state, true))
		}
	}
	for key, record := range v.records {
		if !record.Tombstone {
			children = append(children, v.child(key, record.State, false))
		}
	}
	sort.Slice(children, func(i, j int) bool { return children[i].Key < children[j].Key })
	return children, nil
}

// Put creates or replaces an entry, including a previously tombstoned key.
func (v *Vault) Put(entry Entry) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return ErrEvicted
	}
	if err := validateEntry(entry.Key, entry.State); err != nil {
		return err
	}
	v.records[entry.Key] = Record{State: cloneState(entry.State)}
	v.dirty = true
	return nil
}

// Delete records a tombstone even when the key is currently absent.
func (v *Vault) Delete(key string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return ErrEvicted
	}
	if err := validateKey(key); err != nil {
		return err
	}
	v.records[key] = Record{Tombstone: true}
	v.dirty = true
	return nil
}

// HasOverlay reports whether the current scope contains any replacements or
// tombstones. Generated defaults do not count. An evicted handle cannot prove
// the absence of overrides.
func (v *Vault) HasOverlay() (bool, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return false, ErrEvicted
	}
	return len(v.records) != 0, nil
}

// Dirty reports whether this handle has edits awaiting a successful commit.
func (v *Vault) Dirty() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.dirty
}

// Commit writes the overlay. An error leaves the dirty overlay and loaded
// revision intact. After ErrCommitUncertain, this handle retains its pending
// edits for inspection but cannot commit again. Open a new handle, compare
// the stored state with the intended edits, and apply any outstanding edits
// there. A revision conflict must also be resolved by the caller.
func (v *Vault) Commit(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.evicted {
		return ErrEvicted
	}
	if v.commitErr != nil {
		return v.commitErr
	}
	if !v.dirty {
		return nil
	}
	revision, err := v.store.Commit(ctx, v.scope, v.revision, cloneRecords(v.records))
	if err != nil {
		wrapped := fmt.Errorf("commit vault: %w", err)
		if errors.Is(err, ErrCommitUncertain) {
			v.commitErr = wrapped
		}
		return wrapped
	}
	v.revision = revision
	v.dirty = false
	return nil
}

// Evict frees the resident children of a clean handle. Call Open to reopen
// the scope from the store after eviction.
func (v *Vault) Evict() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dirty {
		return ErrDirty
	}
	v.records = nil
	v.defaults = nil
	v.points = nil
	v.evicted = true
	return nil
}

// generate loads and validates procedural defaults once for the current overlay.
func (v *Vault) generate(ctx context.Context) error {
	if v.defaults != nil || v.generator == nil {
		return nil
	}
	entries, err := v.generator.Generate(ctx, v.scope, v.version)
	if err != nil {
		return fmt.Errorf("generate vault defaults: %w", err)
	}
	defaults := make(map[string]TemporalState, len(entries))
	for _, entry := range entries {
		if err := validateEntry(entry.Key, entry.State); err != nil {
			return fmt.Errorf("generate vault defaults: %w", err)
		}
		if _, duplicate := defaults[entry.Key]; duplicate {
			return fmt.Errorf("generate vault defaults: duplicate key %q", entry.Key)
		}
		defaults[entry.Key] = cloneState(entry.State)
	}
	v.defaults = defaults
	v.points = nil
	return nil
}

// child assigns the child’s stable identity and copies its value for the caller.
func (v *Vault) child(key string, state TemporalState, procedural bool) Child {
	return Child{
		ID: Identify(v.scope, key), Entry: Entry{Key: key, State: cloneState(state)},
		Procedural: procedural,
	}
}

// validateEntry checks a key and the corresponding temporal state before storage.
func validateEntry(key string, state TemporalState) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if !utf8.ValidString(string(state.Frame)) {
		return fmt.Errorf("vault key %q has invalid UTF-8 frame ID", key)
	}
	if state.Value != nil && (!utf8.Valid(state.Value) || !json.Valid(state.Value)) {
		return fmt.Errorf("vault key %q has invalid JSON state", key)
	}
	return nil
}

// validateKey requires a nonempty UTF-8 key.
func validateKey(key string) error {
	if key == "" || !utf8.ValidString(key) {
		return errors.New("vault key must be nonempty UTF-8")
	}
	return nil
}

// cloneState copies the payload bytes before sharing temporal state.
func cloneState(state TemporalState) TemporalState {
	state.Value = bytes.Clone(state.Value)
	return state
}

// cloneRecords copies the overlay map and each record’s payload.
func cloneRecords(records map[string]Record) map[string]Record {
	cloned := make(map[string]Record, len(records))
	for key, record := range records {
		record.State = cloneState(record.State)
		cloned[key] = record
	}
	return cloned
}
