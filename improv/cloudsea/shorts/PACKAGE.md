# improv/cloudsea/shorts

rg search terms: cloud sea shorts, walkthrough shorts, shorts command,
-short, -voicing, @night-pad, glass hour, mp4 with music, one frame png,
-frame, walk script

**What it is.** A command. It writes the cloud sea's walkthrough shorts
as films with package `walk`, each over a span of a cheeptune score in a
voicing that starts on the bar the short's sound names, or one frame of a
short as a PNG. A short with no sound in its script is written silent.

**Where it sits.** Imports `improv/walk`, `cheeptune` and
`interfaces/movie`. Nothing imports it. It reads the script
`goldens/cloudsea/walkthrough.yaml` (assets) and a folder of pictures. Not to be
confused with `improv/moonlake/walkthrough`, the same job for moonlake.

**Start reading at.** `main.go` for the flags and the film; `main_test.go`
for what a run is held to.

**Notes.** It and `improv/moonlake/walkthrough` and `improv/quasar/compose`
are three commands that each hand a walk script and a tune to walk and
`interfaces/movie`.
