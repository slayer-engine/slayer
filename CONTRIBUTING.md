# Contributing to Slayer

This guide is for people changing Slayer. To make your first picture,
start with [the quickstart](QUICKSTART.md). Coding agents should start
with [AGENTS.md](AGENTS.md).

## Choose the repository

Follow the change from its input to its output. A tree in a picture
can involve several repositories.

| What you want to change | Where the change belongs |
|---|---|
| Where the tree stands, the camera and the light | A scene in [Assets](https://github.com/slayer-engine/assets) |
| How the tree branches or grows needles | A procedural recipe in [Manufactory](https://github.com/slayer-engine/manufactory) |
| The geometry or optical material shared by many models | A primitive in [Scrith](https://github.com/slayer-engine/scrith) |
| How Slayer stages the tree, traces its shadow or writes the image | This repository's [rendering pipeline](OPERATION.md) |

Read the [package map](PACKAGES.md) and the neighboring tests. Describe
the behavior you want to change. For a new physical model, include the
equations, units, approximation and supported renderers. Mark measured
values, derivations and authored choices where you declare them.

## Make a small, testable change

Work on a branch. Follow [build setup](doc/building.md) and check
[which modules the CLI uses](doc/developing.md). Write a test and a
counterexample before changing the implementation. A formula, a known
geometric constraint or an independently computed reference can supply
the expected result.

Keep seeds explicit. Reject invalid dimensions, counts and placements at
the construction boundary. Return the first error without a partial
specimen. Keep unsupported backend combinations explicit.

For models, reuse the family's construction rules. Build in local
coordinates, preserve material boundaries and describe attached lights.
Keep placement, camera and development in the scene or job.
[Making models](doc/making-models.md) covers the workflow.

## Show what changed

Start with [focused checks](doc/testing.md). For a visible change,
compare a small CPU render before and after the edit. Keep the scene,
seed, time, sampling and development fixed. For Metal support, include
the device and actual Metal result.

Review silhouettes, winding, normals, seams, shadows and motion where
they matter. Distinguish raw light from developed pixels. If a reference
needs to change, include both images and explain the difference. Keep
changes to an existing numbered smoke in a separate commit. Keep the
independent physics harness separate from renderer edits.

Update the examples and interface documentation. Include the source
revision, commands, results, skips, coverage scope and relevant images
in your review request. Run `game lint` and check the committed tree
with `game sweep`. Publication is a separate maintainer action.
