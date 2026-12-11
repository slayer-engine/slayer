# demo

rg search terms: demo, first look, list smokes, show smoke, named scene, catalogue.yaml, preset, terminal preview, drawSmoke, drawNamed, external data needs

**What it is.** The work of `slayer demo`: it lists and draws Slayer's numbered smokes and named scenes with modest first-look settings. `List` says the shipped scenes and the smokes, with the external data each needs. `ShowSmoke` draws a smoke in process from `scene/smoke`; `ShowNamed` runs the matching command in the checkout as a subprocess (`runDemo`). Either can also show the picture as terminal cells. The settings come from the embedded `catalogue.yaml`.

**Where it sits.** Imported by `door` (`door/demo.go`), which reads the call, checks the flags and says the page. It leans on `scene/smoke`, `trace`, `film`, `interfaces/terminal` and `interfaces/file`. Not to be confused with `door`'s `list` verb, which says what there is to draw from each registry, or `slayer catalogue`, which is about the manufactory.

**Start reading at.** `door/demo.go` for the words and flags; `catalogue.go` and `catalogue.yaml` for the presets; `smoke.go`, `show.go` and `terminal.go` for drawing and display.

**Notes.** A smoke drawn here is a preview and carries no verdict from smokejudge (its own comment says so). `defined.go` defines named constants `nothing`, `one` and `halves` for 0, 1 and 2. This was `cmd/demo` before it became a verb of `slayer`.
