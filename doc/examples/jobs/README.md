# Example jobs

Run these examples from the Slayer checkout root after [setup](../../building.md).
Inspect the output paths with `--dry-run`. On a shared machine use the
[Azazel queue](../../azazel.md#submit-work).

    bin/slayer draw doc/examples/jobs/first-picture.yaml --dry-run

- `first-picture.yaml`, `smoke-still.yaml`: the first numbered smoke scene, a ball above a floor.
- `first-film.yaml`: an 18-frame film with music rendered from the
  built-in `@leap` score and `@leap-dmg` voicing. The job writes PNG
  frames and an MP4. MP4 encoding requires macOS with cgo.
- `lantern-portrait.yaml`, `orbital-portrait.yaml`: named scenes.
- `city-*.yaml`, `macrostructures.yaml`: sets drawn as stills.
- `alfa/`: a submarine underway by moonlight, planned frame by frame
  with `improv/cmd/cavitation-clip`; its README says how.
