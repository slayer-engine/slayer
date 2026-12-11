# render/tiles

rg search terms: tile an image, partition image, bounded rectangles, Each,
Refine, tile budget, memory budget per tile, full image coordinates

**What it is.** Partitions a full image into bounded rectangles while
keeping their coordinates in the full image. `Each` walks tiles of a given
side within a byte budget; `Refine` splits a rectangle further to fit.

**Where it sits.** It imports no slayer package. Nothing imports it (see
Notes).

**Start reading at.** `tiles.go`.

**Notes.** Measured: no `.go` file outside this directory imports
`render/tiles`; only its own tests do.
