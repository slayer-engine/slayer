# improv/cmd/coastcams

rg search terms: coast cameras, coast-low, coast-high, shore camera, generated planet, cameras verb, paste under cameras, --from, --body

**What it is.** A command that prints two cameras for a set's generated planet, ready to paste under the set's `cameras:`: `coast-low`, over the shore looking down, and `coast-high`, over the sea looking at the shore. It finds the shore from the planet's own ground, so running it again after a terrain change puts the cameras back on the coast. One verb: `cameras SET [--from X,Y,Z] [--height METRES] [--body NAME]`.

**Where it sits.** A main package; nothing imports it. It leans on `scene/generate`, `set` and `maths`. Not to be confused with `systemanchor` and `weatherlandmarks` (the `slayer system-anchor` and `slayer weather-landmarks` verbs), which also read a set and report positions but report a binary's bodies and weather points.

**Start reading at.** `main.go`; it is the only source file.
