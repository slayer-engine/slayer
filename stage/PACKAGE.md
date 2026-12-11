# stage

rg search terms: build the world for the tracer, set to world, Add,
AddEpochCPUWorld, Blackbody, Colour, Lens, Print, SeaFor, DirectMoon, Moonward,
relief patches, epoch body orientation

**What it is.** Builds a set's world for the tracer: each piece the set file
says, made as the tracer holds it. A set says what is there and `stage` makes
it: a box as triangles, a black body's light from celestial, its colour through
`observer`. `Add` puts a `set.World` into a `thing.World`; `Lens` and `Print`
turn the set's film into a pinhole and a tone; helpers make the sea, the moon,
the sun in space and relief patches.

**Where it sits.** Imported by `session`, `gpu`, `door`, `improv/cmd/house`,
`improv/cmd/caprica-place`, `weatherlandmarks` and the Ferruccio native
workspace. It leans on 20 slayer packages, including `set`, `manufacture`,
`observer`, `emit`, `film` and `moonlight`. Not to be confused with `set`
(reads) or `session` (stages for a whole draw and draws; `stage` is the part
that turns a set's world into tracer things).

**Start reading at.** `AUTHORSHIP.md` for how authored pieces are made;
`stage.go` for `Add`; `build.go` for building one piece.
