# render/cells

rg search terms: scene as frames, terminal source, cells Scene, Pace,
NewPace, Clock, Sampler, frame number to scene time, terminal.Source,
orbital preview

**What it is.** Renders a scene as a stream of frames for a terminal. A
`Scene` implements `terminal.Source`: a frame number and pixel size
determine a render at the matching scene time. `Pace` maps frame numbers to
scene time. It does not manage terminal windows or output.

**Where it sits.** Used by `improv/cmd/orbital`. Leans on `trace`, `film`,
`render/colour`, `scrith/render/frame` and `scrith/scene/thing`. Not to be confused with
`render/live`, which is the watch view for jobs; cells takes a ready world.

**Start reading at.** `cells.go` (`New`, `Scene`, `Pace`, `Sampler`).

**Notes.** `render/cells/mocks` holds the mock of `Clock`.
