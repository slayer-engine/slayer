# improv/moonlake/mistlake

rg search terms: mistlake, moonlit mist on a lake, over a raw, strength
seed, forward scatter along moon column, far shore, top bottom shore
elevation, pfm in out

**What it is.** A command. It lays moonlit mist over a raw: the mist takes
the moon's colour from the raw's brightest pixels, is densest toward the
far shore, loosens and grows toward the camera, laps a little above the
shore and is brightest along the moon's column.
`mistlake in.pfm out.pfm top bottom shore strength seed`.

**Where it sits.** Imports `improv/moonlake/mist`, which does the work.
Nothing imports it. It is called by `render.sh`. Takes its elevation
arguments as `mirrorlake` does.

**Start reading at.** `main.go`, which only reads the arguments and calls
`mist.Apply`; the mist is in `../mist/mist.go`.

**Notes.** Compare `omnipositor`, which calls `mist` in process instead of
through this command.
