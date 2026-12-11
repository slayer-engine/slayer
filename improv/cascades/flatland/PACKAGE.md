# improv/cascades/flatland

rg search terms: radiance cascades, two-dimensional test bed, Grid, NewGrid,
Cascades, Reference, MakePlan, Plan, Level, Field, Stats, ray marcher,
brute force reference, absorbing and emitting cells, Bands

**What it is.** A two-dimensional test bed for radiance cascades (Osborne
and Sannikov 2024). It holds a grid of absorbing and emitting cells, one
ray marcher, a brute-force reference solve (`Reference`) and the cascaded
solve (`Cascades`), and returns a `Field` and `Stats` from each so the two
can be compared.

**Where it sits.** Imported only by `improv/cascades/figure`, which draws
the paper's figure with it. It imports no slayer package. Not to be
confused with the renderer's own light transport under `trace`: this is a
flat study, not wired into any draw.

**Start reading at.** `cascades.go` for `Cascades` and the plan of levels;
`reference.go` for the brute-force answer it is held to; `grid.go` for the
cells.

**Notes.** Imported by one command only (measured with `rg`). The README
in `improv/cascades/` is the design.
