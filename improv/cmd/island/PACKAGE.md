# improv/cmd/island

rg search terms: island, sourced terrain, geographic terrain in a sphere, render verb, sequence verb, forest, canopy, crown, landcover, mist, lasers, scene.schema.json, sequence.schema.json

**What it is.** A command that renders sourced geographic terrain (real elevation and land-cover data) in a declared sphere. Verbs: `render` (one picture from a scene plan, `scene.schema.json`) and `sequence` (a moving-camera sequence, `sequence.schema.json`). It also builds forests from plant books by land cover, with crowns, canopy area and mist floor, and adds clouds, lasers and volume lighting to the scene.

**Where it sits.** A main package; nothing imports it. It leans on about 20 slayer packages, among them `scene/island`, `scrith/scene/autopopulate`, `terrain`, `scrith/scene/shape/globe`, `manufacture`, `gpu`, `trace` and `camera`. Not to be confused with `scene/island`, the scene library it draws from; this command is the plan reader and the drawer.

**Start reading at.** `main.go` for the verbs; `plan.go` for the scene plan; `site.go` and `render.go` for building and drawing; `forest.go` for the forest.

**Notes.** About 30 non-test files in one main package. `session.go` is here although `session` is a separate top-level package; this command does not import it.
