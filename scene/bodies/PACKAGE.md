# scene/bodies

rg search terms: planet, star, black hole, Body, NewBody, Place, moons,
rings, accretion disc, atmosphere, ground, satellite orbit, kilometres
kilograms, parts, relief cube

**What it is.** Assembles planets, stars and black holes from scene parts.
A rocky planet combines ground, atmosphere and moons; a gas giant adds
rings; a black-hole scene adds an accretion disc. `NewBody` checks name,
kind, size and mass and hangs the parts; `Place` adds them to a world and
times satellite orbits from the primary's mass.

**Where it sits.** Used by `session`, `stage`, `scene/named`, `scene/smoke`,
`scene/generate` and `scene/bodies/template`. Leans on `scrith/scene/medium`,
`scrith/scene/shape`, `scrith/scene/texture`, `scrith/scene/thing`, `scene/world` and `maths`.
Not to be confused with `scene/bodies/template` (named bodies) or
`scene/generate` (bodies from numbers).

**Start reading at.** `bodies.go` for the doc comment and `Place`;
`body.go` for `NewBody`; `parts.go`; `quantities.go` for typed units.

**Notes.** Per its doc comment, a physical figure without a source named
beside it is not yet verified.
