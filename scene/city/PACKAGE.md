# scene/city

rg search terms: Griffith basin, Griffith Park, city builder, Builder,
AddGriffithBasinWithOptions, GriffithGround, ShotOptions, buildings,
haze, ground height function

**What it is.** Authored scenery for one place: the Griffith ridge and the
Los Angeles basin below it (street blocks, window lights, downtown towers),
as meshes in a world. `Builder` makes the ridge and basin
(`GriffithHill`, `LosAngelesBasin`); `AddGriffithBasinWithOptions` places
them with a heading, scale and relief scale; `GriffithGround` is the
authored relief. It does not claim DEM data.

**Where it sits.** Used by `session` and `improv/searching`. Leans on
`scrith/scene/thing`, `scrith/scene/shape`, `scrith/scene/medium`, `maths`, `scrith/maths/noise`. Not to
be confused with `manufactory/manufacture/cities`, which makes cities from the
manufactory.

**Start reading at.** `griffith.go`.

**Notes.** The package has no package doc comment (`go doc` prints none).
