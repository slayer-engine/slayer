# render/smokecache

rg search terms: smoke cache, cache key, executable hash, declared inputs,
Inputs, smoke render cache, comparison result cache, text.png, atomic
rename, machine-wide cache

**What it is.** Caches smoke renders and their comparison results. The key
holds the executable's hash, the contents of declared input files, smoke
number, dimensions, sampling and sensor. Entries are written in temporary
directories and renamed into place, so concurrent stores of one key are
safe.

**Where it sits.** Used only by `render/smokejudge`. Leans on `diskcache`.

**Start reading at.** `cache.go`; `source.go` for how inputs are found.
