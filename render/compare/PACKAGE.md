# render/compare

rg search terms: compare terminal and raster, text render vs real, cell
comparison, Cells, Report, coarser resolution, terminal fidelity

**What it is.** Checks a terminal rendering against the raster rendering of
the same scene. `Cells` compares the real image with the text image, block
by block, and returns a `Report`.

**Where it sits.** Used by `door` and `render/smokejudge`. Leans on
`render/colour`. Not to be confused with `render/regioncompare`, which
compares named regions with pinned references.

**Start reading at.** `compare.go`.
