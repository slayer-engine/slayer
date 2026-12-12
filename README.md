![Slayer, a ray tracer for computational astronomy. Sunlight falls across the cloud deck of Caprica.](doc/media/banner.png)

_Caprica at quarter phase, rendered with Slayer on Metal. [Camera and film settings](doc/case-studies/caprica.md#the-quarter-phase-banner)_

# Slayer

Slayer traces light through a scene and records what reaches the camera.
You can draw a still, make a film or save the light and develop several
pictures from one exposure. The engine runs on the CPU and supports
Metal on macOS.

**[For humans](doc/README.md)** · **[For agents](AGENTS.md)** · **[Package map](PACKAGES.md)** · **[Contributing](CONTRIBUTING.md)**

## Draw your first picture

[Build Slayer](doc/building.md), then run this from the checkout root.
The scene is built in. You can try it on the CPU without a scene library.

```sh
export SLAYER_CACHE="$PWD/out/cache"
mkdir -p "$SLAYER_CACHE"
./bin/slayer draw doc/examples/jobs/first-picture.yaml
```

Open `out/first-picture.png`. The ball and its shadow are a quick way to
see what happens at the edge of a pixel. [Change the sampling](doc/getting-started.md)
or [move the lamp](doc/getting-started.md#try-an-editable-set).

## One trace, two prints

![Two exposures of Caprica and Fresno. The darker print preserves cloud detail. More stars appear in the brighter one.](doc/media/caprica-exposures.jpg)

_The same raw frame printed at −2 and +2 stops._

The other file from the first draw, `out/first-picture.pfm`, holds linear
light. Try a different white balance with that file, or use the Caprica
job to reproduce the two exposures above.

[Change the white balance](OPERATION.md#draw-once-develop-twice) ·
[Develop one frame twice](EXAMPLES.md#develop-one-frame-twice) ·
[Explore the scene studies](doc/case-studies/README.md)

## Slayer engine ecosystem

This repository holds the [Slayer engine](go.mod) and its
[command line](door/README.md). The [package map](PACKAGES.md) follows
a draw from its input file to the finished picture.

- [Assets](https://github.com/slayer-engine/assets) holds scenes, models,
  rigs and test images. [Manufactory](https://github.com/slayer-engine/manufactory)
  grows trees, builds cities and makes the objects in a scene.
- [Scrith](https://github.com/slayer-engine/scrith) supplies geometry,
  materials, physics and the Metal bridge.
  [ninjafilm](https://github.com/slayer-engine/ninjafilm) supplies film stocks.
- [Ferruccio](https://github.com/slayer-engine/ferruccio) edits scenes on
  macOS. [Slash](https://github.com/slayer-engine/slash) works in a terminal.
  [Azazel](https://github.com/slayer-engine/azazel) queues renders.

[Slayer engine repositories](https://github.com/slayer-engine) · [License](LICENSE.txt)
