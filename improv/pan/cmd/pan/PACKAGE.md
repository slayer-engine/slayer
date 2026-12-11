# improv/pan/cmd/pan

rg search terms: pan command, pan write, film of stills, --out, --dry-run,
pan script, window over stills, cut on bars

**What it is.** A command. `pan write SCRIPT --out FILM.mp4 [--dry-run]`
writes a film of stills moved slowly under a window, cut on a tune's
bars, with the tune under it. `--dry-run` is for checking a script
without writing the film.

**Where it sits.** Imports `improv/pan`, which does the work. Nothing
imports it. See `improv/pan/README.md` for the script.

**Start reading at.** `main.go`, then `main_test.go` and `testdata/`.

**Notes.** None found.
