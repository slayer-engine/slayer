# job

rg search terms: job document, job yaml, job schema, Read, Lift, StillOf,
Override, Film, Clock, Camera, Outputs, Limits, ErrRefused, job-v1.json,
presets, flags, Painting, Hands, Stack, LensRegion, Screen, extant

**What it is.** Reads and checks a job: the document that says how to render a
scene. A job names a set file and gives the film, the time or span, the camera,
the development, sound and titles, and what comes out. `Read` and `ReadSource`
parse a file; `StillOf` and `StillFrom` make a one-frame job from a set;
`Lift` turns a plan into a job; `Override` values change a job after reading.
It draws nothing.

**Where it sits.** Used by `door`, `session`, `scenecomplexity`, the
Ferruccio native module (`ferruccio-stage`, `workspace`) and several
`improv/*` tools. It leans on `camera`, `maths` and `set`. Not to be confused
with `set`, which says what is in the scene, or the `jobs/` folder, which holds
job directories.

**Start reading at.** `README.md` for the contract; `job.go` for `Job` and
`Read`; `job.schema.json` for the closed schema; `presets.yaml` for the named
presets.

**Notes.** The README says the package imports only `camera`, `maths` and
puzzlemouth's `yamlfile`; the code also imports `set` (measured with
`go list`). `BUFFERED-JOBS.md` is a design note beside the code.

`Film.Painting()` returns the resolved initial stack, available hands, lens
regions, screen and world extant, with a separate flag indicating whether
paint preparation is needed. Its nested settings are detached from the job.
