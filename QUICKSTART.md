# Slayer quickstart

From the Slayer checkout root, with [the binary built](doc/building.md),
draw a 160 × 90 picture on the CPU. The example uses a built-in scene.

```sh
export SLAYER_CACHE="$PWD/out/cache"
mkdir -p "$SLAYER_CACHE"
./bin/slayer draw doc/examples/jobs/first-picture.yaml
```

Open `out/first-picture.png`. The second file, `out/first-picture.pfm`,
holds the light before exposure and colour processing.

[Walk through the job](doc/getting-started.md) · [Try another scene](EXAMPLES.md) · [Agent guide](AGENTS.md)
