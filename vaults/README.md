# Vaults: Caprica catalogue slice

Vaults is an outside-in protocol for named, durable world members. This first slice
combines `vaults` scoped overlays, `vaults/boltstore` durable storage, `vaults/query`
conservative traversal, and `vaults/caprica`'s adapter for an authored Caprica set. It
is a catalogue and query prototype: it does not yet decide what Slayer's renderer
constructs or render edited vault entries. Do not use a catalogue selection as proof of
a complete lighting or geometry plan.

`caprica-binary/vaults-authoring-inline.yaz`, in the slayer-sets repository
(`SLAYER_SETS` names its folder), is a zip archive of its `yaz.yaml`
authoring document and the scene and profile files it lists. The
codec verifies each file's digest as it is read. To inspect it, from the
checkout root:

```sh
bin/slayer vaults $SLAYER_SETS/caprica-binary/vaults-authoring-inline.yaz \
  --camera transfer --store /absolute/path/to/caprica-vaults.db
bin/slayer vaults $SLAYER_SETS/caprica-binary/vaults-authoring-inline.yaz \
  --camera underwater --store /absolute/path/to/caprica-vaults.db
```

The database's parent directory must already exist; opening a new store creates a
database. Output is JSON catalogue metadata including locket IDs, visited scopes,
deferred scopes and dependency roles.

The query does not render. The transfer query defers the fish-school and flock member
scopes; the underwater query selects 600 generated fish slots and leaves Azure's flock
unopened. A slot has stable identity and a versioned catalogue seed; it is not an
individual staged fish mesh or its renderer seed. The ocean is the existing artificial
clear tank and its lights are artistic.

By default, body-attached cameras use the authored fixed epoch. For a
later underwater catalogue position, opt into the orbit preview:

```sh
bin/slayer vaults $SLAYER_SETS/caprica-binary/vaults-authoring-inline.yaz \
  --camera underwater --store /absolute/path/to/caprica-vaults.db \
  --at 1h --orbital-preview
```

The preview translates the camera, tank and school anchors by Caprica's native orbital
displacement. It keeps the authored world-aligned orientations and reports unknown
positions for individual fish and fixed-epoch lighting cues. The preview requires the
native orbit to remain visible and unchanged in the durable catalogue. Slayer's renderer
keeps the authored fixed epoch for these attachments. `SceneTick` and frame IDs record
the authored clock and reference frame.

The stable child ID uses world, parent and member key, while a generator version changes
the derived seed and not the ID. A pinned overlay or tombstone survives generator
version changes.

Clean handles may be evicted; dirty or uncertain handles are not silently discarded.
Transactions on an individual scope use revision comparison to reject lost updates. An
uncertain commit requires reopening and reconciliation. Independent scope reads do not
form a single multi-scope snapshot. See `boltstore/README.md` for storage limits.

The twelve scale labels are available as authoring metadata, not yet a renderer
level-of-detail implementation. They do not force empty tiers or forbid equal-scale
nesting. Camera and spatial queries conservatively retain unproven light, shadow and
secondary-ray dependencies. An authored catalogue can list only what it declares; it is
not automatically an inventory of all scene objects. Inline decoding resolves only the
supported profile paths; unsupported external mesh and composition inputs are refused.

The published `.yaz` sample and original references are described in
`authoring/README.md`. Repeated encoding is deterministic for the same Go
and YAML-library versions. Results should record the source document, scene
version, camera, time, and storage revision before being used as evidence.
