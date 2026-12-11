# scene/honopu

rg search terms: Honopu, Na Pali coast, NewWithSea, NewWithWind, NewNoted,
NewWithDetail, cliffs, valley, surveyed relief, coastal elevation model window, sea cove

**What it is.** Stages surveyed relief along the Na Pali coast at Honopu: a
3,264 by 2,880 m window of NOAA coastal elevation model data with sand, rock and vegetation
shaded procedurally, as an `arid.Cove`. Constructors take wet or dry, a
detail level and sea parameters (wind, direction, extent, samples).

**Where it sits.** Leans on `arid`, `terrain`, `oceantex`, `mesh`,
`scrith/maths/noise`, `scrith/scene/thing`, `scrith/elements/earth/titan/over`. Nothing imports it (see Notes).

**Start reading at.** `README.md`; `cove.go` for the constructors;
`made.go`.

**Notes.** Measured: no `.go` file imports it. `sources.yaml` cites its
data file.
