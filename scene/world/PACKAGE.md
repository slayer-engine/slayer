# scene/world

rg search terms: planetary terrain, hexagonal grid, plates, Biome,
World, Terrain, Ground, Relief, ReliefPatch, Feature, Volcano, Canyon,
Plateau, sea level, rainfall, Look, land share

**What it is.** Generates planetary terrain and biomes on a hexagonal grid.
Continental plates sit higher than oceanic ones; converging plates make
mountains or trenches, diverging plates rifts or ridges; noise adds
roughness and sea level submerges the requested share of tiles. Latitude
and elevation set cold, distance to sea sets rainfall. The surface is
computed once and queried by tile. Also relief patches and features.

**Where it sits.** Used by `scene/bodies`, `scene/bodies/template`,
`scene/generate`, `scene/smoke` and `improv/cmd/caprica-place`. Leans on `maths`,
`scrith/maths/hexes`, `scrith/maths/noise`, `scrith/maths/strategies/scrooge`, `scrith/scene/texture`.
Not to be confused with the top-level `terrain` package, or `scrith/scene/autopopulate`.

**Start reading at.** `world.go`; `fine.go`; `relief.go`; `feature.go`.

**Notes.** Its doc comment says the model was carried over from Miami.
