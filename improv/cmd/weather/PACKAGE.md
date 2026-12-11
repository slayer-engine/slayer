# improv/cmd/weather

rg search terms: weather, planet weather, still air, vorticity, bands air, flow torn, latitude longitude png, every so many seconds, named scene weather

**What it is.** A command that runs a planet's weather from still air and draws what it makes: its vorticity, and its bands' air as the flow has torn them. Each is a PNG, latitude and longitude straight across, written every so many seconds of the planet's time. It is the named scene `weather` (in `scene/named`), which a job also draws through `slayer draw`.

**Where it sits.** A main package; nothing imports it. It imports only `scene/named`. Not to be confused with the top-level `weather` package (the weather model it runs) or `weatherlandmarks` (`slayer weather-landmarks`), which reads a saved weather checkpoint.

**Start reading at.** `main.go`; `render_test.go` for what it writes.

**Notes.** The same scene is reachable through `slayer draw`, so this is a second command for it, per the doc comment.
