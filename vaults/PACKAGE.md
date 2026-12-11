# vaults

rg search terms: vault, durable edits, overlay, Scope, Open, Vault, Store, Snapshot, Record, Generator, GeneratorSeed, Identify, ScaleLadder, SceneTick, ErrConflict, procedural children, tombstone

**What it is.** The base of the vaults protocol: named, durable world members. A `Vault` combines procedural children from a `Generator` with the durable edits (overrides and tombstones) a scope has kept in a `Store`, as a `Snapshot` at a revision. It also defines ids (`Identify`), scales (`ScaleLadder`), scene time and `GeneratorSeed`. It stores nothing itself.

**Where it sits.** Imported by `scene/named`, `session` and the vaults packages below (measured with rg). It imports no other slayer package. `vaults/boltstore` is the store, `vaults/authoring` the documents, `vaults/query` the traversal, `vaults/caprica`, `vaults/gadget`, `vaults/human` and `vaults/school` the members. `vaults/inspect` is the query behind `slayer vaults`.

**Start reading at.** `README.md` for the catalogue slice; `vault.go` for `Vault` and `Store`; `scale.go` for scales.

**Notes.** The README calls this a catalogue and query prototype: it does not yet decide what the renderer constructs or render edited entries.
