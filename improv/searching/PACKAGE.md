# improv/searching

rg search terms: Something answers, heard., glass hour, song edit, shoot,
RegisterSlayerScenes, Edit, Plan, Renderer, catalogue pullback, Gaia
catalogue, flow study, stage_*.go, observatory stages, shoot.yaml

**What it is.** The shoot for the wordless film "heard.", set to Glass
Hour: two observatories search the sky, the signal is answered, and the
view pulls back to the beings behind the answer. It holds a checked song
edit (`Edit`, read by `Read`), the plans for the catalogue and flow
shots, the renderer, and the stages that build each place as a scene.
`RegisterSlayerScenes` hands those scenes to the slayer tool.

**Where it sits.** Called by `door/cmd/slayer` (through `RegisterSlayerScenes`,
which `slayer scene-complexity` relies on) and by the command
`improv/cmd/searching`, which
prepares and previews the shoot. It imports 26 slayer packages,
including `scene/*`, `manufacture`, `gpu`, `beats`, `emit`, `lantern` and
`interfaces/movie`. Not to be confused with `improv/cmd/searching`, the command.

**Start reading at.** `README.md` for the film; `plan.go` and `shots.go`
for the edit; `slayer_scene.go` for the registration; `stage.go` for the
stages.

**Notes.** The package comment says "Something
answers" while the README titles the film "heard.": two names, one film.
