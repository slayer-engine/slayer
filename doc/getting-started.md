# Your first picture with Slayer

Draw a small still, then change the sampling and compare its edges.
The job runs on the CPU and uses a scene built into Slayer. Once you have
[built Slayer](building.md), you can run this example without downloading
scene data or checking out another repository.

## Draw the picture

Run these commands from the Slayer checkout root. The cache needs a
writable directory with an absolute path.

```sh
export SLAYER_CACHE="$PWD/out/cache"
mkdir -p "$SLAYER_CACHE"
./bin/slayer draw doc/examples/jobs/first-picture.yaml
```

Open `out/first-picture.png`. Look at the outline of the ball and the edge
of its shadow on the floor.

![A ball casting a shadow on a pale floor, rendered at 160 by 90 pixels.](media/first-picture.png)

The job also writes `out/first-picture.pfm`. This file holds the linear
light that reached the camera. Keep it if you want to
[change the exposure](../EXAMPLES.md#develop-one-frame-twice) later.

## Compare the edges

Use the same scene and take four samples per pixel. Keep the first PNG
beside the new one.

```sh
./bin/slayer draw doc/examples/jobs/first-picture.yaml \
    --rays 2 --out out/four-samples.png
```

Zoom in on the two PNGs. A pixel that straddles the ball and the floor
can now take some light from each. The `--rays` value counts samples
along each side of the pixel, so 2 gives a 2 × 2 grid. The `--out` flag
changes only the PNG path. This draw writes the PFM again.

## Read the job

Open [first-picture.yaml](examples/jobs/first-picture.yaml). A job records
what to draw and what to save. The same file can travel with the scene.

| Field | What it controls |
| --- | --- |
| `$schema` | The job format. Keep the identifier exactly as written. Slayer checks it locally. |
| `scene: {smoke: 1}` | The first numbered test scene. Run `./bin/slayer list smokes` to see the others. |
| `renderer: cpu` | The processor that traces the rays. |
| `film` | Image dimensions and sampling. Command-line flags override these values for one draw. |
| `at` | The instant to draw, here zero seconds. |
| `outputs` | Paths relative to the job file. From `doc/examples/jobs/`, the path `../../../out/` reaches the checkout's output directory. |

Before a larger draw, inspect the resolved paths and check whether the
scene can be staged. Both commands leave the picture files alone.

```sh
./bin/slayer draw doc/examples/jobs/first-picture.yaml --dry-run
./bin/slayer assess doc/examples/jobs/first-picture.yaml
```

## Try an editable set

A [set](sets.md) describes the world, camera and lights. Draw the
[clay ball](../sets/clay-ball.yaml) directly from its set file.

```sh
./bin/slayer draw sets/clay-ball.yaml --renderer cpu --out out/clay.png
```

In the YAML, find the `key` lamp under `scene.world.lamps`. Its position
sets the direction of the light. To experiment, copy the set to
`out/clay.yaml`, change the lamp's first coordinate from `-3` to `3`
and draw the copy to a new file. The bright side should move across the ball.

## Check your installation

`test-slay` draws the clay ball in a dated folder and checks that the
frame contains finite, varying light. It uses Metal when available and
falls back to the CPU.

```sh
export SLAYER_RENDERS="$PWD/out/render"
mkdir -p "$SLAYER_RENDERS/frames"
./bin/slayer test-slay
```

For external scenes, `./bin/slayer pre-flight` also checks the source
shelf, data and sets. A missing setting there can be specific to those
scenes. See [build and data setup](building.md).

[More examples](../EXAMPLES.md) · [Job reference](../job/README.md) · [Outputs and resume](../door/README.md) · [Agent guide](../AGENTS.md)
