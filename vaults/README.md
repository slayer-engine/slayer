# Explore Caprica with Vaults

[Human guides](../doc/README.md) · [Authoring reference](authoring/README.md) · [Agent guide](../AGENTS.md)

Where does a fish belong in a binary star system? In Caprica, the path
runs through a planet, an ocean and a school. Vaults gives each member
a stable identity. Changing cameras changes which parts of that catalogue
you visit.

## Compare two views

After [your first picture](../doc/getting-started.md), use the
[inline ZIP bundle](../testdata/caprica-binary/vaults-authoring-inline.yaz)
in this checkout. It contains the scene. The smaller
`vaults-authoring.yaz` beside it holds only the catalogue document.

```sh
work=$(mktemp -d)
bundle=testdata/caprica-binary/vaults-authoring-inline.yaz
for camera in transfer underwater; do
    ./bin/slayer vaults "$bundle" --camera "$camera" --store "$work/caprica.db" \
        > "$work/$camera.json"
done
```

The first query creates a database in the temporary directory. The
second opens the same database. Compare `Camera`, `Payloads` and
`Deferred` in the two JSON files. With a fresh store and the bundled
scene, the transfer view returns 20 payloads and defers four scopes.

The underwater view returns 609 payloads, including 600 numbered fish
slots from three schools. A slot identifies a catalogue member.
The renderer stages the scene independently of this query.

| View key | What the view selects |
| --- | --- |
| `transfer` | The binary system at the root of the catalogue |
| `underwater` | Caprica's ocean, a lit viewing tank with three schools |
| `local-city` | A city on Caprica and the footing it depends on |
| `azure-flock` | A flock on Azure with its own lights |
| `jovian-crown` | Amber and its aurora |

## Open the bundle

```sh
./bin/slayer vaults unpack "$bundle" "$work/unpacked"
./bin/slayer vaults pack "$work/unpacked" --out "$work/repacked.yaz"
cmp "$bundle" "$work/repacked.yaz"
```

Read `$work/unpacked/yaz.yaml`. Under `cameras.underwater`, the anchor
locates the ocean for the query. The name selects the camera
`caprica-underwater-epoch` for a [draw](authoring/README.md#drawing-a-still).
Look under `generators` for the three schools, their seeds and counts.

![A school of silvery fish lit against the floor of the Caprica tank.](../doc/media/caprica-underwater.png)

_An earlier tank study at exposure 0.02. The bundled scene uses 0.00006,
so the initial print is very dark._

To try the brighter exposure, edit `film.exposure` in the unpacked
`testdata/caprica-binary/working-system-populated-epoch.yaml` under
`scene`. Pack a new bundle and draw the same view.

```sh
./bin/slayer vaults pack "$work/unpacked" --out "$work/tank.yaz"
./bin/slayer draw "$work/tank.yaz" --camera underwater --width 200 --height 112 \
    --rays 1 --out "$work/tank.png"
```

## Preview an orbit

By default, body-attached cameras use the authored fixed epoch. For a
later underwater catalogue position, opt into the orbit preview:

```sh
./bin/slayer vaults "$bundle" \
  --camera underwater --store "$work/caprica.db" \
  --at 1h --orbital-preview
```

The preview translates the camera, tank and school anchors by Caprica's native orbital
displacement. It keeps the authored world-aligned orientations and reports unknown
positions for individual fish and fixed-epoch lighting cues. The preview requires the
native orbit to remain visible and unchanged in the durable catalogue. Slayer's renderer
keeps the authored fixed epoch for these attachments. `SceneTick` and frame IDs record
the authored clock and reference frame.

## Catalogue guarantees

The stable child ID uses world, parent and member key, while a generator version changes
the derived seed and not the ID. A pinned overlay or tombstone survives generator
version changes.

Clean handles may be evicted; dirty or uncertain handles are not silently discarded.
Transactions on an individual scope use revision comparison to reject lost updates. An
uncertain commit requires reopening and reconciliation. Independent scope reads do not
form a single multi-scope snapshot. See [storage notes](boltstore/README.md) for storage limits.

The twelve scale labels are available as authoring metadata, not yet a renderer
level-of-detail implementation. They do not force empty tiers or forbid equal-scale
nesting. Camera and spatial queries conservatively retain unproven light, shadow and
secondary-ray dependencies. An authored catalogue can list only what it declares; it is
not automatically an inventory of all scene objects. Inline decoding resolves only the
supported profile paths; unsupported external mesh and composition inputs are refused.

The published `.yaz` sample and original references are described in
[authoring notes](authoring/README.md). Repeated encoding is deterministic for the same Go
and YAML-library versions. Results should record the source document, scene
version, camera, time, and storage revision before being used as evidence.
