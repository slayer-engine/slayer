# cmd/slayer

rg search terms: slayer binary, slayer draw, slayer list, slayer edit, slayer watch, slayer schema, slayer render, front door, settings, quality, renderer flag, profile, bare slayer

**What it is.** The `slayer` binary. Its main function builds the tool from `door` and runs it. The verbs are `draw`, `list`, `assess`, `develop`, `tunes`, `watch`, `edit` and `schema`; a bare `slayer` at a terminal is `slayer edit` on the newest job in the directory. One older verb, `render FILE [settings]`, is read ahead of the door in its own flags (`render.go`, `settings.go`) until it moves onto it.

**Where it sits.** A main package; nothing imports it. It leans on `door`, `session`, `diskcache`, `improv/searching` and `scrith/observability`. Not to be confused with `door`, which holds the verbs and the design (`door/README.md`); this directory is the entry point and the legacy `render` verb.

**Start reading at.** `main.go` for how the tool is started; `render.go` and `settings.go` for the legacy verb; `profile.go` for profiling.

**Notes.** The doc comment lists `slayer render` as a verb read before the door; it is not one of the door's own verbs.
