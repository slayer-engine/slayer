# take

rg search terms: shutter, motion blur, camera path sampling, glimpses, pace,
Cranked, Take, frame timing, exposure window, thing.Motion

**What it is.** Samples a camera path during a shutter opening. A pace (from
`Cranked(rate, shutter, glimpses)`) and a duration define the frames; each
frame holds timed camera placements, called glimpses. Slayer renders those
instants and `ninjafilm` integrates the light into one developed frame.
`Take(path, pace, length)` makes the takes.

**Where it sits.** Imported by `session`. It leans on 3 slayer packages
(`thing.Motion` among them). Not to be confused with `ninjafilm`, which
integrates the glimpses, or `film`, which describes the camera and film.

**Start reading at.** `take.go` (the only source file).

**Notes.** `take/mocks` holds the generated mock of `thing.Motion` used by its
tests.
