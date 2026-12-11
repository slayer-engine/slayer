# improv/moonlake/cueshow

rg search terms: cueshow, cue compiler command, what the lights do at one
moment, score.yaml, cues.yaml, seconds fps, key=value, strobe window,
rig beams colour sweep white magenta mist bar

**What it is.** A command. From the measured score and the cue sheet it
prints what the lights are doing at one moment, as key=value lines for
`lightshow` to obey: `cueshow score.yaml cues.yaml seconds [fps]`. The fps
bounds the window a note must start in to fire a strobe (12 unless given).

**Where it sits.** Imports `improv/moonlake/show`, which does the reading
and the fold; this is its command-line face. Nothing imports it. Run by
`improv/moonlake/render.sh` and by hand. Not to be confused with
`improv/moonlake/cues`, the same idea as a library.

**Start reading at.** `main.go`, which is short; then `../show/fold.go`
for the work.

**Notes.** Its output is read by `lightshow` and `slate` as text, so a
change in `show` shows up here as changed lines.
