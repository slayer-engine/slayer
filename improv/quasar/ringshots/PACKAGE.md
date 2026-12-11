# improv/quasar/ringshots

rg search terms: ringshots, photon ring pictures, smoke 36, -shot bent
straight aimed diagram measure, -reach, -aim, close-in, shadow edge pixel,
band positions

**What it is.** A command. It draws the photon ring short's pictures from
smoke 36 (unchanged): its own world, seen from its own eye. `-shot` picks
`bent`, `straight` (the hole's field taken off), `aimed` (camera turned up
by `-aim`), `diagram` (the top-down picture) or `measure` (no picture:
where each band lies, and the close-in that shows the third image).
`-reach` sets the hole's reach in masses; the shipped shots use sixty.

**Where it sits.** Imports `trace`, `scene/smoke`, `scrith/scene/thing`, `film`,
`raw`, `maths`, `improv/quasar/rings` and `improv/quasar/diagram`. Nothing
imports it. It draws the pictures the `photonring` script labels.

**Start reading at.** `main.go` for the shots; `measure.go` for `measure`.

**Notes.** A reach of forty (smoke 36's) puts the shadow's edge about six
pixels low in the close-in, per its doc comment.
