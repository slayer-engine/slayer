package boltstore

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/slayer-engine/slayer/vaults"
	bolt "go.etcd.io/bbolt"
)

type school struct{}

func (school) Generate(context.Context, vaults.Scope, string) ([]vaults.Entry, error) {
	return []vaults.Entry{{Key: "fish-042", State: vaults.TemporalState{Value: []byte(`true`)}}}, nil
}

func TestReopenAndConflictPreserveExactState(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "vault.db")
	first, err := New(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	scope := vaults.Scope{World: "caprica", Parent: "ocean"}
	a, err := vaults.Open(ctx, scope, "", nil, first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := vaults.Open(ctx, scope, "", nil, second)
	if err != nil {
		t.Fatal(err)
	}
	value := []byte("{ \"colour\" : \"<blue>\" }")
	frame := vaults.Identify(vaults.Scope{World: "caprica"}, "ocean")
	if err := a.Put(vaults.Entry{Key: "fish-041", State: vaults.TemporalState{Epoch: 42, Frame: frame, Value: value}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Delete("fish-042"); err != nil {
		t.Fatal(err)
	}
	if err := a.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.Put(vaults.Entry{Key: "other", State: vaults.TemporalState{Value: []byte(`true`)}}); err != nil {
		t.Fatal(err)
	}
	if err := b.Commit(ctx); !errors.Is(err, vaults.ErrConflict) || !b.Dirty() {
		t.Fatalf("conflict %v, dirty %v", err, b.Dirty())
	}
	if err := a.Evict(); err != nil {
		t.Fatal(err)
	}
	reopened, err := New(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	again, err := vaults.Open(ctx, scope, "v1", school{}, reopened)
	if err != nil {
		t.Fatal(err)
	}
	fish, found, err := again.Lookup(ctx, "fish-041")
	if err != nil || !found || string(fish.State.Value) != string(value) || fish.State.Epoch != 42 || fish.State.Frame != frame {
		t.Fatalf("fish %+v found %v: %v", fish, found, err)
	}
	if _, found, err := again.Lookup(ctx, "fish-042"); found || err != nil {
		t.Fatalf("tombstone found %v: %v", found, err)
	}
	if _, found, err := again.Lookup(ctx, "other"); found || err != nil {
		t.Fatalf("conflicting write found %v: %v", found, err)
	}
}

func TestCancelledCommitLeavesStoredRevision(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "vault.db"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	scope := vaults.Scope{World: "caprica"}
	revision, err := store.Commit(context.Background(), scope, "", map[string]vaults.Record{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.Commit(ctx, scope, revision, map[string]vaults.Record{"bad": {}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	snapshot, err := store.Load(context.Background(), scope)
	if err != nil || snapshot.Revision != revision || len(snapshot.Records) != 0 {
		t.Fatalf("snapshot %+v: %v", snapshot, err)
	}
}

func TestConcurrentFirstReadAndWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.db")
	reader, err := New(path, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := New(path, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	scope := vaults.Scope{World: "caprica"}
	start := make(chan struct{})
	errs := make(chan error, 2)
	go func() { <-start; _, err := reader.Load(context.Background(), scope); errs <- err }()
	go func() {
		<-start
		_, err := writer.Commit(context.Background(), scope, "", map[string]vaults.Record{})
		errs <- err
	}()
	close(start)
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
}

func TestCommitIOFailureRequiresReconciliation(t *testing.T) {
	ioFailure := errors.New("metadata sync failed")
	if got := updateFailure(ioFailure, true, nil); !errors.Is(got, vaults.ErrCommitUncertain) || !errors.Is(got, ioFailure) {
		t.Fatalf("post-callback failure: %v", got)
	}
	if got := updateFailure(vaults.ErrConflict, true, vaults.ErrConflict); errors.Is(got, vaults.ErrCommitUncertain) || !errors.Is(got, vaults.ErrConflict) {
		t.Fatalf("callback rejection: %v", got)
	}
	if got := updateFailure(ioFailure, false, nil); errors.Is(got, vaults.ErrCommitUncertain) || !errors.Is(got, ioFailure) {
		t.Fatalf("begin failure: %v", got)
	}
}

func TestOverlayWithoutFrameUsesWorldFrame(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.db")
	scope := vaults.Scope{World: "caprica"}
	legacy := []byte(`{"revision":"1","records":{"fish":{"epoch":-42,"value":"dHJ1ZQ==","tombstone":false}}}`)
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		overlays, err := tx.CreateBucket(bucket)
		if err != nil {
			return err
		}
		return overlays.Put(scopeKey(scope), legacy)
	})
	if err := errors.Join(err, db.Close()); err != nil {
		t.Fatal(err)
	}
	store, err := New(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.Load(t.Context(), scope)
	record := snapshot.Records["fish"]
	if err != nil || snapshot.Revision != "1" || record.State.Epoch != -42 ||
		record.State.Frame != "" || string(record.State.Value) != "true" {
		t.Fatalf("loaded legacy snapshot %+v: %v", snapshot, err)
	}
}
