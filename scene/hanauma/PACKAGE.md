# scene/hanauma

rg search terms: Hanauma Bay, Oahu, NOAA coastal elevation model, cove, wet, terrain window,
reef bay, New, hawaii topobathy

**What it is.** The Hanauma Bay terrain and its scene materials, as an
`arid.Cove` from `New(wet)`. A resampled subsection of NOAA's Hawaii coastal elevation model
topography and bathymetry, held as gzipped binary files beside the code.

**Where it sits.** Used by `scene/named` only. Leans on `arid`, `terrain`,
`oceantex`, `scrith/scene/shape`, `scrith/scene/thing`, `scrith/maths/noise`. Not to be confused
with `scene/honopu`, another Hawaii coast, which nothing imports.

**Start reading at.** `README.md` for the source and checksum; `cove.go`;
`ground.go`.
