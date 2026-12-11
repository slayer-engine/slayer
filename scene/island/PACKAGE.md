# scene/island

rg search terms: sourced terrain, spherical world terrain, geographic
heights, Heights, Layers, NewLayers, Terrain, Prepared, Detail, Motion,
NewMotion, ProceduralGround, edge index, terrain mesh, normals

**What it is.** Prepares sourced geographic terrain in one spherical world.
A view selects geometry; source coverage and the world's frame stay fixed.
It layers height sources (`Layers`), builds terrain meshes with normals,
fills gaps procedurally (`ProceduralGround`) and can prepare patches over
a span of time (`Motion`).

**Where it sits.** Used by `improv/cmd/island` and `improv/searching`. Leans on
`scene/frame`, `scrith/scene/footprint`, `terrain`, `mesh`, `scrith/maths/noise`. Not to
be confused with `terrain`, the general terrain package, or `arid`, which
stages coves.

**Start reading at.** `terrain.go`; `source.go` for `Heights` and `Layers`;
`mesh.go`; `motion.go`.
