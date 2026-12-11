# vaults/caprica

rg search terms: caprica catalogue, Catalog, Load, RenderSource, Selected, Payload, authored caprica set, frame query, stage metadata, vault scopes, caprica-binary

**What it is.** Adapts an authored Caprica `authoring.Document` to persistent vault scopes and the frame query. `Load` and `New` build a `Catalog` over a `vaults.Store`; `select.go` picks what a camera view needs through `vaults/query`; `RenderSource` returns the set, its bytes and a view name for drawing. It stages metadata for inspection.

**Where it sits.** Imported by `vaults/inspect` and `door` (`door/vaults.go`). It leans on `vaults`, `vaults/authoring`, `vaults/query`, `set`, `scrith/scene/thing`, `maths` and `scrith/maths/noise`. Not to be confused with `vaults/authoring`, which only reads and writes the document.

**Start reading at.** `catalog.go` for `Catalog`; `load.go` for building one from a document; `select.go` for selection; `render.go` for `RenderSource`.

**Notes.** The `vaults` README says the catalogue does not yet decide what the renderer constructs: a selection is not proof of a complete lighting or geometry plan.
