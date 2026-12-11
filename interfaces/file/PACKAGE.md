# interfaces/file

rg search terms: write png, PNG, SequencePNG, SequencePNGHash, frame hash, Block, Grow, enlarge pixels, whole-pixel blocks, image to file

**What it is.** Writes a rendered image to a PNG file. `PNG` enlarges the picture in whole-pixel blocks (`Block`, `Grow`) so a coarse render is readable; `SequencePNG` writes one frame of a sequence, and `SequencePNGHash` also returns the SHA-256 of the frame.

**Where it sits.** Imported by 29 files (measured with rg), among them `door`, `hud`, `interfaces/sheet` and many `cmd/` mains. It imports no other slayer package. Not to be confused with `interfaces/movie` and `interfaces/gif`, which write films, or `interfaces/sheet`, which builds a contact sheet from images.

**Start reading at.** `file.go`, which is the whole package.
