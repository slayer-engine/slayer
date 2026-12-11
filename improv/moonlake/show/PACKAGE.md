# improv/moonlake/show

rg search terms: score and cue sheet, ReadScore, ReadSheet, Sheet.At,
Moment, beat grid, measured beats, bar and beat, chant, cue fold, strobes
floods searchlights, score.yaml, cues.yaml

**What it is.** Moonlake's reading of its music and its cue sheet.

`ReadScore` reads `score.yaml`: the measured beat grid, which beats were
measured and which were carried through a break, and the transcribed
tracks (bass, lead, chant). `ReadSheet` reads `cues.yaml` against a score,
placing every cue on the grid and refusing one at a missing bar or
naming a figure lightshow does not play. `Sheet.At` folds the cues up to
a moment into a `Moment`.

**Where it sits.** Imported by `cueshow`, `explainer`, `metronome`,
`untraced` and `walkthrough`, and by `explain`'s tests. It imports no
slayer package. Not to be confused with `cues`, which parses the same two
files for `omnipositor`.

**Start reading at.** `doc.go` for the contract; `score.go`, `sheet.go`
and `grid.go` for reading; `fold.go` for the fold.

**Notes.** Overlaps `improv/moonlake/cues` (see there). It holds code that
once sat in `cueshow`'s and `metronome`'s `package main`.
