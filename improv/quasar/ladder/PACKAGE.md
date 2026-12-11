# improv/quasar/ladder

rg search terms: pull-back in steps of ten, powers of ten, Ladder,
NewLadder, Step, Thing, scale ladder, marked dot a tenth of the width,
jets of the largest black holes

**What it is.** The pull-back in steps of ten: frames each ten times
wider than the last, from something a person knows out to the jets of the
largest black holes, each holding the frame before it as a marked dot a
tenth of its width. A `Thing` has a size; a `Step` says which things are
big enough to see (a pixel or more) and small enough to fit. `NewLadder`
builds it from a first width and a list of things.

**Where it sits.** Imported by nothing, not even a test (measured with
`rg`). It imports no slayer package. It holds the steps of ten for the
pull-back.

**Start reading at.** `ladder.go`, the whole package.

**Notes.** Unreferenced by any Go file. Each step is its own picture,
drawn in its own units; twenty powers of ten cannot be one traced move.
