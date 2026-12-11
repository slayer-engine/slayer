# interfaces/gif

rg search terms: looping gif, gif writer, gif encode, palette, MaxRate, CheckSize, frame rate gif, developed frames

**What it is.** Encodes a looping GIF from a stream of developed frames. `New` opens a writer for a path, size, rate and frame count; the palette is built in `palette.go`. `CheckSize` and `MaxRate` say what it will refuse.

**Where it sits.** Imported by `door` (`door/gif.go`, `door/maps.go`, `door/film.go`). It imports no other slayer package. Not to be confused with `interfaces/movie`, which writes mp4 with sound.

**Start reading at.** `writer.go` for `New` and the writer; `palette.go` for the colours.
