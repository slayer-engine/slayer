# improv/moonlake/seamatte

rg search terms: seamatte, lay the water below the far shore, sea into
raw units, moon irradiance, moon disc solid angle, moonradius, top bottom
shore, `FRONT`, pfm raw sea out

**What it is.** A command. Below the far shore, a raw becomes oceantex's
water brought back into the raw's units by the moon: the water's units are
the moon's irradiance, so each channel is multiplied by the moon disc's
light and its solid angle. `seamatte raw.pfm sea.pfm out.pfm top bottom
shore moonradius`.

**Where it sits.** Imports `improv/moonlake/matte`, which does the blend.
Nothing imports it. Takes the sea from `seawater`. Not to be confused
with `matte`, the library, or `mirrorlake`, the older plain mirror.

**Start reading at.** `main.go`, then `../matte/matte.go`.

**Notes.** None found.
