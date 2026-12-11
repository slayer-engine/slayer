# door

rg search terms: slayer command, verbs, draw, assess, develop, prove,
list, tunes, cache, watch, edit, schema, compare-regions, job document,
Tool, Env, pzm tool, front door, pre-flight, test-slay, clay ball

**What it is.** Slayer's front door: the `slayer` tool, built on puzzlemouth (pzm), and
its verbs. draw, assess, develop and prove take a job document; list, tunes, cache and
lighting-census (`lighting.go`, prints a saved census from `census`) take none. sources
(`sources.go`, words fetch, check, path and verify, the work in `sources`) takes a word
and its keys.

system-anchor, weather-landmarks and vaults (`system_anchor.go`, `weather_landmarks.go`,
`vaults_verb.go`) read a set or a document and print; each one's work is in
`systemanchor`, `weatherlandmarks` and `vaults/inspect`. demo (`demo.go`, words list and
show, the work in `demo`) lists and draws the numbered smokes and named scenes as a
first look. watch, edit, schema and compare-regions are declared in `tool.go` and
`region_comparison.go`.

It joins job, session, render/finish, interfaces/movie and cheeptune, and draws nothing
itself. Pre-flight checks resolved settings and the default Metal device.
Workload-preflight (`workload_preflight.go`) is not that: it compares a stored process
peak, by exact key, with host numbers given as flags, by `render/workload`. Test-slay
uses the still pipeline to draw a small golden set and validate its rendered light.

Beats (`beats.go`) estimates a track's beat grid and writes a new score, by
`beatsanalysis`. Caprica-lookbook (`caprica_lookbook.go`) writes an HTML page of twelve
finished views from a JSON manifest, by `capricalookbook`. Scene-complexity
(`scene_complexity.go`) writes a JSON row of constructed geometry for each frame time
asked of each job, by `scenecomplexity`, and draws nothing.

catalogue (`catalogue.go`, words list, resources, inventory, census, hash, maturity,
render and pdf, the work in `catalogue`) takes a word and that word's own flags. voxels
(`voxels.go`, word carve, the work in `scrith/scene/voxel/carve`, its page `voxels-carve.md`)
carves a .vox model from a spec.

**Where it sits.** Built into `cmd/slayer`, the only importer. Calls
`session` to draw. Not to be confused with `session` (the engine) or
`job` (the job document's shape).

**Start reading at.** `README.md` beside it for the design; `tool.go`
for the verb list; `draw.go` for the draw verb; and
`preflight-design.md` for the diagnostics.

**Notes.** It imports 42 slayer packages directly, including
`scene/smoke`, `scene/named` and `manufacture`, so some verbs reach past
session to the builders. `doc.go` names five verbs; `tool.go` declares
more (cache, watch, edit, schema, compare-regions).
