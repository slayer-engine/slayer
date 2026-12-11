# improv/moonlake/scalepfm

rg search terms: scalepfm, scale a raw by stops, multiply light by two to
the power, half-float OpenEXR, below half precision, 23 stops, pfm in out

**What it is.** A command. `scalepfm in.pfm out.pfm stops` multiplies a
raw's light by two to the power of the given stops, so a frame kept as
half-float OpenEXR holds it. The scene's raw light sits near 1e-5 to
1e-8, below half's precision; scaled by the 23 stops `develop` gives the
moon, it sits near 0.01 to 100.

**Where it sits.** One file, `main.go`. It imports no slayer package and
nothing imports it. `render.sh` calls it with 23 stops.

**Start reading at.** `main.go`.

**Notes.** It reads and writes PFM inline, like `pfmstat`.
