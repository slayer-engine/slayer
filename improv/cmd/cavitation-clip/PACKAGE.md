# improv/cmd/cavitation-clip

rg search terms: cavitation clip, clip plan, plan verb, camera orbit, attached fizz, moving subject, analytic density field, plan.schema.json, renderer jobs, orbit below surface

**What it is.** A command that reads a clip plan (YAML, with `plan.schema.json`) and writes checked renderer jobs for a rigid moving subject and its attached analytic density field. It renders no images. It shifts positions in a template set, checks the camera orbit stays below the authored surface, and requires the template to use `world.unit` 1 so coordinates are metres. An existing output with other bytes is an error (`writeSameOrNew`).

**Where it sits.** A main package; nothing imports it. It imports only `set`. Not to be confused with `improv/cmd/cavitation`, which writes bubble and propeller blocks; this one authors the jobs for a clip of them.

**Start reading at.** `main.go` for the `plan` verb and `generate`; `orbit.go` for the camera orbit and its checks.
