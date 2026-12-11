# improv/moonlake/untraced

rg search terms: slayer untraced, light show in four panes, rig drawn
live from the cue sheet, plan and ridge stills, layout wide tall, -film
-script -score -cues -song -stills -places, panes

**What it is.** A command that writes "slayer: untraced": moonlake's light
show in four panes, in step with the song. One pane is the finished film,
one is the explainer's panel, and two are the walkthrough's stills from
above and from the ridge, with the rig drawn on them live from the cue
sheet by `rig` and tagged as a drawing. `-layout wide|tall`, `-from`
and `-until` for a film, `-at` for one frame.

**Where it sits.** Imports `improv/moonlake/explain`, `rig`, `show`,
`improv/walk`, `set`, `raw`, `render/colour`, `scrith/render/frame` and
`interfaces/movie`. Nothing imports it. Not to be confused with
`explainer`, which makes only the panel under the film.

**Start reading at.** `README.md` for the panes; `show.go` for the run;
`compose.go` and `rigdraw.go`.

**Notes.** It reimplements the explainer's panel to fill its pane, per its
README, rather than calling `explainer`.
