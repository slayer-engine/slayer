# improv/moonlake/seawater

rg search terms: seawater, flooded crater water, oceantex from moonlake's
camera, moon as sun, sky raw reflection, MOONREF, radiance per unit of
irradiance, pfm out width height seconds wind

**What it is.** A command. It draws the flooded crater's water as
`oceantex` sees it from moonlake's camera, lit by the moon as its sun and
reflecting a raw of the scene as its sky, and writes oceantex's radiance
(per unit of the moon's irradiance on the water) as a PFM.
`seawater out.pfm width height seconds wind sky.pfm`. MOONREF names a
plain plate to take the moon's light from.

**Where it sits.** Imports `oceantex` only. Nothing imports it.
`seamatte` lays its output into the raw. Not to be confused with
`improv/moonlake/ocean`, the library that does a similar set-up.

**Start reading at.** `main.go`.

**Notes.** `ocean` (which `omnipositor` uses) and this command both set up
oceantex for moonlake's camera, separately: this imports `oceantex`, not
`ocean` (measured with `go list`).
