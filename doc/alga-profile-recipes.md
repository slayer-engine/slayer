# An alga from a profile book

The [kelp forest set](https://github.com/slayer-engine/assets/blob/main/sets/kelp-forest.yaml)
uses Manufactory’s built-in kelp book. Declare the recipe under
`scene.recipes` and place it under `scene.set.things`.

```yaml
scene:
  recipes:
    kelp:
      alga:
        family: kelp
        species: macrocystis-pyrifera
        condition: moderate
        forest: true
```

Use `family: kelp` and name a species. For a custom book, supply a `file`
relative to the set.

The species must match the book. `condition` selects a named water condition
and defaults to the book's moderate water; `forest` requests the authored
stand instead of one specimen and defaults to false. the
[example book](https://github.com/slayer-engine/manufactory/blob/main/manufacture/algae/kelp/kelp.yaml) holds one species, its dimensions,
looks, shared motion choices, water conditions and provenance.

The checked values and exact source bytes are retained by the recipe and job.
A changed book changes the render keys, while a job already read keeps its
snapshot after the file is changed or removed. Invalid or missing files and
unknown species or water conditions are refused. Old kelp factory-kind names
are not aliases; catalogue cards use profile recipes.

In Go, `manufacture.ReadKelpProfiles(path, bytes)` returns a checked book;
`book.NewKelp(options)` selects the species and water, and
`book.NewGiantKelp(condition, forest)` is the named convenience constructor.
Kelp is an alga; its current scaffold is not a generic model of all algae.
