# systemanchor

rg search terms: system anchor, locate, binary positions, primary companion drop, still time, drop-orbiting bodies, world coordinates, map coordinates

**What it is.** The work of `slayer system-anchor SET`. `Locate` reads a set and writes its first binary's primary, companion and drop in world coordinates, and any generated drop-orbiting bodies in map coordinates, at its authored still time. It does not advance or alter the scene, and does not construct a new orbit or claim stability.

**Where it sits.** Imported by `door` (`door/system_anchor.go`). It leans on `set`, `scene/generate`, `scrith/scene/thing` and `maths`. Not to be confused with `improv/cmd/coastcams` and `weatherlandmarks`, which also read a set and print positions.

**Start reading at.** `anchor.go`; `Locate` is the whole of it.
