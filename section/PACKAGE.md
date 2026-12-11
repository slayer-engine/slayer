# section

rg search terms: frame sections, draw a piece at a time, keep unchanged piece,
Split, Between, Change, Sight, SightOf, drift, redraw, frame observation,
bounds visibility

**What it is.** Divides a frame into square sections and says which of them a
body can show in, from the body's own bounds, with no ray traced. A frame can
then be drawn a piece at a time, and a piece nothing has changed in can be
kept. `Split` cuts a frame; `SightOf` finds the sections a camera can see;
`Between` compares two worlds and says what changed.

`FrameObservation` gives a staging pass each tile's scrooge footprint
(`EachTile`) and says whether a tile can see a box (`Sees`).

**Where it sits.** Imported by `session` and `scene/named`. It leans on `film`,
`maths`, `scrooge`, `scrith/render/frame`, `scrith/scene/medium`, `scrith/scene/texture` and
`scrith/scene/thing`. Not to be confused with `session/region.go` and
`trace/region.go`, which draw a rectangle of a frame.

**Start reading at.** `section.go` for `Split`; `kept.go` and `redraw.go` for
reuse; `drift.go` for change.
