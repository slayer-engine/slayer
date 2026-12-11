# render/colour

rg search terms: develop linear light, exposure, bloom, highlight
compression, sRGB encode, Develop, Encode, Decode, Tone, false colour,
Grained, Masked, Stands, gauge, darkroom, print

**What it is.** The darkroom between a rendered frame and the screen. It
develops linear light into display colours: exposure, optional bloom,
highlight compression and sRGB encoding. It also makes false-colour layers
(`False`), film grain (`Grained`), masked bars (`Masked`) and a gauge.

**Where it sits.** Used widely: `door`, `gpu`, `hud`, `arid`, `improv/...`,
and several `cmd/` tools. The arithmetic is `ninjafilm/colour`'s; this
package keeps its names for its callers and hands every picture there. Leans
on `scrith/render/frame`, `render/carry`, `maths`. Not to be confused with
`ninjafilm/colour`, which holds the one definition of the print.

**Start reading at.** `colour.go` (`Develop`, `Tone`); `false.go` for false
colour; `gauge.go`.

**Notes.** Holds no copy of the print arithmetic of its own (its doc
comment says so; it imports `ninjafilm/colour`).
