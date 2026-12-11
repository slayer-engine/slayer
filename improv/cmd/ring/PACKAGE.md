# improv/cmd/ring

rg search terms: ring, ring of triangles, magnetar ring, mirror inner face, sgr 1806-20, flare fireball, -around, -bands, false colour, mesh picture

**What it is.** A command that draws a ring of triangles round a magnetar: a band, mirror on its inner face and dark on its outer. Its stated first job is to put slayer's meshes in a picture. The magnetar is SGR 1806-20 from `scene/bodies/template`; the scene is `scene/named`'s ring. This command parses flags, asks for the scene and draws it, with a false-colour picture beside it when `-bands` asks.

**Where it sits.** A main package; nothing imports it. It leans on `scene/named`, `trace`, `film`, `render/colour` and `interfaces/file`. Not to be confused with `improv/cmd/orbital`, two counter-rotating bands round a magnetar.

**Start reading at.** `main.go`.

**Notes.** Its doc comment says "there is no smoke of them yet" for meshes; I did not check whether that is still true.
