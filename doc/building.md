# Building Slayer

[For contributors](../CONTRIBUTING.md) · [Agent guide](../AGENTS.md)

If you already have `bin/slayer` in this checkout, skip to the
[quickstart](../QUICKSTART.md). To build the CLI from source, work from the Slayer checkout root. The
[Game configuration](../.game5/) names the targets and checks for this
repository.

## Tools and inputs

- Install Git, Go as specified in [go.mod](../go.mod) and
  [Game](https://github.com/janearc/game). Use a Game version that reads
  `.game5/` and forwards arguments after `--`.
- Install Poppler. Source verification uses `pdftotext` to check published
  values against specific pages.
- Check out [Assets](https://github.com/slayer-engine/assets) alongside
  Slayer as `../assets`. It supplies the PRIMA excerpt and draw fixtures.
- For Metal, use macOS with the Xcode command-line tools and a compatible
  device. Native mesh traversal also needs Metal ray-tracing support.
  AVFoundation movie encoding and audio decoding require macOS and cgo.

```sh
go version
game --age
command -v pdftotext
```

## Configure the cache and source shelf

The cache holds reusable work. The shelf holds source documents and data
identified by [sources.yaml](../sources.yaml). Keep both outside the
checkout. Point the draw tests at the `sets` directory in Assets.

```sh
export SLAYER_CACHE="$HOME/slayer/cache"
export SLAYER_SHELF="$HOME/slayer/sources"
export SLAYER_ASSETS="$(cd ../assets && pwd)"
export SLAYER_SETS="$SLAYER_ASSETS/sets"
mkdir -p "$SLAYER_CACHE" "$SLAYER_SHELF"
```

Use the same paths in any Game project settings. A Game `set` value takes
precedence for processes Game starts. The draw tests read `SLAYER_SETS`
from the environment and look under `.goldens/session-draw/`.

## Fetch the build citations

Copy the PRIMA excerpt before fetching. The research selection downloads
the citations used by [Scrith](https://github.com/slayer-engine/scrith)'s
research data. These named runs build the CLI needed for each operation.

```sh
cp -n ../assets/models/built/observatories/prima/prima.txt \
  "$SLAYER_SHELF/prima-ipac-observatory"
GOWORK=off game run sources-fetch -- --research
GOWORK=off game run sources-verify
```

Verification reads the local shelf. If a publisher changed a pinned file,
recover the matching copy from a verified shelf. Check the reported key
against `sources.yaml` before changing a source or hash.

Use `game run sources-fetch -- KEY` for a dataset a particular scene
needs. With no selection, the fetch attempts the entire list, including
large terrain datasets. `game run sources-check` checks that full list
locally and can report missing optional data after a research-only fetch.

Measured beach surveys use a different path. Set `SLAYER_DATA` to an
absolute directory containing `beachsurvey/`, with a JSON page and a
compressed binary height grid per survey. Tests that need these data
can skip when the setting is absent.

## Build and run

For a standalone build, use the dependencies pinned in
[door/go.mod](../door/go.mod). If you are changing the engine and the CLI
together, first read [working across modules](developing.md#working-across-modules).

```sh
GOWORK=off game build slayer
game run slayer -- --help
game run slayer -- draw doc/examples/jobs/first-picture.yaml --dry-run
```

The [pre-build target](../.game5/targets/01-pre-build.game) builds the CLI,
verifies citations and invokes the CPU and Metal draw fixtures. Check the
output for skips. The [Slayer target](../.game5/targets/01-slayer.game)
writes `bin/slayer`. The final command checks the example job without
drawing it.

If a build fails, keep the first error, the revision and the affected
module's dependency versions. Check shelf and Assets paths for missing
inputs. For a missing symbol, inspect the active workspace and the
module that imports it.

Continue with [the first picture](getting-started.md) or
[testing Slayer](testing.md).
