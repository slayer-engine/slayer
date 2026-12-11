# scene/generate

rg search terms: generate planet, Planet, Derive, Make, planet from mass,
system generator, binary, coast, giant radii, limb, drop, relations,
Earth-like, caprica, Fortney

**What it is.** Makes bodies from a handful of numbers rather than by name:
a planet like Earth or like Jupiter, not Earth or Jupiter. A `Planet` is
mass, composition, spin, orbit, age and a seed; `Derive` works out what
follows and `Make` hangs the parts on a `bodies.Body`. Every relation is
cited in the code. The design is in `doc/system-generators-design.md`.

**Where it sits.** Used by `session`, `set`, `stage`, `improv/cmd/caprica-place`
and Ferruccio's workspace. Leans on `scene/bodies`, `scrith/scene/medium`,
`scrith/scene/swatches`, `scrith/scene/texture`, `scene/world`. Not to be confused with
`scene/bodies/template`, the named bodies it is checked against.

**Start reading at.** `doc.go`; `planet.go`; `make.go`; `relations.go`.
