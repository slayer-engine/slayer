# set

rg search terms: set file, scene yaml, read a set, schema v1, schema v2,
ecosystem schema, Read, Reader, DefaultReader, set/mocks, reader, kind keys,
culture-orbital, undrawn, terrain from, profile book, delegate to the
manufactory, recipe parameter, constructor options, what-if set,
season by-date, climate-normals, gophernology, phenology

**What it is.** The scene language. It reads a set file (YAML) and hands each
part to the package responsible for building it: kinds to the manufactory,
terrain to arid, plants to the biome packages, sky and light to their packages.
It owns `ecosystem.schema.json` (v1) and `ecosystem-v2.schema.json` (v2) and
builds and draws nothing.

`Read(file, source)` is the entry; `ReadImported` and `ReadWithProfileAssets`
are its variants. `Reader` and `DefaultReader()` provide an injectable
interface backed by `Read`, with generated `MockReader` in `set/mocks`.

**Where it sits.** Read by `session` and `session/placement`, which stage and
draw what a set describes; by `stage`, which makes the tracer's world; by
`job`, `door`, `vaults/caprica`, several `cmd/*` tools and Ferruccio. It leans
on 23 slayer packages, including `manufacture`, `arid`, `flame`, `oakland`
and `scene/*`. Not to be confused with `sets/`, a folder of YAML data (with a
few Go packages in it), or `session`, which draws.

**Start reading at.** `read.go` for how a set file is read; `reader.go` for
`Reader` and `DefaultReader()`; `keys.go` for allowed keys; `space_things.go`
for v2-only kinds; `constructor.go` for declared recipe options (`Parameter`,
`ConstructorOf`) and `Constructor.Place`, which writes a set placing a kind and
reads it back.

`by_date.go` is a plant recipe's `season: by-date`, the one place the set
asks gophernology for a leaf stage and a bloom. Its `drawnStages` is the
one table from gophernology's answer to the stage the manufactory draws.
`plant_profile.go` reads a plant recipe: a species from a book, or a tree
drawn by stage, named by its binomial with no file.

**Notes.** Ferruccio keeps copies of both schemas in
`ferruccio/internal/assets/`, which must match these byte for byte; its
producer contract test says so, and `SHA256SUMS` there lists their sums.
The `EcosystemSchema` constant names v1, not v2.
