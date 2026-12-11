# scene/smoke

rg search terms: smokes, numbered scenes, regression scenes, All, Get,
InGroup, Groups, Smoke, studio, bubbles, cola, webb, undrawn, milestone
render, inputs

**What it is.** Preserves rendering milestones as numbered scenes. Each
smoke has a stable number, name, scene and camera field of view, so a
regression traces to the capability it exercises. Smokes accumulate: a
passing smoke is not renumbered or changed silently.

**Where it sits.** Used by `door`, `gpu`, `session`, `render/cells`,
`render/smokejudge`, `render/smokecache`, `demo`, `improv/cmd/orbital` and
`census`. Leans on about 20 slayer packages, among them
`scene/*`, `manufacture`, `render/shortcut` and `ninjafilm/film`. Not to
be confused with `render/smokejudge`, which judges them.

**Start reading at.** `smoke.go` for `All`, `Get` and the list; `inputs.go`
for the files a smoke reads; `undrawn.go`; `studio.go`.
