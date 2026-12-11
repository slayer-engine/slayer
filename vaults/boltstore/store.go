// Package boltstore persists vault overlays in a transactional bbolt database.
package boltstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/slayer-engine/slayer/vaults"
	bolt "go.etcd.io/bbolt"
)

var bucket = []byte("vault-overlays-v1")

// Store opens the database for each operation, allowing independent handles
// and processes to share it without keeping a process-long lock. The parent
// directory must exist. wait bounds bbolt's lock acquisition, not a context
// deadline; cancellation is checked before and inside each transaction.
type Store struct {
	path string
	wait time.Duration
}

// New configures a store with an absolute database path and bounded lock wait.
func New(path string, wait time.Duration) (*Store, error) {
	if !filepath.IsAbs(path) || wait <= 0 {
		return nil, errors.New("vault store needs an absolute path and positive lock timeout")
	}
	return &Store{path: path, wait: wait}, nil
}

type saved struct {
	Revision string                 `json:"revision"`
	Records  map[string]savedRecord `json:"records"`
}

// Bytes encode as base64 in JSON, preserving the exact authored JSON state.
type savedRecord struct {
	Epoch     vaults.SceneTick `json:"epoch"`
	Frame     vaults.ID        `json:"frame,omitempty"`
	Value     []byte           `json:"value"`
	Tombstone bool             `json:"tombstone"`
}

// saveRecords converts overlay records to the database representation, including tombstones.
func saveRecords(records map[string]vaults.Record) map[string]savedRecord {
	result := make(map[string]savedRecord, len(records))
	for key, record := range records {
		result[key] = savedRecord{Epoch: record.State.Epoch, Frame: record.State.Frame, Value: record.State.Value, Tombstone: record.Tombstone}
	}
	return result
}

// loadRecords restores overlay records and temporal state from their stored form.
func loadRecords(records map[string]savedRecord) map[string]vaults.Record {
	result := make(map[string]vaults.Record, len(records))
	for key, record := range records {
		result[key] = vaults.Record{State: vaults.TemporalState{Epoch: record.Epoch, Frame: record.Frame, Value: record.Value}, Tombstone: record.Tombstone}
	}
	return result
}

// scopeKey assigns a stable database key to one world and parent overlay.
func scopeKey(scope vaults.Scope) []byte { return []byte(vaults.Identify(scope, "vault-overlay")) }

// Load returns an empty snapshot for a scope that does not yet exist. Opening
// for writing also initializes a new database under bbolt's exclusive lock,
// avoiding a read-only opener racing an initializing writer.
func (s *Store) Load(ctx context.Context, scope vaults.Scope) (vaults.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return vaults.Snapshot{}, err
	}
	db, err := bolt.Open(s.path, 0600, &bolt.Options{Timeout: s.wait})
	if err != nil {
		return vaults.Snapshot{}, err
	}
	var result vaults.Snapshot
	err = db.View(func(tx *bolt.Tx) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		root := tx.Bucket(bucket)
		if root == nil {
			return nil
		}
		raw := root.Get(scopeKey(scope))
		if raw == nil {
			return nil
		}
		var value saved
		if err := json.Unmarshal(raw, &value); err != nil {
			return fmt.Errorf("vault store: corrupt overlay: %w", err)
		}
		if value.Revision == "" || value.Records == nil {
			return errors.New("vault store: corrupt overlay metadata")
		}
		result = vaults.Snapshot{Revision: value.Revision, Records: loadRecords(value.Records)}
		return nil
	})
	return result, errors.Join(err, db.Close())
}

// Commit atomically replaces the overlay if its revision still matches.
func (s *Store) Commit(ctx context.Context, scope vaults.Scope, expected string, records map[string]vaults.Record) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if records == nil {
		records = map[string]vaults.Record{}
	}
	db, err := bolt.Open(s.path, 0600, &bolt.Options{Timeout: s.wait})
	if err != nil {
		return "", err
	}
	revision := ""
	update := func(tx *bolt.Tx) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		root, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		raw := root.Get(scopeKey(scope))
		current := ""
		if raw != nil {
			var previous saved
			if err := json.Unmarshal(raw, &previous); err != nil {
				return fmt.Errorf("vault store: corrupt overlay: %w", err)
			}
			if previous.Revision == "" || previous.Records == nil {
				return errors.New("vault store: corrupt overlay metadata")
			}
			current = previous.Revision
		}
		if current != expected {
			return vaults.ErrConflict
		}
		seq, err := root.NextSequence()
		if err != nil {
			return err
		}
		if seq == 0 {
			return errors.New("vault store: revision sequence exhausted")
		}
		revision = strconv.FormatUint(seq, 10)
		data, err := json.Marshal(saved{Revision: revision, Records: saveRecords(records)})
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return root.Put(scopeKey(scope), data)
	}
	var callbackErr error
	callbackCalled := false
	err = db.Update(func(tx *bolt.Tx) error {
		callbackCalled = true
		callbackErr = update(tx)
		return callbackErr
	})
	closeErr := db.Close()
	if err != nil {
		return "", errors.Join(updateFailure(err, callbackCalled, callbackErr), closeErr)
	}
	// Update has committed; a later close error cannot undo it. Returning an
	// ordinary commit failure here would leave the caller on a stale revision.
	return revision, nil
}

// Once the callback succeeds, an I/O error during bbolt's commit may leave
// the new metadata visible. A caller must reload rather than blindly retry.
func updateFailure(updateErr error, callbackCalled bool, callbackErr error) error {
	if updateErr != nil && callbackCalled && callbackErr == nil {
		return errors.Join(vaults.ErrCommitUncertain, updateErr)
	}
	return updateErr
}
