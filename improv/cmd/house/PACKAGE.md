# improv/cmd/house

rg search terms: house, shoebox, shoebox.yaml, saturn, camera front, -at asset stands, side by side cameras, develop raw, set file draw

**What it is.** A command that draws the shoebox from its set file (`improv/cmd/house/testdata/shoebox.yaml` by default): the house, its lights, the sky and Saturn, through the cameras the set names. One camera is drawn whole at the film's frame and its raw is written beside the picture, so it can be developed again at another exposure or white balance. Several cameras are drawn side by side at half the frame. `-at` says where an asset stands that a camera stands off from.

**Where it sits.** A main package; nothing imports it. It leans on `set`, `stage`, `trace`, `raw`, `maths` and `interfaces/file`. Not to be confused with `session`, which also draws a set file; this command stages it itself with `stage`.

**Start reading at.** `main.go` for flags and cameras; `draw.go` for the draw.

**Notes.** It reads `doc/sets.md` for what a set may say (per its doc comment). It stages a set directly through `stage` rather than through `session`; whether this is still needed: unclear.
