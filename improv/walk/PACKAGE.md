# improv/walk

rg search terms: walk through a set, vertical short, labels pointing at
places, panel under the picture, Short, Frame, script yaml, panes, Pinhole
camera, Caption, Words, Wrapped, Laid, SongSpan, PaneViewer

**What it is.** Makes short vertical films that walk a stranger through a
set: a traced picture with labels pointing at real places, and a panel
naming what is looked at, its numbers and a sentence. It reads the script
(`script.go`), projects each place through the picture's camera
(`camera.go`, `place.go`), draws labels and panes, and offers the drawing
helpers `Caption`, `Words`, `Wrapped`, `Laid`, `Fill`, `Disc` and `Mix`.

**Where it sits.** Imported by `improv/cloudsea/shorts`, `improv/magnetar`,
`improv/moonlake/untraced`, `improv/moonlake/walkthrough`,
`improv/quasar/compose` and `improv/quasar/hosted`. It imports `hud`,
`interfaces/movie`, `maths` and `set`. Not to be confused with
`improv/host`, which adds the host over frames, or `improv/pan`.

**Start reading at.** `README.md` for the design and what a set supplies;
`script.go` for the script; `short.go` for a short and its frames.

**Notes.** Nothing in it knows moonlake (its README), though the commands
that use it are all under `improv/`.
