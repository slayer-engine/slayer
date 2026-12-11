# render/emptyspace

rg search terms: empty space skipping, occupancy mask, occupancy grid,
brick, Mask, Build, Field, Options, DefaultOptions, fingerprint, policy.yaml,
interpolated grid, conservative

**What it is.** Prepares conservative occupancy for interpolated grids: it
builds a `Mask` that says which bricks of a grid can hold no density, so a
renderer may skip them. It does not alter a renderer's sample positions,
transport or field layout.

**Where it sits.** Leans only on `maths`. Nothing imports it (see Notes).
Not to be confused with `render/shortcut`, whose doc comment lists
empty-space skipping as a declared setting.

**Start reading at.** `build.go` for `Build`; `query.go` for asking the
mask; `policy.yaml` and `policy.go` for the picked budgets.

**Notes.** Measured: no `.go` file outside this directory imports it, and
`render/shortcut` does not import it, so the skipping is not connected.
Only its own tests use it.
