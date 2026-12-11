# render/live

rg search terms: slayer watch, live preview, Watcher, Compare, Change,
Ladder, status.json, watch status, frame.png screen.png, key bindings,
terminal pane, rung, Size, NewSize

**What it is.** The view behind `slayer watch JOB`: a job's current frame
drawn small at once and then finer in a terminal pane, drawn again when the
job file changes or a key asks. It keeps `frame.png`, `screen.png` and
`status.json` in a `.NAME.watch/` folder beside the job.

**Where it sits.** Used by `door`. Leans on `job`, `render/finish`,
`render/colour`, `scrith/render/frame`, `interfaces/terminal` and
`interfaces/file`. Not to be confused with `render/cells`, which renders a
ready world as terminal frames.

**Start reading at.** `README.md` beside it for the design and the status
file format; `watcher.go` for `Watcher`; `change.go` for what counts as a
changed job; `ladder.go` for the coarse-to-fine sizes.

**Notes.** `seams_mock_test.go` is a mock (in a test file) of the seams in
`seams.go`.
