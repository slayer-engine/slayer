# Working on Slayer with Game

[For contributors](../CONTRIBUTING.md) · [Agent guide](../AGENTS.md)

Complete [build setup](building.md) once. Run Game from the Slayer
checkout root. The [named runs](../.game5/runs/) supply argument lists.
Words after `--` go to the last step. The `slayer` run calls
`bin/slayer`, so rebuild it after editing source.

## Working across modules

The [engine](../go.mod), [CLI](../door/go.mod), [Improv](../improv/go.mod),
[sets](../sets/go.mod) and [tools](../tools/go.mod) have separate module
files. With `GOWORK=off`, building the CLI uses its pinned engine dependency.
An edit to the root engine can pass a local package test and still be
absent from that executable.

To exercise local changes in the CLI, run the following from the checkout
root. It creates a temporary Go workspace containing the modules in this
checkout. The subshell limits the workspace setting to these commands.

```sh
(
  set -e
  checkout="$PWD"
  workspace=$(mktemp -d)
  (cd "$workspace" && GOWORK=off go work init "$checkout" \
    "$checkout/door" "$checkout/improv" "$checkout/sets" "$checkout/tools")
  export GOWORK="$workspace/go.work"
  game build slayer
  game run slayer -- draw doc/examples/jobs/first-picture.yaml --dry-run
)
```

The resulting `bin/slayer` still contains the local changes when the
subshell exits. Rebuild with `GOWORK=off game build slayer` to exercise
the standalone pins. Record which build produced each image.

Use [focused tests](testing.md) in the owning module. For shared render
work, see [Azazel](azazel.md).

## Personal Slayer settings

Slayer reads optional defaults from `~/.config/slayer/config` through
Scrith's `slayerconfig` package. A minimal example is

```text
shelf /absolute/path/to/sources
cache /absolute/path/to/cache
renders /absolute/path/to/renders
team my-name
```

The matching environment variables are `SLAYER_SHELF`, `SLAYER_CACHE`,
`SLAYER_RENDERS` and `SLAYER_TEAM`. An explicit environment value wins,
even an empty one. An invalid file stops the command. A missing file
leaves the defaults in effect.

Set `SLAYER_CONFIG` to an absolute alternative path for isolated runs.
Command tests can point it at a missing file in a temporary directory
to avoid reading personal settings.
