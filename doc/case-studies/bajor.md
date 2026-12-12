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

The [construction in Assets](https://github.com/slayer-engine/assets/blob/main/sets/bajor/construction.go)
declares the entities, pins, relations, recipes and view intents. Its
[archived Bajor YAZ](https://github.com/slayer-engine/assets/blob/main/sets/bajor/bajor.yaz)
is a gzip-compressed construction document. With an adjacent Assets
checkout, inspect the text from the Slayer root.

```sh
gzip -dc ../assets/sets/bajor/bajor.yaz | head -40
```

A view intent names what a proposed picture would need. Bajor's galaxy
overview, orbital limb, telescope pointing and ground-level dinosaur
each request a different part of the same plan.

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

To see a view with a camera binding, follow the [Caprica walkthrough](../../vaults/README.md).
Compare the transfer and underwater queries in the same store, then
unpack the world, brighten the tank and draw the underwater view.

[Bundle format](../../vaults/authoring/README.md) · [All scene studies](README.md)
