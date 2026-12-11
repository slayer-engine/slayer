# session

rg search terms: stage and draw, Run, hillside, set file draw, sequence of
frames, Ask, Planned, LiftSequence, TendTerrain, afloat, space stage,
undrawn refusal, render queue entry

**What it is.** The engine between a description and a picture. Given a set
file, a sequence of frames or a hillside of made things, it stages the scene
(terrain, sky, light, things) and draws it, writing through render/finish.
`Run` is the whole of it.

**Where it sits.** Called by `improv/cmd/hillside`, `door/cmd/slayer`, `door`, Azazel's `engine` and
`cmd/azazel`, `scenecomplexity`, `render/regioncompare`, the Ferruccio native workspace,
`improv/moonlake/omnipositor` and `improv/searching`. It leans on 73 slayer packages
directly (measured with `go list`), from `set` and `manufacture` to `gpu` and `trace`.
Not to be confused with `door`, which is the command surface and draws nothing, or
`set`, which only reads.

**Start reading at.** `run.go` for `Run`; `afloat.go` for the space stage;
`undrawn.go` for the refusal of set features not yet drawn.

**Notes.** Its doc comment still opens with "a hillside of made things": it
grew up as hillside's engine and carries both jobs. `REGIONS.md` beside it
covers drawing a rectangle of a frame. Many files here (`fire_front.go`,
`fuel_bed.go`, `hud.go`, `face_camera.go`) share names with files in `set`:
`set` reads the key, `session` stages it.
