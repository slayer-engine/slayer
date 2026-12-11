# vaults/boltstore

rg search terms: bbolt, vault store, overlay storage, durable overrides, tombstones, revision check, ErrConflict, ErrCommitUncertain, Store, New path wait

**What it is.** The `vaults.Store` kept in one bbolt database, with an atomic revision-checked transaction per scope. It stores overrides and tombstones, not procedural defaults. A stale writer gets `vaults.ErrConflict`; a failed commit is `vaults.ErrCommitUncertain`, and the vault then refuses blind retries.

**Where it sits.** Imported by `vaults/inspect` (the only non-test importer, measured with rg) and by the tests of `vaults/caprica`, `vaults/human` and `vaults/school`. It leans on `vaults`. Not to be confused with `vaults`, which defines the `Store` interface.

**Start reading at.** `README.md` for the failure rules; `store.go`, which is the whole package.
