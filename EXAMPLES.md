# what Slayer draws

start with [a small still](doc/examples/jobs/first-picture.yaml) or
[a short film with music](doc/examples/jobs/first-film.yaml). both use
Slayer’s CPU renderer and a built-in scene. MP4 encoding uses AVFoundation
on macOS.
see [getting started](doc/getting-started.md) for setup.

```sh
game build slayer
game run slayer -- draw doc/examples/jobs/first-picture.yaml
game run slayer -- draw doc/examples/jobs/first-film.yaml
```

look for `out/first-picture.png`, `out/first-picture.pfm` and
`out/first-film.mp4`. a PFM is a raw image that can be
[developed again](door/README.md) with different print settings.

## Develop one frame twice

The [Caprica and Fresno set](doc/examples/system-book/caprica-fresno-pair-v1.yaml)
places two fictional bodies in one frame. The set supplies the orbital
inputs. Caprica’s clouds, atmospheric tint and the camera are authored
choices. The renderer traces the illumination and writes its computed linear light to a PFM file.

Start with the [build setup](doc/building.md) and run from the checkout
root on a Mac that supports Slayer’s [native Metal backend](doc/renderer.md#backends).
This traces the [released job](doc/examples/system-book/caprica-fresno-pair-v1-job.yaml)
once at 800 × 800. The two `develop` commands reuse its raw output.

```sh
export SLAYER_CACHE="$PWD/out/cache"
mkdir -p "$SLAYER_CACHE"
book=doc/examples/system-book
raw=out/2026-11-27-system-caprica-fresno-pair-v1/light.pfm

./bin/slayer assess "$book/caprica-fresno-pair-v1-job.yaml"
./bin/slayer draw "$book/caprica-fresno-pair-v1-job.yaml"
./bin/slayer develop "$book/caprica-fresno-pair-print-minus2.yaml" "$raw" \
    --out out/caprica-minus2.png
./bin/slayer develop "$book/caprica-fresno-pair-print-plus2.yaml" "$raw" \
    --out out/caprica-plus2.png
```

Both prints use the same tone curve. The [−2 stop job](doc/examples/system-book/caprica-fresno-pair-print-minus2.yaml)
retains more cloud detail. The [+2 stop job](doc/examples/system-book/caprica-fresno-pair-print-plus2.yaml)
lifts the faint stars and clips the brightest part of Caprica. The README
comparison comes from this test view. The gallery opens with a
different shot.

The pair was traced with public [v0.1.10](https://github.com/janearc/slayer/releases/tag/v0.1.10),
commit `d5a0b5b65`, on an Apple M3 Max. The raw SHA-256 stayed
`73a21b2aca5993595a13e751ab973814191f57836dc3599e514502e7c932d735`
after both developments. [The darkroom](door/README.md#develop)

The [case studies](doc/case-studies/README.md) follow Caprica, the Tidal
Basin, Futian and Bajor from their inputs to the published result or
catalogue.

## scenes to try

| scene | what it shows | input |
| --- | --- | --- |
| lantern | a star lights haze through the gaps in a rotating swarm of panels | [lantern portrait job](doc/examples/jobs/lantern-portrait.yaml) |
| orbital | two inhabited rings turn in opposite directions around a beamed star | [orbital portrait job](doc/examples/jobs/orbital-portrait.yaml) |
| Webb at L2 | seeded models of Webb and the Larson with a distant sun and the Larson’s own lights | Webb set (webb-at-l2.yaml, in the slayer-sets repository) |
| shoebox | a house, its materials and its cameras built from YAML | shoebox set (shoebox.yaml) |
| hillside | an observatory and a seeded forest on surveyed volcanic ground | [observatory set and setup](doc/observatory-ecosystem.md) |
| macrostructures | a gallery of seeded arcologies, spires and bridges | [macrostructures job](doc/examples/jobs/macrostructures.yaml) |

both sets and jobs can go straight to `slayer draw`. check a file and its
render setup without tracing a frame with `slayer assess FILE`. the
portrait jobs request Metal. the observatory also needs its elevation
model. see [renderer modes](doc/modes.md) and [set authoring](doc/sets.md).

## smoke scenes

Slayer’s numbered scenes isolate rendering behaviour, including light
and shadows, volumes, optics, astronomical scale and bands. list the
scenes and groups available in your build, or assess a particular scene:

```sh
game run slayer -- list smokes
game run slayer -- assess --smokes 9 --out out/smoke-nine
```

`--out` copies the pictures and the comparison result. use `--fresh`
to redraw a cached result, or `--small` for a smaller frame with fewer
rays. see the [source](scene/smoke) for a scene’s assumptions and datasets.

## scenes by name

```sh
game run slayer -- list scenes
game run slayer -- list kinds
```

`list scenes` describes procedural scenes and the parameters accepted
under `scene.with` in a job. the names include `swarm`, `orbital`, `ring`,
`moonrise` and the `weather` map renderer. `list kinds` shows the kinds a
set can place. see [example jobs](doc/examples/jobs/README.md) and the
[spacecraft walkthrough](doc/model/spacecraft/guide/README.md) for more
files to open or draw.
