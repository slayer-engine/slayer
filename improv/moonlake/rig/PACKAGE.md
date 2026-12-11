# improv/moonlake/rig

rg search terms: light show rig, laser heads, figures, strobes,
searchlights, backlights, ship's beam, Layout, NewLayout, Toward, Sweep,
StrobeFires, StrobeFrame, Running, Lattice, places in metres

**What it is.** Where moonlake's light show stands and where it points:
the laser heads and the figures they throw, the strobes, the searchlights
and their moves, the backlights and the ship's beam. Every place is metres
east, north and up from the show's eye. It was lightshow's own geometry,
moved here unchanged so other callers use the same functions.

**Where it sits.** Imported by `improv/moonlake/lightshow` and
`improv/moonlake/untraced`, which draws the rig on other cameras. It
imports no slayer package. Not to be confused with `lights`, which draws
the light, or with `explainer`'s `rig.go`, which is the panel's data.

**Start reading at.** `rig.go` for the layout and the strobe functions;
`figures.go` for the laser figures; `light.go`.

**Notes.** `Lattice` is also defined in `lights` (`atmosphere.go`),
measured with `rg`. `lights` does not import `rig`.
