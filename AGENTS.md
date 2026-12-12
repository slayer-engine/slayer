# Agent guide for Slayer

This is the working guide for agents in `github.com/slayer-engine/slayer`.
For a person making a picture, start with [the first render](QUICKSTART.md).
For a contribution, read [the review expectations](CONTRIBUTING.md).

## Find the owner

Read the [package map](PACKAGES.md) and the affected package's `PACKAGE.md`.
Check the exported declarations, tests and command help at the revision
you are editing. A design note can describe a proposed interface.

| Change | Start here |
|---|---|
| CLI verbs, flags and dispatch | [door](door/), with the executable in [door/cmd/slayer](door/cmd/slayer/) |
| Job and scene inputs | [job](job/), [set](set/) and [Vaults](vaults/) |
| Scene preparation and orchestration | [stage](stage/) and [session](session/) |
| CPU tracing, Metal rendering and output | [trace](trace/), [gpu](gpu/) and [render](render/) |
| Shared geometry, materials, physics, Metal bridge and settings | [Scrith](https://github.com/slayer-engine/scrith) |
| Procedural models and recipes | [Manufactory](https://github.com/slayer-engine/manufactory) |
| Scenes, model data, rigs and reference images | [Assets](https://github.com/slayer-engine/assets) |

Follow [the pipeline](OPERATION.md) across package boundaries. For a
transport change, read [the renderer guide](doc/renderer.md) and
[optimization notes](doc/optimizations.md). Search for an existing
constructor and its tests before adding geometry.

Extend the existing
command through Puzzlemouth and reuse Scrith's settings and observability
packages. Keep the CLI in Slayer and queue management in
[Azazel](https://github.com/slayer-engine/azazel).

## Check which code you are exercising

1. Identify the owning `go.mod`. The root, `door`, `improv`, `sets` and
   `tools` are separate modules. A standalone CLI build uses the engine
   version in [door/go.mod](door/go.mod). See [local development](doc/developing.md)
   for testing a change across modules.
2. Follow [build setup](doc/building.md) from the checkout root. Use
   [Game](https://github.com/janearc/game) for builds, runs and checks.
   Rebuild after edits. A named run can use an existing executable.
3. Exercise the changed behavior and its counterexample in the owning
   module. Use [the test guide](doc/testing.md) to select a CPU fixture
   or a real Metal check. Report skips, cache use and the actual backend.
4. Run `game lint` and check the committed tree with `game sweep`.
   Include the tested revision, commands, outcomes, coverage scope and
   any outstanding findings in the handoff.

## Check a scene before drawing

Run from the configured Slayer root. Supply a complete job or set path.

```sh
job=doc/examples/jobs/first-picture.yaml
game run slayer -- draw "$job" --dry-run
game run slayer -- assess "$job"
```

Read the resolved camera, renderer and output paths before running a
draw. On a shared machine, [submit through Azazel](doc/azazel.md#submit-work).
Record the executable, inputs and output paths. Keep the literal schema
IDs in [jobs](job/README.md) and [sets](doc/sets.md#schemas-and-stage-support)
when updating repository links. The reader uses them as format keys.

## Protect the references

- Preserve numbered smoke scenes. Change an existing smoke in a separate
  commit and explain the expected image difference.
- Keep the independent physics harness separate from renderer changes.
  Preserve that separation in merge resolutions.
- Treat a golden mismatch as evidence. Compare images before updating
  a reference, and record the reason for each intentional difference.
  Geometry reference tests belong with their recipes in Manufactory.
- Generate interface doubles through `game run mocks` and review the
  generated diff. Keep real device and physics checks in the test path.
- Keep new user scenes in Assets. Slayer's [sets](sets/) contain
  engine fixtures, including the embedded clay ball.
