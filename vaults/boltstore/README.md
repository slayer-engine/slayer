# Vault overlay storage

`Store` uses one bbolt database with an atomic revision-checked transaction
per vault scope. It stores overrides and tombstones, not procedural defaults.
The state bytes survive closing and reopening unchanged. A stale writer gets
`vaults.ErrConflict`; it must reload and reconcile its edits.

A failure during the storage commit after its callback succeeds is reported
as `vaults.ErrCommitUncertain`. The vault keeps pending edits and refuses blind
retries: reopen, inspect the stored revision and records, and reconcile.
A failure before or within the callback leaves the attempted overlay
unchanged. A close error after a successful transaction does not reverse the
committed revision.

The database is opened for each operation, so separate handles share bbolt's
exclusive file lock. The configured lock timeout bounds waits; context
cancellation is checked before opening and within the transaction, but does
not interrupt a lock acquisition in progress. The parent directory must exist.

A read initializes a missing database. The database file is synced by bbolt;
this adapter does not sync its containing directory after initial creation,
so it does not promise that a newly created file survives sudden power loss.
