# improv/cmd/orbital

rg search terms: orbital, culture orbitals, magnetar, counter-rotating bands, -cells, sextant cells, ansi frames, -keys, -far, terminal film, gap lights

**What it is.** A command that draws a pair of culture orbitals round a magnetar: two bands side by side on one axis, spinning opposite ways, with a gap between where lights run along the walls. Each is 1.84 million km in radius and 32,000 km wide. The eye is inside, above the gap. Default output is a PNG; with `-cells COLSxROWS` it writes no file and streams the scene to standard output as ANSI text frames (sextant cells, 24-bit colour). With `-keys` it takes the terminal over and draws one frame per key.

**Where it sits.** A main package; nothing imports it. It leans on `scene/named` (the scene), `render/cells` and `interfaces/terminal` (the terminal output), `gpu`, `trace` and `film`. Not to be confused with `improv/cmd/ring`, a single ring round the same kind of star.

**Start reading at.** `main.go` for flags and the PNG path; `cells.go` for the terminal path.

**Notes.** The test files are many and split by mode (`cells_*`, `plain_*`, `picks_*`); several carry `draw` in the file name.
