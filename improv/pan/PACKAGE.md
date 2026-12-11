# improv/pan

rg search terms: film of stills, pan and zoom over stills, window the
film's size, cut on a tune's bars, Cut, Read, pan script yaml, quick
upload, crop of real pixels, never scaled up

**What it is.** Makes a film of stills, each moved slowly under a window
the film's size, cut on a tune's bars, with the tune under it. A still is
traced once, a little larger than the film, and every frame is a real crop
of its pixels, so nothing is scaled up. `Read` reads the YAML script into
a `Cut`; `write.go` writes the film.

**Where it sits.** Imported by `improv/pan/cmd/pan`. It imports
`cheeptune`, `hud`, `interfaces/movie` and `job`. Not to be confused with
`improv/walk`, which makes labelled walks, or with the camera pans of the
tracer: this never traces.

**Start reading at.** `README.md` for the script and the design;
`script.go` for `Read`; `frames.go` for the crop under the window.

**Notes.** `write_darwin_draw_test.go` is darwin only, so the film writing
is tested on macOS alone.
