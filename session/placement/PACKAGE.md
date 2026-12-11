# session/placement

rg search terms: placement, native construction, space transforms, display
scene, staged world, working view, Construction, DisplayCache, CheckDisplay,
SpaceAt, Seed, pick index, instances

**What it is.** Shares native manufactured construction and space transforms
between the draw engine and the interactive viewers. It turns a set into what a
display needs: the staged world, instances, sea and plane (`staged_*.go`), the
display scene, sky, lights, volumes and heightfields (`display_*.go`), and a
pick index for selecting things on screen (`pick_index.go`, `selection.go`).
Limits such as `LightLimit` and `GiantBoundaryLimit` are named constants.

**Where it sits.** Imported by `session`, `improv/cmd/caprica-place` and the Ferruccio
native module (`cmd/ferruccio`, `cmd/ferruccio-stage`, `internal/look`,
`internal/picking`, `internal/stagewire`, `internal/workingview`,
`internal/workspace`). It leans on
14 slayer packages including `set`. Not to be confused with `session`, which
draws; this prepares what a viewer shows.

**Start reading at.** `DESIGN.md`, then `DISPLAY-DESIGN.md`;
`construct.go` for `Construction`; `display.go` for `DisplayCache`.

**Notes.** `STAGED-WORKING-VIEW.md` is a design note for the staged view.
`session` imports it too, so it is shared, not viewer-only.
