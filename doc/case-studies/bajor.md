# Bajor and Vaults

The Bajor set puts a galaxy, an observing problem and a dinosaur in one
construction document. From its Milky Way root, follow Sol to Earth,
then San Francisco, the Polo Fields and a particular Diplodocus. Take
a different branch to Bajor and the near wormhole mouth, or to the
Idiran neighbourhood and the far mouth. These paths give each thing a
place in the authored world before a model or an exact position exists.

```text
Milky Way
├─ Sol → Earth → San Francisco
│  └─ Polo Fields → Diplodocus
├─ Galactic centre → Sagittarius A* → S2
├─ Bajor system
│  └─ Bajor, telescope, near mouth
└─ Idiran neighbourhood
   └─ Telescope, far mouth
```

The public file decodes to 23 entities, 12 pins, two relations, three
recipes and nine view intents. The Go program declares all of that and
writes a deterministic authoring package. The public compressed file
is 3,255 bytes.

A view intent names what a proposed picture would need. Bajor's galaxy
overview, orbital limb, telescope pointing and ground-level dinosaur
each request a different part of the same plan.
[Go construction](https://github.com/janearc/slayer-sets/blob/529191dde3b7af78454b3781c053f991baedd548/bajor/construction.go) ·
[Public Bajor YAZ](https://github.com/janearc/slayer-sets/blob/529191dde3b7af78454b3781c053f991baedd548/bajor/bajor.yaz)

## Two telescopes and two paths

The construction puts the two fictional mouths about 90,000 light-years
apart through ordinary space. The wormhole relation has its own entry
and leaves the path length through the throat unspecified.

A telescope view can ask for direct light from its counterpart. To
point it, a solver would need the observer at reception, the target
at emission and a travelled light path between them. The ordinary-space
separation implies a lookback of roughly 90,000 years for telescopes
near the mouths. The telescope histories and wormhole optics are
outside the construction.

The same world also names observed objects. Sagittarius A* and S2 have
observational references in the construction. Their render placement
at the fictional 2369 epoch is still unbound. The recorded observations
provide provenance for the references. Ephemeris and appearance at
2369 would be separate inputs.

[Event Horizon Telescope, Sagittarius A*](https://doi.org/10.3847/2041-8213/ac6674) ·
[S2’s 2018 pericentre measured with `GRAVITY`](https://doi.org/10.1051/0004-6361/201833718)

## How Vaults keeps a world addressable

Vaults identifies a durable member by world, parent and member key.
A scoped generator can propose a member from a seed. Changing its
version can change the derived seed while the member's identity
survives. An authored pin or an overlay can keep a particular
record, and a tombstone can hide an item.

The bbolt store checks revisions when it commits a scope so an older writer cannot
silently overwrite a newer change. Individual scope commits have
their own boundaries.
[Vaults catalogue and storage](../../vaults/README.md) ·
[Scoped construction schema](../../vaults/authoring/README.md#scoped-construction-documents)

Containment and relationships have separate jobs. The tree says
where a member belongs. A relation can connect two branches without
moving either of them. A recipe states how many members a generator
could supply and under which parent.

In Bajor the example counts include 10,000 fish and 1,000 cities.
The generators, terrain and camera bindings would have to be supplied
to turn those intentions into a rendered scene.

## Inspect a working view

The renderable Caprica fixture in the engine checkout shows what the
catalogue can do today. Build Slayer, then run this from the checkout
root. Each query writes JSON to a different file and uses the same
temporary bbolt store.

```sh
work=$(mktemp -d)
bundle=testdata/caprica-binary/vaults-authoring-inline.yaz
for camera in transfer underwater; do
    ./bin/slayer vaults "$bundle" --camera "$camera" --store "$work/caprica.db" \
        > "$work/$camera.json"
done
```

With the bundled ZIP fixture, the transfer query returned 20 payloads
and no numbered fish. The underwater query selected 609 payloads,
including 600 numbered fish slots from three schools. A slot carries
a durable identity for a fish.

A draw separately reads the bundled set and profiles, resolves the
view to a camera and stages that scene. The query plan currently
describes the catalogue context. It does not drive renderer culling
or apply catalogue edits to the render.
[Caprica catalogue example](../../vaults/README.md) ·
[Drawing from a bundle](../../vaults/authoring/README.md#drawing-a-still)

The Bajor download above is the v0.1.10 gzip form. Its version 2 is the
construction document schema. The current YAZ container is ZIP and
holds its document as `yaz.yaml`. A scene bundle can carry assets at
listed virtual paths with SHA-256 digests. On the bundled Caprica
fixture, this unpack and pack round trip produced identical bytes.

```sh
./bin/slayer vaults unpack "$bundle" "$work/unpacked"
./bin/slayer vaults pack "$work/unpacked" --out "$work/repacked.yaz"
cmp "$bundle" "$work/repacked.yaz"
```

Read the downloaded Bajor
file with the release's construction decoder, or use `gzip -dc` to
inspect its text. The current checkout's Caprica fixture already
uses the ZIP form.
[The Bajor release](https://github.com/janearc/slayer/releases/tag/v0.1.10) ·
[The current YAZ container](../../vaults/authoring/README.md#the-yaz-container)

[All scene studies](README.md)
