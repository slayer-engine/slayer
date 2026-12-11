# improv/cmd/moonrise

rg search terms: moonrise, full moon behind a tree, long lens, imax frame, 2000 mm lens, raw pfm, -stops, -kind norway, preview png, linear light

**What it is.** A command that draws a full moon rising behind a tree on the earth through a long lens, written as a raw (`.pfm`, the linear light of every pixel) for developing afterward, with an optional preview PNG. The moon's size and distance follow NASA's moon fact sheet; the frame is IMAX's, 1.43 to 1. The scene itself is `scene/named`'s moonrise; this command keeps the film, the lens and the development.

**Where it sits.** A main package; nothing imports it. It leans on `scene/named`, `trace`, `film`, `raw`, `render/colour` and `scrith/render/frame`. Not to be confused with `improv/cmd/ring` and `improv/cmd/orbital`, which are the same kind of command for other named scenes.

**Start reading at.** `main.go` for flags; `draw.go` for the draw.

**Notes.** Its doc comment names where the moon stands, the earth's colour and white light as "picked", not measured.
