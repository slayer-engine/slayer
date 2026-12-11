# scene/bodies/template

rg search terms: named bodies, Earth, Jupiter, Saturn, Mars, Venus, Pluto,
Charon, Sol, quasar, pulsar, magnetar, hot Jupiter, Halebopp, Hyakutake,
planet template

**What it is.** Named bodies: the planets and some moons, Pluto and Charon,
the Sun, a quasar, pulsar, magnetar, a hot Jupiter and two comets. Each
function (`Earth()`, `Jupiter()` and so on) returns a fresh `bodies.Body`
that callers can customise. One file per body.

**Where it sits.** Used by `scene/named`, `scene/smoke`, `scene/generate`,
`stage`, `set`, `gpu` and `trace`. Leans on `scene/bodies`, `scrith/scene/texture`,
`scrith/scene/swatches`, `scene/world`. Not to be confused with `scene/generate`,
which makes bodies from a handful of numbers and is checked against these.

**Start reading at.** `doc.go`; `helpers.go`; `earth.go` as an example.

**Notes.** Its doc comment says the physical values were entered from
memory and are unverified, and moon phases are composition choices, not
ephemerides.
