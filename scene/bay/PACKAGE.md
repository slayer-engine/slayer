# scene/bay

rg search terms: Aquatic Park, Alcatraz, Golden Gate, San Francisco Bay,
Municipal Pier, Hyde Street Pier, NewAquaticParkCove, Grid, landmarks,
3DEP crop, cove, piers

**What it is.** Builds the distant landmarks of the Aquatic Park shot in San
Francisco: Alcatraz (land from an included USGS 3DEP crop, plus original
building geometry), the Golden Gate, the cove and the piers. The helpers do
not set lights, camera or sea conditions.

**Where it sits.** Leans on `arid`, `terrain`, `oceantex`, `mesh`,
`scene/pier`, `scene/internal/beams` and `scrith/scene/thing`. Nothing imports it
(see Notes). Not to be confused with `scene/seaside`, which stages four
other piers.

**Start reading at.** `README.md` for coordinates and scale; `alcatraz.go`;
`piers.go`; `cove.go` for `NewAquaticParkCove`.

**Notes.** Measured: no `.go` file outside the directory imports it.
Holds two `.tif` data files beside the code.
