# improv/moonlake/lightshow

rg search terms: lightshow, lights for one moment, plate and mask, pfm,
sky.pfm front.pfm, strobes, club lasers, haze shafts, mirrors, strobe
level on stdout

**What it is.** A command. From the plate (the scene's raw) and a mask (the
same scene against a sky-filling disc, so only the sky is lit) it adds
strobes behind the rim, tree shafts through the haze and club lasers. It
writes the sky for the water to reflect and the front (beams below the far
shore) and prints the strobes' level.
`lightshow plate.pfm mask.pfm sky.pfm front.pfm seconds`.

**Where it sits.** Imports `improv/moonlake/rig` only. Nothing imports it.
Its input state comes from `cueshow`'s lines. Not to be confused with
`improv/moonlake/lights`, the in-process CPU library, which does not
import it.

**Start reading at.** `main.go`, the whole program.

**Notes.** One 1,852-line `main.go` with its own `haze`, `strobes`,
`lasers`, `ufoBeam` and fire functions; `lights` has the same names
(`Haze`, `AddStrobes`, `AddUFOBeam`) and neither imports the other
(measured with `rg` and `go list`). Units are the moon disc's light.
