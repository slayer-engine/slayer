# treebolt

rg search terms: trees.bolt, bbolt, GPU tree cache, acceleration tree cache,
least recently used, rewrite file, Open, Put, Get, Touch, Absorb, Stale,
cache home

**What it is.** The one bbolt file the GPU's trees are kept in between runs
(`trees.bolt` in the cache home) and what keeps it bounded. Bucket "trees" has one entry
per tree, keyed by a sha256 of the program and the faces; bucket "used" holds each
tree's last-use time. bbolt never gives pages back, so the bound is kept by rewriting
the file under its lock into a new file and renaming it over the old. `Open`, `Get`,
`Put`, `Touch`, `Absorb`, `Stale` and `Look` are the operations.

**Where it sits.** Imported by `gpu`, `session` and `door`. It imports no
slayer package. Not to be confused with `diskcache`, which finds the cache
directory.

**Start reading at.** `treebolt.go` (the only source file); the doc comment
explains the lock and the swap.
