# scene/internal/beams

rg search terms: beams, Box, Rod, Span, dimensioned solids, piling, deck,
coastal structure parts, pier members

**What it is.** Makes the dimensioned solids used by coastal structures: a
box at a position and orientation (`Box`), a rod between two points
(`Rod`), and a deck span between two points (`Span`), each as a
`thing.Thing`.

**Where it sits.** An internal package, importable only below `scene/`.
Used by `scene/bay`, `scene/pier` and `scene/seaside`. Leans on `mesh`,
`maths` and `scrith/scene/thing`. Not to be confused with `render/beamstep`,
which is about light beams.

**Start reading at.** `beams.go`.
