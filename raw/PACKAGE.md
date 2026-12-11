# raw

rg search terms: raw frame, PFM, linear RGB, long exposure, Sum, Read, Write,
develop at a different exposure, float image, kept frame

**What it is.** Stores a rendered frame as linear RGB before development,
keeping values above display white. Files are PFM: a three-line header, then
32-bit RGB samples, bottom row first. `Write` saves a frame, `Read` loads one,
and `Sum` adds frames into a long exposure. Coverage and depth are not stored.

**Where it sits.** Imported by `door`, `improv/cmd/house`, `improv/cmd/island`,
`improv/cmd/moonrise`, `improv/cmd/orbital` and `burning-trousers/*`. It leans on
`scrith/render/frame`. Not to be confused with `render/finish`, which develops a
frame to display values.

**Start reading at.** `raw.go` (the only source file).
