# render/regionjudge

rg search terms: compare region light, mean absolute error, signed mean
difference, per channel, Compare, Report, Channels, isolated residual,
threshold, candidate vs reference

**What it is.** Compares two equally sized frames in linear light, before
display clipping. It reports mean absolute error per RGB channel, the
signed mean difference (candidate minus reference) per channel, and the mean
of the three errors as one distance.

**Where it sits.** Used only by `render/regioncompare`. Leans on
`scrith/render/frame` and `maths`. Not to be confused with `render/compare`,
which compares terminal against raster.

**Start reading at.** `README.md`; `compare.go`.
