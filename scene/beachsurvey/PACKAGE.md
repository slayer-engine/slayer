# scene/beachsurvey

rg search terms: beach survey, measured land, coarse bathymetry, Sites, New,
NewWithWater, beach id, cove, extinction, shoreline site

**What it is.** Stages measured land and coarse regional bathymetry for a
named beach site, as an `arid.Cove` plus two vectors. `Sites` lists the ids;
`NewWithWater` sets the water's extinction.

**Where it sits.** Leans on `arid`, `terrain`, `oceantex`, `materials`,
`scrith/maths/noise` and `scrith/scene/thing`. Nothing imports it (see Notes).
`doc/building.md` mentions it. Not to be confused with `scene/seaside`
(piers) or `scene/honopu` (one named coast).

**Start reading at.** `beach.go`.

**Notes.** Measured: no `.go` file imports it.
