package vaults

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"testing"
)

type generateFunc func(context.Context, Scope, string) ([]Entry, error)

func (generate generateFunc) Generate(ctx context.Context, scope Scope, version string) ([]Entry, error) {
	return generate(ctx, scope, version)
}

type testStore struct {
	mu          sync.Mutex
	snapshots   map[Scope]Snapshot
	fault       error
	commitFault error
	commitCount int
}

func (store *testStore) Load(_ context.Context, scope Scope) (Snapshot, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.snapshots[scope], nil
}

func (store *testStore) Commit(_ context.Context, scope Scope, expected string, records map[string]Record) (string, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.commitCount++
	if store.fault != nil {
		return "", store.fault
	}
	if store.snapshots[scope].Revision != expected {
		return "", ErrConflict
	}
	revision, _ := strconv.Atoi(expected)
	next := strconv.Itoa(revision + 1)
	store.snapshots[scope] = Snapshot{Revision: next, Records: records}
	if store.commitFault != nil {
		return "", store.commitFault
	}
	return next, nil
}

func TestOverlaySurvivesEvictionAndGeneratorVersionChange(t *testing.T) {
	ctx := t.Context()
	scope := Scope{World: "Caprica", Parent: Identify(Scope{World: "Caprica"}, "planet")}
	store := &testStore{snapshots: make(map[Scope]Snapshot)}
	var versions []string
	generate := generateFunc(func(_ context.Context, got Scope, version string) ([]Entry, error) {
		if got != scope {
			t.Fatalf("generator got scope %+v", got)
		}
		versions = append(versions, version)
		return []Entry{
			{Key: "west", State: TemporalState{Value: json.RawMessage(strconv.Quote(version))}},
			{Key: "east"},
			{Key: "south"},
		}, nil
	})
	first, err := Open(ctx, scope, "v1", generate, store)
	if err != nil {
		t.Fatal(err)
	}
	state := TemporalState{Epoch: -28, Value: json.RawMessage(`{"flood":2}`)}
	if err := first.Put(Entry{Key: "east", State: state}); err != nil {
		t.Fatal(err)
	}
	if err := first.Delete("south"); err != nil {
		t.Fatal(err)
	}
	known, ok, err := first.Lookup(ctx, "east")
	if err != nil || !ok || known.Procedural || known.State.Epoch != state.Epoch {
		t.Fatalf("known lookup = %+v, %v, %v", known, ok, err)
	}
	if _, ok, err := first.Lookup(ctx, "south"); err != nil || ok {
		t.Fatalf("tombstone lookup = %v, %v", ok, err)
	}
	if len(versions) != 0 {
		t.Fatalf("known lookup generated defaults: %v", versions)
	}
	if err := first.Evict(); !errors.Is(err, ErrDirty) {
		t.Fatalf("dirty eviction = %v", err)
	}
	before, err := first.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if len(store.snapshots[scope].Records) != 2 {
		t.Fatalf("committed records = %+v", store.snapshots[scope].Records)
	}
	if err := first.Evict(); err != nil {
		t.Fatal(err)
	}
	if _, err := first.List(ctx); !errors.Is(err, ErrEvicted) {
		t.Fatalf("evicted list = %v", err)
	}
	second, err := Open(ctx, scope, "v2", generate, store)
	if err != nil {
		t.Fatal(err)
	}
	after, err := second.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := versions, []string{"v1", "v2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("generator versions = %v, want %v", got, want)
	}
	if len(before) != 2 || len(after) != 2 {
		t.Fatalf("listed before = %+v, after = %+v", before, after)
	}
	if got, want := after[0], before[0]; got.Key != "east" || !reflect.DeepEqual(got, want) {
		t.Fatalf("stored child changed: %+v, want %+v", got, want)
	}
	if got := after[1]; got.Key != "west" || got.ID != before[1].ID ||
		!got.Procedural || string(got.State.Value) != `"v2"` {
		t.Fatalf("updated default = %+v", got)
	}
	if err := second.Put(Entry{Key: "south"}); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := second.Lookup(ctx, "south"); err != nil || !ok || got.Procedural {
		t.Fatalf("resurrected lookup = %+v, %v, %v", got, ok, err)
	}
}

func TestCommitFailureAndStaleWriterKeepEdits(t *testing.T) {
	ctx := t.Context()
	scope := Scope{World: "Caprica"}
	store := &testStore{snapshots: make(map[Scope]Snapshot)}
	first, err := Open(ctx, scope, "", nil, store)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := Open(ctx, scope, "", nil, store)
	if err != nil {
		t.Fatal(err)
	}
	input := json.RawMessage(`{"a":1}`)
	if err := first.Put(Entry{Key: "first", State: TemporalState{Value: input}}); err != nil {
		t.Fatal(err)
	}
	input[5] = '2'
	fault := errors.New("storage failure")
	store.fault = fault
	if err := first.Commit(ctx); !errors.Is(err, fault) || !first.Dirty() {
		t.Fatalf("failed commit = %v, dirty = %v", err, first.Dirty())
	}
	got, ok, err := first.Lookup(ctx, "first")
	if err != nil || !ok || string(got.State.Value) != `{"a":1}` {
		t.Fatalf("lookup after failure = %+v, %v, %v", got, ok, err)
	}
	got.State.Value[5] = '3'
	store.fault = nil
	if err := first.Commit(ctx); err != nil || first.Dirty() {
		t.Fatalf("retried commit = %v, dirty = %v", err, first.Dirty())
	}
	if err := stale.Put(Entry{Key: "second"}); err != nil {
		t.Fatal(err)
	}
	if err := stale.Commit(ctx); !errors.Is(err, ErrConflict) || !stale.Dirty() {
		t.Fatalf("stale commit = %v, dirty = %v", err, stale.Dirty())
	}
	reopened, err := Open(ctx, scope, "", nil, store)
	if err != nil {
		t.Fatal(err)
	}
	children, err := reopened.List(ctx)
	if err != nil || len(children) != 1 || children[0].Key != "first" ||
		string(children[0].State.Value) != `{"a":1}` {
		t.Fatalf("persisted children = %+v, %v", children, err)
	}
}

func TestIdentitySeparatesScopesAndTupleBoundaries(t *testing.T) {
	tests := []struct {
		scope Scope
		key   string
	}{
		{Scope{World: "abc"}, "child"},
		{Scope{World: "ab", Parent: "c"}, "child"},
		{Scope{World: "abc", Parent: "child"}, "child"},
		{Scope{World: "abc"}, "other-child"},
	}
	seen := make(map[ID]bool)
	for _, test := range tests {
		id := Identify(test.scope, test.key)
		if id == "" || seen[id] || id != Identify(test.scope, test.key) {
			t.Fatalf("bad identity for %+v: %q", test, id)
		}
		seen[id] = true
	}
}

func TestGeneratorFailureLeavesDefaultsUncached(t *testing.T) {
	ctx := t.Context()
	runs := 0
	generate := generateFunc(func(context.Context, Scope, string) ([]Entry, error) {
		runs++
		switch runs {
		case 1:
			return nil, fmt.Errorf("generator unavailable")
		case 2:
			return []Entry{{Key: "child"}, {Key: "child"}}, nil
		default:
			return []Entry{{Key: "child"}}, nil
		}
	})
	vault, err := Open(ctx, Scope{World: "Caprica"}, "v1", generate, &testStore{})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if children, err := vault.List(ctx); err == nil || len(children) != 0 {
			t.Fatalf("invalid generation returned %+v, %v", children, err)
		}
	}
	for range 2 {
		if children, err := vault.List(ctx); err != nil || len(children) != 1 {
			t.Fatalf("good generation returned %+v, %v", children, err)
		}
	}
	if runs != 3 {
		t.Fatalf("generator ran %d times, want 3", runs)
	}
}

func TestUncertainCommitRequiresReopeningAndReconciliation(t *testing.T) {
	for _, stored := range []bool{false, true} {
		t.Run(fmt.Sprintf("visible=%t", stored), func(t *testing.T) {
			ctx := t.Context()
			scope := Scope{World: "Caprica"}
			store := &testStore{snapshots: make(map[Scope]Snapshot)}
			first, err := Open(ctx, scope, "", nil, store)
			if err != nil {
				t.Fatal(err)
			}
			entry := Entry{Key: "first", State: TemporalState{Epoch: 42}}
			if err := first.Put(entry); err != nil {
				t.Fatal(err)
			}
			cause := errors.New("storage sync error")
			unknown := errors.Join(ErrCommitUncertain, cause)
			if stored {
				store.commitFault = unknown
			} else {
				store.fault = unknown
			}
			if err := first.Commit(ctx); !errors.Is(err, ErrCommitUncertain) || !errors.Is(err, cause) || !first.Dirty() {
				t.Fatalf("uncertain commit = %v, dirty = %v", err, first.Dirty())
			}
			if got, found, err := first.Lookup(ctx, entry.Key); err != nil || !found || got.State.Epoch != entry.State.Epoch {
				t.Fatalf("pending edit = %+v, %v, %v", got, found, err)
			}
			if err := first.Evict(); !errors.Is(err, ErrDirty) {
				t.Fatalf("evict = %v", err)
			}

			store.fault, store.commitFault = nil, nil
			if err := first.Commit(ctx); !errors.Is(err, ErrCommitUncertain) || store.commitCount != 1 {
				t.Fatalf("blind retry = %v, store calls = %d", err, store.commitCount)
			}
			reopened, err := Open(ctx, scope, "", nil, store)
			if err != nil {
				t.Fatal(err)
			}
			got, found, err := reopened.Lookup(ctx, entry.Key)
			if err != nil || found != stored || (found && got.State.Epoch != entry.State.Epoch) {
				t.Fatalf("stored edit = %+v, %v, %v", got, found, err)
			}
			if !found {
				if err := reopened.Put(entry); err != nil {
					t.Fatal(err)
				}
				if err := reopened.Commit(ctx); err != nil {
					t.Fatalf("commit after reconciling = %v", err)
				}
			}
		})
	}
}

func TestGeneratorSeedVectors(t *testing.T) {
	root := Scope{World: "caprica"}
	parent := Identify(root, "ocean")
	const oceanID = "07eafd9cfb8828ef3ae1ff4cc756033d1441f5d94b3c267baf0a41eabfb9b80b"
	if parent != oceanID {
		t.Fatalf("ocean ID = %q, want %q", parent, oceanID)
	}

	vectors := []struct {
		scope   Scope
		key     string
		version string
		seed    uint64
	}{
		{root, "ocean", "v1", 0x086070eb6820581c},
		{root, "ocean", "v2", 0x7f76503f3cce831e},
		{Scope{World: "caprica", Parent: parent}, "shoal", "v1", 0x8a03326b35973fbf},
		{Scope{World: "abc"}, "fish", "v1", 0xb550a36f3244a47e},
		{Scope{World: "ab", Parent: "c"}, "fish", "v1", 0x0488f36942b0f2ee},
	}
	for _, vector := range vectors {
		got := GeneratorSeed(vector.scope, vector.key, vector.version)
		if got != vector.seed {
			t.Errorf("seed for %+v/%s at %s = %016x, want %016x",
				vector.scope, vector.key, vector.version, got, vector.seed)
		}
	}
}

type directTestGenerator struct {
	listed, lookedUp int
}

func (g *directTestGenerator) Generate(context.Context, Scope, string) ([]Entry, error) {
	g.listed++
	return []Entry{{Key: "default", State: TemporalState{Value: json.RawMessage("123")}}}, nil
}

func (g *directTestGenerator) LookupDefault(_ context.Context, _ Scope, _, key string) (TemporalState, bool, error) {
	g.lookedUp++
	return TemporalState{Value: json.RawMessage("123")}, key == "default", nil
}

func TestDirectLookupReusesOnlyRequestedDefault(t *testing.T) {
	gen := &directTestGenerator{}
	v, err := Open(t.Context(), Scope{World: "world"}, "v1", gen, &testStore{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		child, found, err := v.Lookup(t.Context(), "default")
		if !found || err != nil || string(child.State.Value) != "123" {
			t.Fatalf("point lookup: %+v, %v, %v", child, found, err)
		}
		child.State.Value[0] = '0'
	}
	if gen.lookedUp != 1 || gen.listed != 0 {
		t.Fatalf("lookup calls %d, list calls %d", gen.lookedUp, gen.listed)
	}
	children, err := v.List(t.Context())
	if err != nil || len(children) != 1 || string(children[0].State.Value) != "123" {
		t.Fatalf("list after point lookup: %+v, %v", children, err)
	}
}
