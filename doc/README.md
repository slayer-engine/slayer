# Slayer for humans

[Slayer](../README.md) · [For agents](../AGENTS.md)

## Make a picture

Start with [building Slayer](building.md) if you need the command-line
tool. Run the examples from the checkout root.

| I want to… | Start here |
| --- | --- |
| Draw something small on the CPU | [Quickstart](../QUICKSTART.md) |
| See why edges look jagged or change a shadow | [Your first picture](getting-started.md) |
| Make a scene of my own | [Visual guide](visualguide/README.md) · [Set fields](sets.md) |
| Save the camera, time, film and output paths together | [Example jobs](examples/jobs/README.md) · [Job reference](../job/README.md) |
| Try two exposures without tracing twice | [Develop a frame](../EXAMPLES.md#develop-one-frame-twice) |
| Move a camera or make a film | [Camera motion](camera-motion.md) · [Film example](../EXAMPLES.md#a-short-film) |
| Set a scene to music or cue lights to a beat | [Music](music.md) |
| Open a world packaged as a single file | [Caprica and Vaults](../vaults/README.md) |

## Find a scene or a tool

![The same Tidal Basin view in spring, summer, autumn and winter.](media/basin-four-seasons.jpg)

_One camera, four seasons. [How the Tidal Basin scene works](case-studies/tidal-basin.md)_

The [scene studies](case-studies/README.md) explain the choices behind
the pictures. The [examples](../EXAMPLES.md) give commands and inputs.
For the small reference scenes included with Slayer, see
[the built-in sets](../sets/README.md).

[Assets](https://github.com/slayer-engine/assets) holds the larger library.
Set `SLAYER_SETS` to the absolute path of its `sets/` directory.
`SLAYER_ASSETS` names the checkout root. Individual model studies also
live under `models/`. A scene that uses survey data may need files on
the [source shelf](building.md#configure-the-cache-and-source-shelf).

- [Edit a scene in Ferruccio](https://github.com/slayer-engine/ferruccio/blob/main/doc/quick-start.md)
  or [use Slash in a terminal](slash-tutorials/README.md).
- [Submit a render to Azazel](azazel.md#submit-work) on a shared machine.
- [View survey imagery in Grissom](grissom-setup.md).

## Understand a render

Follow [one draw through the engine](../OPERATION.md), then read about
[light](light.md), [CPU and Metal tracing](renderer.md),
[rendering modes](modes.md) or [cache reuse](caches.md).
The [command reference](../door/README.md) covers the individual verbs.

For model work, start with [making a model](making-models.md) and the
[constructor index](constructor-reference.md). To change the engine,
see [contributing](../CONTRIBUTING.md), [the package map](../PACKAGES.md)
and [testing](testing.md). Design proposals and study receipts describe
particular experiments. Check the matching release's command help for
the options your binary accepts.
