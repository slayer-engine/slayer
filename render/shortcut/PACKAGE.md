# render/shortcut

rg search terms: rendering approximations, error budget, baked noise,
empty-space skipping, distance detail, density reuse, cutoffs, Budgets,
Apply, Record, Error, Apart, shortcut settings, byte-for-byte unchanged

**What it is.** Describes rendering approximations with explicit error
budgets: baked noise, empty-space skipping, distance-dependent detail,
density reuse and cutoffs. Settings can be global or per object. With all
shortcuts off, smoke renders must stay byte-for-byte unchanged.

**Where it sits.** Imported by `scene/smoke` only. Leans on `scrith/scene/medium`,
`scrith/scene/thing`, `render/colour`, `scrith/render/frame` and `maths`. Not to be
confused with `render/beamstep`, which adds samples rather than removing
work.

**Start reading at.** `shortcut.go` for the settings; `baked.go` for the
one that is applied; `error.go` and `cutoff.go`.

**Notes.** Per its doc comment, `Apply` implements only baked noise; the
other settings are declared but inactive. `render/emptyspace` is not
imported here.
