# sets

these are the golden sets: the few worlds that ship with slayer, kept
so that a checkout has something real to draw. every other authored
world is in [Assets](https://github.com/slayer-engine/assets/tree/main/sets), a separate repository, which slayer reads
through `SLAYER_SETS`. add a new set there, never here. a test that
needs one of those worlds skips when `SLAYER_SETS` is not set.

run every command from the checkout root, with the binary built (`game build slayer`,
which writes `bin/slayer`). a draw needs `SLAYER_CACHE` set to one absolute folder.
moonlake, melancholia, futian-shore and futian-night read a terrain model from the
source shelf, so they also need `SLAYER_SHELF`. see
[getting started](../doc/getting-started.md) and [building](../doc/building.md).

each set draws at the size it names. `--width`, `--height` and `--rays`
on the command line override that, and a small size is the quick way to
see whether a set loads.

## clay ball

`clay-ball.yaml`: one matte clay sphere, one lamp and one camera. it
needs no terrain, sky source or source shelf, so it is the first thing
to draw on a new machine. it exercises set staging, still rendering,
development and PNG output, and `test-slay` checks that the frame it
makes holds finite, varying light.

    ./bin/slayer test-slay

## moonlake

`moonlake.yaml`: the full moon resting on the east rim of Kilauea Iki,
seen at twilight from the crater floor through a long lens, with
spruces in front of it and the crater flooded with still water.

it exercises the moon as a light (its size, distance and albedo), a
terrain read from a lidar model, plants grown from a profile, a
depth-of-field lens, and the gpu renderer's own ray queries.

    ./bin/slayer draw sets/moonlake.yaml

`moonlake/moon-lake.m4a` is the song the moonlake film is played to:
235.2 seconds of Opus at 48 kHz, with
its lyric timings as a subtitle track. the film itself, the lake's
fires, lasers and lights played in time with the song, is still drawn
by the tools in `improv/moonlake`; this set will draw it, and its
stills, once the film plan reads it.

## melancholia

`melancholia.yaml`: a blue ringed giant, 142,000 km away, filling the
sky over Kilauea Iki at dusk while the trees on the rim burn. made up
for the effect, and said so inside the file.

it exercises a planet with rings, haze and gas absorption, a twilight
sky lit from below the horizon, fires with their heat, soot and smoke,
the same lidar terrain and the same plants as moonlake, and the gpu
renderer.

    ./bin/slayer draw sets/melancholia.yaml

## futian-shore and futian-night

`futian-shore.yaml` and `futian-night.yaml`: a city of 144 towers on the
shore of Shenzhen Bay at sunset, over wet streets in haze, and the same
city at night with no sun. the night set is the shore set with the sun
taken out and the city lit by its own lamps, lasers and windows. each
file stands alone; neither reads the other.

they exercise a 30 m global surface model for the ground, an ocean with
a swell laid over the bay, stands of mangrove placed by ground height,
a city of seeded towers, layered haze, fog and a cloud deck, lasers
from the rooftops, and (at night) emissive lights as the only light.

    ./bin/slayer draw sets/futian-shore.yaml
    ./bin/slayer draw sets/futian-night.yaml

## oakland-larson

`oakland-larson/`: the manufactured Larson spacecraft landed beside a
static glTF mannequin two metres tall, in space with no light but what
the set authors. `set.yaml` is the set; the glTF, its buffer and its
licence stay beside it. [README.md](oakland-larson/README.md) in that
folder says how the visitor is placed.

it exercises importing a glTF model as geometry, with its rights
receipt, beside a model slayer grows itself, on the cpu and gpu paths.

    ./bin/slayer draw sets/oakland-larson/set.yaml --renderer cpu

## alfa

`alfa.yaml` places the native Project 705 model at its cited surfaced
draught of 6.24 m. Its `surface` and `underwater` cameras share the same
calm ocean and hull. The second camera starts in seawater. CPU tracing
exercises the water interface and absorption. Authored sky, lights
and water optics keep the set independent of the source shelf.

    ./bin/slayer draw sets/alfa.yaml --camera surface
    ./bin/slayer draw sets/alfa.yaml --camera underwater

## heard

`heard/`: the orbital city passage from the film heard, version 11,
drawn from its screenplay by the registered scene `heard-film`.
`heard.yaml` is the job and `screenplay.json` is the screenplay it
names.

it exercises a film built from a cut list: a screenplay that composes
stages and other named scenes on a musical beat grid, a moving camera
and lens, terrain and a star catalogue.

    ./bin/slayer draw sets/heard/heard.yaml

the job names no size and no frame rate, so the film draws at whatever
you ask for. run it from the checkout root: `heard-film` opens the
screenplay from the folder you run in, not from the job's folder.

the music is here: `music.wav` is the film's score as heard, and
`score.json` is its beat grid. the screenplay names both relative to its
own folder. slayer checks the audio against the SHA-256 recorded in
`score.json` before it reads anything else, so a changed or re-encoded
`music.wav` refuses to load. the film's timing comes from that grid.

the film reads its terrain from the shelf by citation, as the other sets do: a stage
says `terrain: {from: noaa-crm-2023-hawaii-big-island}` (NOAA's Big Island relief model,
119 MB, in `sources.yaml`), with `file` for a path inside the source when it has one.

the shelf is the folder the `SLAYER_SHELF` setting names, and a stage that needs the
terrain is refused, naming that setting, when it is not set. a terrain given as a path,
absolute or not, is refused. fetch the model with `sources`, or with celestial-data's
`noaa-crm` (not yet on its main) where NOAA's server refuses a plain fetch.

the star catalogue is not on the shelf by citation yet. the screenplay names it under
slayer's data folder (the `SLAYER_DATA` setting), at
`catalogues/2026-11-14-gaia-previs/stars.json`, and a stage that needs it is refused,
naming that setting, when it is not set.

the file is a 4096-star subset of Gaia DR3 with distances, made by celestial-data's
`gaia-previs`, and the screenplay checks its SHA-256. the shelf's
`gaia-dr3-bright-presentation` has no parallaxes, so it cannot stand in for it.
