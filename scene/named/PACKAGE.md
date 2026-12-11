# scene/named

rg search terms: named scene, scene by name, orbital, ring, moonrise,
swarm, weather maps, magnetar, hanauma, zappy, parameter, ErrNoScene,
with parameters, bridge to set files

**What it is.** Scenes built in Go and selected by name in a job, for
example `scene: {named: orbital, with: {gas: 0.25}}`. Holds the lantern's
swarm, the orbital, the ring, moonrise, magnetar, Hanauma, zappy and the
weather (drawn as maps; `maps.go` says how the two kinds sit together).
Each was once built inside its command from flags; a job and the command
now ask the same way and draw the same picture.

**Where it sits.** Used by `session`, `door`, `gpu` and the commands
`improv/cmd/orbital`, `improv/cmd/ring`, `improv/cmd/moonrise`, `improv/cmd/weather`. It
leans on about 25 slayer packages, including `scene/bodies`, `scrith/scene/sky`,
`scrith/scene/texture`, `manufacture`, `weather`, `lantern`. Not to be confused
with `set`, which reads set files.

**Start reading at.** `README.md`; `named.go` for lookup; `parameter.go`;
`refusal.go`; then one scene such as `ring.go`.

**Notes.** Its doc comment calls it a bridge: each named scene is owed a
set file, and the package goes when the last has one.
