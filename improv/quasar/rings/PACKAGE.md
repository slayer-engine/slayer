# improv/quasar/rings

rg search terms: photon ring, black hole that does not spin, geodesic,
direct image, later images, Arriving, Step, PaceIn, disc crossing, bands,
lens, Schwarzschild, shadow edge

**What it is.** Follows light past a black hole that does not spin and says which image
of its disc each ray brings back: the direct image, the one from light that went once
more round, and so on. The thin bright ring at the shadow's edge is these later images.
It is the arithmetic for the photon ring short: the march is celestial's hole, stepped
as `trace/field.go` steps it, and the code in `bands.go`, `path.go` and `pixels.go`
places the bands.

**Where it sits.** Imported by `improv/quasar/diagram`, `ringshots` and
`photonring`'s test. It imports no slayer package. Not to be confused with
`trace`: the march goes on to a far radius, and the disc is a plane with
no thickness (its doc comment).

**Start reading at.** `doc.go` for the two deliberate differences from the
tracer; `path.go` for the march; `bands.go` for the images.

**Notes.** It copies the tracer's stepping rather than importing it
(it imports no `trace`, measured with `go list`).
