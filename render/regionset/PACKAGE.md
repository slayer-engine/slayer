# render/regionset

rg search terms: region set, comparison regions, rectangles, Region, Set,
Read, threshold, left top width height, region yaml, job path

**What it is.** Reads the file that lists the rectangles used to compare
part of a picture: one job, a positive finite threshold in linear light, and
a nonempty list of named regions with left, top, width and height in the
complete frame. All fields are required and names are unique.

**Where it sits.** Used by `door` and `render/regioncompare`. It imports no
slayer package. Not to be confused with the top-level `set` package, which
reads scene set files; this one reads region lists only.

**Start reading at.** `README.md` for an example; `set.go`.
