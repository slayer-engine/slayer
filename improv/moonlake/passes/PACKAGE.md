# improv/moonlake/passes

rg search terms: passes, one set per fixture, moonlake-pass, light adds,
fixture alone, sets/moonlake.yaml, heading and azimuth, overhead, fire,
west rise flanks

**What it is.** A command. `passes sets/moonlake.yaml sets` writes one set
per stage fixture, `sets/moonlake-pass-NAME.yaml`, each being
`sets/moonlake.yaml` with the moon's light and disc off and that one
fixture (or the overhead, or the fire) standing in it. A render of each is
the scene lit by that fixture alone, and the show mixes them per frame.

**Where it sits.** Imports no slayer package; nothing imports it. Its
output sets are drawn by hillside, and the show reads the results. Not to
be confused with `lights`, which draws fixtures; this only writes the sets.

**Start reading at.** `main.go`; its doc comment gives the fixture
positions and the heading rule (azimuth is 90 plus the heading).

**Notes.** None found.
