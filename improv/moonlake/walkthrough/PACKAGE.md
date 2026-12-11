# improv/moonlake/walkthrough

rg search terms: moonlake walkthrough, walkthrough shorts, walkthrough.yaml,
-short -frame -png, -film -at, song's quiet opening, bar 0, cut on bars,
mp4 with song

**What it is.** A command. It writes moonlake's walkthrough shorts from
`improv/moonlake/walkthrough.yaml` with package `walk`, the song's quiet
opening under each, cut on its bars; or one frame of a short, or one
picture of the finished film, as a PNG. Bars before the score's first
are counted back from bar 1 at bar 1's length, so bar 0 is the bar before
bar 1.

**Where it sits.** Imports `improv/moonlake/show`, `improv/walk` and
`interfaces/movie`. Nothing imports it. Not to be confused with
`improv/cloudsea/shorts`, the same job for the cloud sea.

**Start reading at.** `main.go`.

**Notes.** The directory and the script `walkthrough.yaml` one level up
share the name; the script is in `improv/moonlake/`, not here.
