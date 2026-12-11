# Working on Slayer with Game

[Building Slayer](building.md) covers the required tools, source shelf,
builds and checks. Run Game commands from the checkout root; project runs
and targets are declared in `.game5/`, while your Game configuration holds
machine-specific paths.

A named run uses the built binary. Rebuild after changing its code, and put
application arguments after `--`:

```sh
game build
game run slayer -- --help
game run slayer -- draw doc/examples/jobs/first-picture.yaml --dry-run
```

A run entry in `.game5/runs/` is an argument list, not a shell script: it
does not expand shell variables or execute pipelines. Current Game versions
forward arguments after `--` to the application.

For development, start with the affected test package. `game check` runs
formatting, vet and the non-draw tests; `game sweep` checks the committed
tree for distribution. [Testing](testing.md) explains the test tiers,
resource limits and real-device checks. [Azazel](azazel.md) covers shared
render work.

## Personal Slayer settings

Slayer reads optional personal defaults from `~/.config/slayer/config`,
using Puzzlemouth's Game-format parser. For example:

    shelf /absolute/path/to/sources
    cache /absolute/path/to/cache
    renders /absolute/path/to/renders
    team my-name

A corresponding `SLAYER_SHELF`, `SLAYER_CACHE`, `SLAYER_RENDERS`, or
`SLAYER_TEAM` environment variable takes precedence, even when set empty.
Paths must be absolute. The file is not created automatically; a missing
file preserves existing behavior and an invalid file stops the command.

For isolated automation, `SLAYER_CONFIG` may name an absolute alternative
config path. A missing alternative uses built-in defaults. Command tests set
this to a private missing path so they do not read an operator's config.
