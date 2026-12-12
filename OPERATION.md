# How Slayer works

[Slayer](README.md) · [First picture](QUICKSTART.md) · [Examples](EXAMPLES.md) · [Package map](PACKAGES.md)

Slayer traces light from a camera through a scene. It keeps the light in
a linear frame until you choose how to develop the picture. If you save
that frame, you can try another white balance without tracing another ray.

## Draw once, develop twice

Use the [first picture job](doc/examples/jobs/first-picture.yaml) from
the root of a [configured checkout](doc/building.md). It asks for a
160 by 90 CPU still of smoke 1, a scene built into the engine. The two
outputs are a picture you can open and the light used to make it.

```sh
mkdir -p out
bin/slayer draw doc/examples/jobs/first-picture.yaml
bin/slayer develop doc/examples/jobs/first-picture.yaml out/first-picture.pfm \
  --white 4200 --out out/white-4200.png
```

Compare `out/first-picture.png` and `out/white-4200.png`. The second
command makes a black body at 4200 kelvin print neutral. Both pictures
use the same camera, samples and scene time. To change any of those,
draw again. On a shared render machine, [submit the draw to Azazel](doc/azazel.md#submit-work).

## What the job describes

A [set](doc/sets.md) says what is in the world. A [job](job/README.md)
chooses the scene, camera, time, sampling, development and output files.
You can also draw a set directly. Use `bin/slayer draw FILE --dry-run`
to inspect the resolved job. Check the camera, renderer, image size and
output paths before committing to a film.

The engine reads the description and stages the world for the requested
time. A shape has local coordinates. A motion places it in the scene.
For instance, a spinning object can orbit a planet while the camera moves
independently. The coordinate system is right-handed, with Y up and the
camera facing negative Z in its own frame. Sets and smokes use metres.
A named scene can specify its own unit.

The [shared Assets library](https://github.com/slayer-engine/assets)
holds authored scenes and models. The [local sets](sets/README.md) include
small test scenes. A set that uses survey data can also require a source
shelf. See [build inputs](doc/building.md) and [the source manifest](sources.yaml).

## What a pixel records

Each camera sample starts a ray. It can meet a surface, pass through
participating media such as smoke, or reach the sky. The tracer accounts
for light emitted, scattered or absorbed along the path. A mirror can
reflect the ray. A clear surface can split it into reflected and
refracted light.

- `rays: 2` takes a two-by-two grid of samples per pixel. For supported
  stills, `samples` gives an exact total instead. See [film settings](job/README.md#film).
- A shutter can take several timed [glimpses](doc/take.md). Slayer
  averages the light before development so motion appears within a frame.
- The reference renderer is `cpu`. The Metal paths are `gpu`,
  `gpu-native-shadows` and `gpu-native`. Differences in traversal,
  precision and feature support matter when comparing pictures.
  See [renderer limits](doc/renderer.md) and [lighting controls](doc/flags.md).

Both paths produce a [Scrith](https://github.com/slayer-engine/scrith)
frame with linear RGB light, coverage and depth. RGB values can exceed
one. A raw PFM saves the RGB light. A [spectral band](doc/bands.md)
requires its own render.

## From light to a picture or film

Development applies a print or a [ninjafilm](https://github.com/slayer-engine/ninjafilm)
stock. `bin/slayer list stocks` lists the choices. Use `develop --sum`
to combine several raw exposures before development. Without `--sum`,
each input produces a frame of its own.

For a film, the job can add titles and [music](doc/music.md) and write
a movie. The [example jobs](doc/examples/jobs/README.md) show how to
assemble a sequence. [Moonlake](improv/moonlake/README.md) records a
production that used a score and cue sheet to drive lights.

## Check a result

- For a quick installation check, run `bin/slayer test-slay`. To compare
  a numbered scene at terminal and raster resolution, run
  `bin/slayer assess --smokes 1`. See [the smoke judge](render/smokejudge/PACKAGE.md).
- For a supported exact CPU job, `bin/slayer prove JOB RAW` uses
  [Fermat](fermat/PACKAGE.md) to replay 64 pixels selected by the raw
  image hash. This checks repeatability. Physical accuracy needs an
  independent reference.
- For an unexpected result, check the [cache policy](doc/caches.md)
  and [measurements](doc/observability.md). To compare changes, use
  [the test guide](doc/testing.md) and [region controls](doc/region-control.md).
