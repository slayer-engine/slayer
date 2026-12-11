# weatherlandmarks

rg search terms: weather landmarks, scan, paired camera, weather checkpoint, strongest spin, latitude longitude grid, body-space features, pinhole projection

**What it is.** The work of `slayer weather-landmarks SET`. `Scan` reads the set's first generated flowing body, its cached GPU weather checkpoint, and its disc and second cameras. It samples spin on a one-degree grid, picks the strongest two points at least twenty degrees apart that both cameras see lit, and projects them with pinhole geometry. It writes nothing and never runs the weather; the points are candidates, not proof of structures.

**Where it sits.** Imported by `door` (`door/weather_landmarks.go`). It leans on `weather`, `stage`, `set`, `scene/generate` and `maths`. Not to be confused with `improv/cmd/weather`, which runs and draws the weather.

**Start reading at.** `scan.go`; `Scan` is the whole of it.

**Notes.** `Scan` is over fifty lines and was moved as it was, byte for byte in its body. Its success path has no test; split it once a test holds it. It finds the cache by the process environment.
