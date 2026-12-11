# census

rg search terms: lighting census, lighting comparison, render modes matrix, CPU reference, lamp-store, cached smoke lighting, sky looks, census report, MinFreeBytes, SLAYER_CENSUS_RUN, `RC-CONTROLS`

**What it is.** An opt-in diagnostic that inventories lighting comparisons over the registered numbered smokes. Each case is a smoke in a set of modes (`Modes`, `Matrix`): a CPU reference, GPU software traversal, native shadows and meshes, cached smoke lighting, lamp-store lighting and lamp-store with shared sky looks (per its README). `Compare` measures the difference between two frames; `Summarize` reports a saved run. A normal build or test does not render: drawing needs the `draw` tag and `SLAYER_CENSUS_RUN`. It checks free disc (`MinFreeBytes`, 30 GiB) before it writes.

**Where it sits.** Imported only by `door`, whose `lighting-census` verb (`slayer lighting-census --root DIR`) prints `Summarize`. It leans on `scrith/render/frame`, `render/colour`, `film`, `maths` and `scene/smoke`. Not to be confused with `slayer catalogue census`, which compares missions with the factory, or `door/census.go`, which counts a job's faces.

**Start reading at.** `README.md` for how to run it; `census.go` for modes and cases; `compare.go` for the difference measure; `INVENTORY.md` and `REPORT.md` for results.

**Notes.** The README says it covers numbered smokes, not every set or named scene. It is a lighting census, in the directory `census`; `door` imports it.
