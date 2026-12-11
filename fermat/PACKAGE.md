# fermat

rg search terms: replay pixels, bit for bit, reproducibility check, 64
pixels, raw image hash, calculation steps, sheet, prove, exact replay,
CPU render check

**What it is.** Replays selected pixels of a raw CPU render and checks
that their light matches bit for bit, recording the calculation steps.
A hash of the raw image picks 64 pixels reproducibly. Each is
recomputed through the full rendering path; a mismatch reports the
pixel and the difference. It checks reproducibility, not an independent
physical model. GPU approximations are not held to this check.

**Where it sits.** Used by `door` (the `prove` verb) and `session`. It
leans on `raw`, `scrith/render/frame` and `trace`. Not to be confused with
`render/compare`, which compares pictures.

**Start reading at.** `fermat.go` for the replay; `sheet.go` for the
recorded steps.

**Notes.** None.
