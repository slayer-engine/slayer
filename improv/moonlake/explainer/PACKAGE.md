# improv/moonlake/explainer

rg search terms: explainer short, vertical mp4, explain panel under film,
-still -png, -film -score -cues -script -song, rig lamps, panel ground,
stage timing on stderr

**What it is.** A command. It draws `explain`'s panel under the finished
film, frame by frame, and writes a vertical mp4 with the song under it, or
one frame as a PNG to look at first. The short covers the span the script
names. `rig.go` is what moonlake supplies to `explain`: its clock, its six
lamps and the panel's ground.

**Where it sits.** Imports `improv/moonlake/explain`, `improv/moonlake/show`
and `interfaces/movie`. Nothing imports it. Not to be confused with
`explain`, the library, or `untraced`, which also draws that panel.

**Start reading at.** `main.go` for the flags and the film; `rig.go` for
what moonlake gives the panel.

**Notes.** `rig.go` here is unrelated to the package `improv/moonlake/rig`
beyond the name (it imports no `rig`, measured with `go list`).
