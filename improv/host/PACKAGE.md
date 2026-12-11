# improv/host

rg search terms: host over frames, zappy, host clips, flicker, jump on the
kicks, Tune, Moment, intro clip, resting speaking angry flash quiet, seeded
motion, short's host

**What it is.** It lays a short's host over its frames in time with the
music: small at the foot of the picture, drifting and flickering, jumping
on the kicks, showing the clip that fits the moment, and kept inside a box
the caller gives. It also puts an intro clip and a line of words before the
short, and writes the film with the tune's own sound. It knows nothing of
what the short is about.

**Where it sits.** Imported by `improv/magnetar` and `improv/quasar/hosted`.
It leans on `cheeptune`, `interfaces/movie` and `scrith/maths/noise`. The frames
come from any function of a frame number, such as `improv/walk`'s
`Short.Frame`. Not to be confused with `walk`, which draws the labels and
panel; this draws only the host.

**Start reading at.** `doc.go` for the contract; `moment.go` for the pure
parts (which clip, where, how bright); `show.go` for the film.

**Notes.** The motion is seeded, so a frame drawn twice is the same frame.
