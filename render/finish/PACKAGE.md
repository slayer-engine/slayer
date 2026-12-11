# render/finish

rg search terms: develop a frame, film stock, print, Developer,
NewDeveloper, Titles, Plates, OpenPlates, Fit, Cut, Mean, motion blur
glimpses, titles drawn on frame, pfm plates

**What it is.** The darkroom end of a film. A frame comes in as linear
light and goes out as the picture a person watches, with titles drawn on
it. It reads a job only through its accessors, and knows nothing of how the
frame was traced, so frames made by another tool take the same road.

**Where it sits.** Used by `door`, `session` and `render/live`. Leans on
`job`, `render/colour`, `scrith/render/frame`, `render/carry`, `hud`, `raw` and
`ninjafilm`. Not to be confused with `render/colour`, which holds the tone
arithmetic; finish chooses the print or stock a job asks for.

**Start reading at.** `README.md` beside it for the design; `develop.go`
for `Developer`; `plates.go` and `fit.go` for frames rendered elsewhere.
Also `titles.go`.

**Notes.** `render/finish/mocks` holds the mock of `Titled`.
