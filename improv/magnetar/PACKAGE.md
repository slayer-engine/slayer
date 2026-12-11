# improv/magnetar

rg search terms: magnetar, magnetar film, walk labels on traced stills,
magnetar-film.yaml, magnetar-walk.yaml, film plan, short by name, middle
frame png, command magnetar

**What it is.** A command. It lays `walk`'s labels and panel over the real
magnetar scene's traced stills: it reads a walk script, takes one short by
name, and writes it as a film, or its middle frame as a picture. The
`film` form writes the short in the house form from `magnetar-film.yaml`,
reading the scene's frames from a folder.

**Where it sits.** Imports `improv/walk`, `improv/host`, `cheeptune` and
`interfaces/movie`. Nothing imports it. The scripts and pictures are the
scene's own; this only hands them to `walk` and `host`.

**Start reading at.** `main.go` for the command line; `film.go` for the
film form; `magnetar-walk.yaml` for the script it reads.

**Notes.** Of the commands that wrap `walk`, this and
`improv/quasar/hosted` also use `improv/host`.
