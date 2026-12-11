# sources

rg search terms: sources.yaml, fetch cited works, SHA-256 pin, shelf,
SLAYER_SHELF, tombstone, Declaration, List, Read, Here, refresh, tend,
download verify, licence manifest, Verify, ShelfFor, FetchLive

**What it is.** Fetches and verifies the published works slayer cites. A
repository manifest (`sources.yaml`) records each origin, licence and SHA-256
hash; downloaded bytes live on a shelf outside the repository, found through
`SLAYER_SHELF` (`Here()`, or `ShelfFor` with the shelf folder beside the list
as its fallback).

A hash mismatch rejects the download. A source with no
pinned hash can be fetched and its hash reported for pinning. Entries that
must not be fetched again stay as tombstones with a reason. `Verify` holds
research numbers to the pages that print them; `FetchLive` and `FetchLines`
say a fetch on a terminal and off one.

**Where it sits.** Imported by `door` (the `slayer sources` verb), `manufacture`,
`air`, `catalogue`, `burning-trousers/animation` and `session`
through `TendTerrain`. It imports no slayer package. Not to be confused with
`research`, which holds numbers derived from sources, or `shelf`, a separate
top-level directory.

**Start reading at.** `list.go` for the manifest; `shelf.go` for the shelf;
`tend.go` for fetching; `refresh.go` for re-checking; `verify.go` for the
number check; `screen.go` for what a fetch says; `choose.go` for which
sources a call means.

**Notes.** I did not open `shelf/`; whether it overlaps this package's shelf
is unclear.
