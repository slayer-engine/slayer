# Slayer examples

Run these from the Slayer checkout root after [your first picture](doc/getting-started.md).
That walkthrough sets up the render cache and explains what a job writes.

| To try | Open | What you need |
| --- | --- | --- |
| Change a lamp | [Clay ball](sets/clay-ball.yaml) | Slayer and a writable cache |
| Explore a world from several cameras | [Caprica and Vaults](doc/case-studies/bajor.md#inspect-a-working-view) | The inline YAZ bundle in this checkout |
| Draw 10,000 buildings | [City grid](doc/examples/jobs/city-grid-10000.yaml) | Native Metal for the [set's default renderer](doc/city-grid-10000.yaml) |
| Try a rotating swarm or two inhabited rings | [Lantern](doc/examples/jobs/lantern-portrait.yaml) or [Orbital](doc/examples/jobs/orbital-portrait.yaml) | Metal |
| Trace a district by the bay | [Futian](doc/case-studies/futian.md) | Terrain, solar spectrum and fonts on the source shelf |
| Follow the seasons across the water | [Tidal Basin](doc/case-studies/tidal-basin.md) | The Assets checkout and terrain on the source shelf |

## Draw a set

A set describes a world. A job can choose a camera in that world and
specify a film, renderer and output paths. You can also draw a set
directly. Try the [clay ball](sets/clay-ball.yaml) from this checkout.

```sh
./bin/slayer draw sets/clay-ball.yaml --renderer cpu --out out/clay.png
```

For a house under Saturn or a spacecraft, use
[Assets](https://github.com/slayer-engine/assets/tree/main/sets).
With the `assets` checkout alongside `slayer`, point `SLAYER_SETS` at its
`sets` directory. Inspect the resolved job before tracing the picture.

```sh
export SLAYER_SETS="$(cd ../assets/sets && pwd)"
./bin/slayer draw "$SLAYER_SETS/shoebox.yaml" --dry-run
./bin/slayer assess "$SLAYER_SETS/webb-at-l2.yaml"
```

## Develop one frame twice

![Two prints of Caprica and Fresno. The darker print keeps cloud detail and the brighter print brings out stars.](doc/media/caprica-exposures.jpg)

The [Caprica and Fresno job](doc/examples/system-book/caprica-fresno-pair-v1-job.yaml)
uses native Metal. Draw once to record linear light. The two
`develop` commands read that same PFM and apply different exposure settings.

```sh
book=doc/examples/system-book
raw=out/2026-11-27-system-caprica-fresno-pair-v1/light.pfm
./bin/slayer assess "$book/caprica-fresno-pair-v1-job.yaml"
./bin/slayer draw "$book/caprica-fresno-pair-v1-job.yaml"
./bin/slayer develop "$book/caprica-fresno-pair-print-minus2.yaml" "$raw" \
    --out out/caprica-minus2.png
./bin/slayer develop "$book/caprica-fresno-pair-print-plus2.yaml" "$raw" \
    --out out/caprica-plus2.png
```

Compare the [−2 stop print](doc/examples/system-book/caprica-fresno-pair-print-minus2.yaml)
with the [+2 stop print](doc/examples/system-book/caprica-fresno-pair-print-plus2.yaml).
The brighter print clips part of the day side. The comparison above
comes from a v0.1.10 trace. [About the scene](doc/case-studies/caprica.md) ·
[How development works](door/README.md#develop)

## Smoke scenes

Numbered test scenes isolate behaviours such as shadows, volumes and
optics. Preview a scene with `demo show`. Use `assess --smokes` for a
reference comparison. The output directory receives the images and result.

```sh
./bin/slayer list smokes
./bin/slayer demo show 1
./bin/slayer assess --smokes 9 --out out/smoke-nine
```

[Preview options](doc/demos.md) · [Smoke scene definitions](scene/smoke)

## Scenes by name

Run `./bin/slayer list scenes` for named scenes and their `scene.with`
parameters. Run `./bin/slayer list kinds` for the objects a set can place.
[Set authoring](doc/sets.md) · [Spacecraft guide](doc/model/spacecraft/guide/README.md)

## A short film

The [first film job](doc/examples/jobs/first-film.yaml) renders 18 CPU
frames with music. Its tune path expects a sibling checkout of
[Scrith](https://github.com/slayer-engine/scrith/blob/main/music/cheeptune/examples/sunrun.json)
named `scrith`. MP4 encoding needs macOS with cgo.

```sh
./bin/slayer draw doc/examples/jobs/first-film.yaml
```

Look for the PNG sequence in `out/first-film/` and the movie in
`out/first-film.mp4`. [Example jobs](doc/examples/jobs/README.md) ·
[Scene studies](doc/case-studies/README.md) · [Agent guide](AGENTS.md)
