# scenecomplexity

rg search terms: scene complexity, constructed scene geometry, scene-complexity verb, job yaml, --frames, --all, error rows, no draw, json line per frame

**What it is.** Reports the constructed geometry of the scene of a checked Slayer job without drawing a frame. `Write` takes job files and writes one JSON line per sampled frame: frame 0 by default, `first`, `last` or numbered frames with `Frames`, every frame time with `All`. A job or sample that fails stays visible as an error row and `Write` returns an error. It never calls `Frame`, traces no rays and opens no Metal device.

**Where it sits.** Imported only by `door`, whose `scene-complexity` verb (`slayer scene-complexity JOB.yaml...`) calls `Write`. It leans on `session` (to open and construct) and `job`. The caller registers the authored scenes first (`improv/searching`); `slayer` does at start, and a second registration is refused. Not to be confused with `tools/breakdown`, which counts lines of source, or `slayer catalogue maturity`, which counts a kind's parts.

**Start reading at.** `README.md` beside it for use; `scenecomplexity.go` for `Write`.

**Notes.** Per the README, Heard `listening` and `continuous-field` scenes are refused by `session` Open, as are smokes with bands, a gauge or a palette; they appear as error rows. The tool was `cmd/scene-complexity` with a verb `report`; the verb takes that verb's arguments directly.
