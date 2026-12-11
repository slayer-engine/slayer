# hud

rg search terms: heads-up display, overlay text, bars and labels, cell layout,
sextants, Hud, Element, Bar, Label, Frame, Gauge, Blocker, Seen, theme, span

**What it is.** Draws text, frames, bars, gauges and labels over a finished
scene picture. Elements sit in screen space, so scene lighting does not touch
them. A drawer changes only the cells its elements cover. The same cell layout
shows as glyphs in a terminal (`terminal.go`) or as pixels in a raster output
(`picture.go`). A label anchored in the world can ask a `Blocker` whether it is
hidden (`Seen`).

**Where it sits.** Used by `session`, `render/finish`, `cmd/grissom` and
`improv/moonlake/*`, `improv/pan`, `improv/walk`. It leans on `film`,
`interfaces/terminal`, `maths`, `scrith/scene/shape` and `scrith/scene/thing`. Not to be
confused with `session/hud.go` or `set/hud.go`, which read and stage the
set file's hud keys; this package draws them.

**Start reading at.** `hud.go` for `Hud` and the drawer contract; `elements.go`
for the element types; `theme.go` and `default.css` for the look.

**Notes.** `hud/mocks` holds the generated mock of `Blocker`.
