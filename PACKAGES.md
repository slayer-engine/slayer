# Slayer package map

[Slayer](README.md) · [How a render works](OPERATION.md) · [Contributing](CONTRIBUTING.md) · [Agent guide](AGENTS.md)

Follow a draw from the command to the frame. Each package link opens its
reading guide. Paths in this checkout start at `github.com/slayer-engine/slayer`.

## From a file to a picture

| Question | Where to start |
| --- | --- |
| Which command handles my input? | [`door/cmd/slayer`](door/cmd/slayer/PACKAGE.md) starts the program. [`door`](door/PACKAGE.md) reads arguments and dispatches verbs. [`door/bench`](door/bench/PACKAGE.md) drives a checkout's `bin/slayer` (`Slayer` interface, `Checkout` and generated mocks). |
| What did I ask to render? | [`job`](job/PACKAGE.md) checks the camera, time, film and outputs. [`set`](set/PACKAGE.md) reads the world (`Reader`, `DefaultReader` and generated mocks). [`take`](take/PACKAGE.md) handles camera movement and sampling. |
| Where does the geometry come from? | [`stage`](stage/PACKAGE.md) builds a world from the set. [`session`](session/PACKAGE.md) stages the draw and runs it. [`session/placement`](session/placement/PACKAGE.md) handles placement. |
| What did the camera see? | [`trace`](trace/PACKAGE.md) follows CPU rays. [`gpu`](gpu/PACKAGE.md) packs scenes and runs the Metal kernels. Both return linear light, coverage and depth. |
| Where does the colour change? | [`render/colour`](render/colour/PACKAGE.md) applies the tone curve. [`render/finish`](render/finish/PACKAGE.md) develops frames and applies titles. [`hud`](hud/PACKAGE.md) draws overlays. |
| Where does the image go? | [PNG](interfaces/file/PACKAGE.md), [raw PFM](raw/PACKAGE.md), [movie](interfaces/movie/PACKAGE.md), [GIF](interfaces/gif/PACKAGE.md), [contact sheet](interfaces/sheet/PACKAGE.md) or [terminal](interfaces/terminal/PACKAGE.md). |

## Scenes and data

- [Golden sets](sets/README.md) ship with the engine. The [Assets repository](https://github.com/slayer-engine/assets) holds the shared scene library, models, rigs and golden references.
- [Smokes](scene/smoke/PACKAGE.md) are numbered scenes. [Named scenes](scene/named/PACKAGE.md) accept typed parameters. [Body templates](scene/bodies/template/PACKAGE.md) assemble astronomical objects.
- [Terrain](scene/world/PACKAGE.md), [islands](scene/island/PACKAGE.md) and [cities](scene/city/PACKAGE.md) build larger environments. [Scene frames](scene/frame/PACKAGE.md) keep positions relative to an anchor.
- [Vaults](vaults/README.md) catalogues world members. Start with [bundle authoring](vaults/authoring/README.md), [query traversal](vaults/query/PACKAGE.md) or the [persistent store](vaults/boltstore/PACKAGE.md).
- [Sources](sources/PACKAGE.md) fetches and verifies the publications and data listed in [sources.yaml](sources.yaml). [BDO](bdo/bdo.go) loads model parameters from the configured Assets checkout.

## Diagnose a draw

| Task | Packages |
| --- | --- |
| Estimate work and watch progress | [Scene complexity](door/scenecomplexity/PACKAGE.md), [workload](render/workload/PACKAGE.md), [progress](render/progress/PACKAGE.md) |
| Explain frame reuse | [Sections](section/PACKAGE.md), [tiles](render/tiles/PACKAGE.md), [GPU tree cache](treebolt/PACKAGE.md) |
| Inspect painting | [Paint preparation](render/painting/PACKAGE.md), [trace hands](trace/hand/PACKAGE.md) |
| Compare results | [Image comparison](render/compare/PACKAGE.md), [region comparison](render/regioncompare/PACKAGE.md), [smoke checks](render/smokejudge/PACKAGE.md), [CPU replay](fermat/PACKAGE.md) |

## Which module owns a change?

This checkout has several Go modules. Check the nearest `go.mod` before
choosing dependencies or tests. The [root module](go.mod) holds the engine.
[Door](door/go.mod) builds the CLI, [Improv](improv/go.mod) holds experiments
and scene programs, [Sets](sets/go.mod) embeds the clay ball fixture, and
[Tools](tools/go.mod) holds developer utilities.

A module can depend on a
released version of another module in this same tree. See the
[build guide](doc/building.md) before testing an engine change through the CLI.

Other parts of [Slayer Engine](https://github.com/slayer-engine) have their own checkouts.

| Repository | Owns |
| --- | --- |
| [Scrith](https://github.com/slayer-engine/scrith) | Maths, shapes, materials, optics, physical media, linear frames, the Metal bridge and shared settings. |
| [Manufactory](https://github.com/slayer-engine/manufactory) | Procedural constructors, bioforms, gadgets and recipe data. |
| [ninjafilm](https://github.com/slayer-engine/ninjafilm) | Photographic stocks, grain and development. |
| [Typography](https://github.com/slayer-engine/typography) | Type and lettering. |
| [Azazel](https://github.com/slayer-engine/azazel) | [Render queue and gallery](doc/azazel.md). |
| [Slash](https://github.com/slayer-engine/slash) | [Terminal shell, Rash and Taxa](doc/slash-tutorials/README.md). |
| [Grissom](https://github.com/slayer-engine/grissom) | [Interactive survey viewer](doc/grissom-setup.md). |
| [Ferruccio](https://github.com/slayer-engine/ferruccio) | macOS scene editor. |
| [Omnipositor](https://github.com/slayer-engine/omnipositor) | Compositing. |
