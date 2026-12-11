# sets

rg search terms: golden set, clay ball, embedded set, test-slay

**What it is.** The data for the golden scenes. The Go package embeds
clay-ball.yaml, a self-contained set for a renderer smoke check.

**Where it sits.** The door uses ClayBall when test-slay cannot find the
set on disk. Set parsing and staging stay in their existing packages.

**Start reading at.** See clay-ball.yaml for the scene and clay_ball.go
for its embedded copy.
