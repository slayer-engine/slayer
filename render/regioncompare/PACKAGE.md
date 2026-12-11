# render/regioncompare

rg search terms: compare regions, region set, pinned reference, reference
plan, ApplyReferencePlan, WriteReferencePlan, WriteReport, WriteSheet,
SessionSource, JobSettingsDigest, ToneDigest, region report, sheet

**What it is.** Compares named regions of a picture with pinned reference
pictures. It reads a region set, asks a source for candidate and reference
pictures, compares their linear light, and returns numbers and a labelled
sheet. `WriteReport` and `WriteSheet` encode the result; the package does
not install files or publish a page.

**Where it sits.** Used by `door`. It joins the small `region*` packages:
`regionset`, `regionjudge`, `regionmanifest`, `regionref`, `regioninput`,
and also leans on `session` (to draw), `job`, `render/colour` and
`interfaces/sheet`. Not to be confused with `render/compare`, which
compares terminal against raster.

**Start reading at.** `README.md`; `compare.go` for the run;
`session_source.go` for drawing through `session`; `reference_plan.go`.
`session-wiring.md` is a design note in the folder.
