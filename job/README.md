# job

A job says how to render a scene. A set file says what is in the scene; a
job names a scene and says the film, the time or span, the camera, the
development, the sound and titles laid over it, and what comes out.

The same document serves several workflows. `slayer draw JOB` renders
it here. `slayer watch JOB` draws it live in a terminal as the file is
edited. Queue-oriented fields describe admission, not a public `send`
verb in the current Slayer door. The interactive editor
edits this document and nothing else, so anything done by hand can be done
again from the file.

This package reads and checks the document. It draws nothing and imports no
renderer: only `camera`, `maths` and Puzzlemouth's `yamlfile`.

## The document

The schema is `job.schema.json`, named
`https://github.com/janearc/slayer/schemas/job-v1.json`. It is closed: a
key it does not know is refused with its file, line and column. Every key
carries a description, because the editor shows that description on hover.

Quantities are written `{value: 20, unit: s}`, as in a sequence plan.
Paths are relative to the job file.

| Key | Says |
|---|---|
| `$schema` | the schema's name; required |
| `scene` | which scene; required; exactly one form, below |
| `sources` | source names, identifiers and optional notes for attribution |
| `film` | frame size, sample count, lens and optional crop |
| `renderer` | `cpu`, `gpu`, `gpu-native-shadows` or `gpu-native` |
| `quality` | `exact` (the default) or `preview` |
| `vibes`, `fastlight` | flags, each `on` or `off` |
| `shortcuts` | named approximations, each `on` or `off` |
| `camera` | a camera of the scene by name, or a path |
| `at` | a still: the scene's time |
| `fps`, `duration`, `start`, `scene-duration` | a film: its rate and span |
| `shutter` | motion blur: the open angle and glimpses a frame |
| `print` | plain development: knee, top, bloom, stops |
| `stock` | development through a ninjafilm stock |
| `titles` | words drawn over the frames |
| `sound` | the soundtrack |
| `outputs` | what is written, by role |
| `limits` | memory and time ceilings, for the queue only |

### sources

An optional list records what informed the job. Each entry has a `name`,
a `uri`, and an optional `note`. Records are kept in the canonical job
and are returned by `Job.Sources()`. They are attribution metadata and
do not fetch, import or verify the source.

### scene

Exactly one of:

- `{set: PATH}`: a set file.
- `{smoke: N}`: a numbered smoke.
- `{named: NAME, with: {...}}`: a scene built in Go, by name, with its
  parameters. The parameters are checked by the scene, not by this schema.
  This form is a bridge: each named scene is owed a set file.

  `play: SHEET` beside `named` is a cue sheet (package `cuesheet`) that
  plays the scene's channels from the music; its clock is the job's
  `sound`: a tune or supplied audio with a measured/estimated beat grid.
  See [music](../doc/music.md) for playable scenes and clocks.
- `{frames: DIR}`: frames already rendered (`.pfm` or `.png`, in name
  order). Nothing is traced; only development, titles, sound and the film
  are done. A `.png` holds light already clipped at white; a `.pfm` does
  not.

### film

a preset supplies width and height, and some presets supply a frame
rate. explicit values override the preset.

`extant` names the world's representation. `ray3d` is the default: a film
containing only `extant: ray3d` is equivalent to omitting `film`, including
for cache keys. `voxel` requests a cast; the renderer must be able to cast
the staged scene. `sextants` is a screen view, not a world extant.

For example, to paint only the right half of a picture:

```yaml
renderer: cpu
film:
  hands:
    - name: wash
      kind: watercolor
      pigments: {palette: wn-professional-water-colour}
      profile: {hardness: 0.17, splay: 0.68, density: 0.55, intensity: 0.91, rim: 0.23, tooth: 0.20}
  stack: []
  lens:
    - {min: [0.5, 0], max: [1, 1], hand: wash}
```

- `hands` declares uniquely named `oil`, `acrylic`, `watercolor`, `gouache`,
  `aerosol`, `ink` or `grid` hands. Omit `rays` for `primary`, or use `all`
  to include reflected and refracted rays. `pigments.palette` selects a
  published chart; `profile` overrides brush controls in `[0,1]`.
- `stack` lists initial hand names **bottom first**. Omitted, it uses every
  hand in declaration order. `[]` leaves the world clean while keeping the
  declarations available to lens regions, portals and lamps. A stack holds
  at most eight hands. A lens crossing uses `stack: push` (default) or
  `stack: replace` alongside `hand`.
- Lens rectangles are disjoint, with normalized `[u,v]` coordinates from
  the upper left. The minimum is inclusive and the maximum exclusive.
  Use `extant` inside a region to change its world representation.
- Use `screen: {view: sextants}` to record 2 × 3 cells over the whole
  lens, or put `screen` on a lens region. Use
  `grain: {crystal: 0.8um, seed: 7}` inside a screen for photographic
  grain. Crystal diameter is positive, in micrometres; seed defaults to 0.
- Painting needs traced CPU light through a pinhole, not wire mode, a GPU
  renderer, lighting shortcuts or already-rendered frames. Scene-dependent
  requirements are checked after the scene and renderer have been resolved.

The job, picture and light keys include the ordered painting configuration
and an algorithm revision. Grain seed identity retains all 64 bits. Explicit
`primary` scope, default lens stacking and the default initial hand order
have the same identity as leaving those defaults unsaid.

choose one sampling setting:

- `rays` sets samples per side. `rays: 3` gives nine samples per pixel.
- `samples` sets the total directly, from 1 to 64. `samples: 7` gives
  seven samples per pixel.

exact sample counts support full-frame pinhole stills on the CPU
and the software traversal path on Metal. native traversal, wire
mode, compositing, cached lighting and lighting shortcuts are excluded.
use `--spp` to select the total or `--rays` to select the per-side
count. each replaces the job’s sampling setting. supply one flag.
use per-side sampling for `slayer prove`.

`mode: wire` draws the edges of what the picture's first rays meet, in
place of their light: the same rays, camera, time and things as the
light picture, so the two lie one over the other exactly. On a mesh face
a pixel within half a pixel of the face's nearest edge is white, and the
face between is a faint grey.

A surface with no polygons (a sphere, a plane, a globe, a marched shape)
is a flat dim blue, with no edges made up for it. A height field is that
blue with its sample cells drawn in a pale blue: the cells are real, but
they are not polygons.

A shape that is none of these is a dim magenta. The sky and every volume
are black; nothing is lit or shadowed. The edge's width, its light and the
tints are picked.

The wire is drawn on the cpu only, and `renderer: gpu` or a gpu set is
refused by name. It develops through a plain tone, exposure one; a job's
print or stock still stands over that. `mode: light` is the default, and
a job that says it has the key it would without it.

The presets are data, in `presets.yaml`:

| Preset | Size | Rate |
|---|---|---|
| `portrait` | 1080 by 1920 | |
| `half-portrait` | 1080 by 960 | |
| `portrait-preview` | 360 by 640 | 6 |
| `4k` | 3840 by 2160 | |
| `2k` | 2048 by 1152 | |
| `720` | 1280 by 720 | |
| `320` | 320 by 180 | |
| `imax` | 4096 by 3002 | |
| `imax-2k` | 2048 by 1501 | |
| `video-preview` | 320 by 180 | 6 |
| `video-preview-720` | 1280 by 720 | 6 |

`imax` and `imax-2k` are the sizes the moonlake recipes use. The rest are
picked.

`exposure` sets the positive scale of light in the frame. when absent,
the scene supplies it.

`wide` is the angle across the picture and `tall` the angle down it, in
degrees. A job says at most one. In portrait, `wide: 55` sees about 85
degrees down; `tall` is the way to say what a tall frame should see.

`aperture` is how wide the lens is open, across, and `focus` how far off
it is focused, both in the scene's own unit: metres for a set or a smoke.
A job says both or neither. With them, things at the focus distance are
sharp and things nearer or further are blurred, more the wider the
aperture. Without them the lens is a pinhole and everything is sharp.

A real camera's aperture is millimetres. A wider one, a few centimetres
for a scene in metres, is what makes the blur plain in a small picture.

The blur is made of the pixel's rays, each through another point of the
aperture, so it wants `rays: 4` or more; fewer is noise. On the gpu the
kernel makes those rays and the frame costs what a pinhole's does. A set
whose film has a rig takes its lens from the rig, and an aperture over
it is refused.

width and height are from 1 to 8192. the job accepts 1 to 64 rays
per side, subject to the renderer’s total workload limits.

`region` names a rectangle in the full picture, counting from the top left:
`{left: 20, top: 30, width: 80, height: 60}`. The rectangle must be
nonempty and fit the resolved picture. Its pixels keep the full picture's
camera and scale. `slayer draw JOB --region 20,30,80,60` overrides
the job. see [region draw support](../doc/frame-regions-plan.md#supported-draws)
for the renderer and development limits.

### flags and shortcuts

A flag says the picture departs from the exact tracer's, on purpose. It
is not a quality: `exact` and `preview` say how much of a frame is
drawn; a flag says how its light is found. A picture drawn under one
says so in its record.

    vibes: on
    fastlight: on
    shortcuts:
      lamp-store: off

A shortcut is one named approximation, `on` or `off`:

- `lamp-store`: mist and smoke are lit from a store of each lamp's
  light, made once a frame on the gpu, in place of a march toward every
  lamp at every step. A shadow cast into mist is as soft as a cell of
  the store.
- `sky-looks`: the tracer takes sixteen looks at the sky from every
  surface point a ray meets, a shadow ray along each, at every ray of a
  pixel. Shared, the sixteen are dealt round the pixel's rays: at four
  rays a pixel each takes four, at sixteen each takes one. At one ray a
  pixel nothing changes. Sky-lit shade is a little rougher within a
  pixel.
- `restir` samples direct light from positioned lamps by reusing
  candidates across nearby pixels and earlier frames. it takes priority
  over the lamp store and shared sky looks. see [ReSTIR](../doc/restir.md)
  for supported scenes and the sources of bias.

`fastlight` requests all three light shortcuts.
`vibes` is the flag for films to watch and not to measure: every flag
and every shortcut.

The first of these that says anything decides a shortcut: its own word
under `shortcuts`; then `fastlight`, for a light shortcut; then `vibes`.
Each of those is read from the command line, then the job, then the
set. With nothing said a shortcut is off.

An individual shortcut can stand over an umbrella flag, including an umbrella explicitly set off.
to disable all light shortcuts unconditionally, set `lamp-store`,
`sky-looks` and `restir` off by name. Turning off only the lamp store while shared
sky looks remain enabled is refused.

A set says the two flags under `scene`, the same words. It says no
shortcuts.

Refused, by name: any shortcut on the cpu, through a rig's lens, for a
named scene without shortcut support, or beside a proof.
`lamp-store` supports up to sixteen lamps. `sky-looks` requires
`lamp-store`. `volume-lighting: cached` conflicts with `lamp-store`
and `restir`. ReSTIR requires a pinhole and closed shutter.

`doc/fast-light.md` has the measurements and what each shortcut gets
wrong. Surfaces do not read the lamp store, and should not be made to:
a surface point lies between cells that are inside its own trunk or
under its own ground, which hold no light, so it darkens in patches.

The schema's line for each flag and shortcut is its documentation: the
editor shows it on hover and the door's help prints it (`Switches`).
The canonical form holds a flag as said, `off` too, since a set may say
`on`; it leaves out a shortcut the job's own `fastlight` already says.
A job that says none has the key it had before there were flags.

### camera

Either `{name: NAME}`, a camera the scene defines, or a path in the form a
sequence plan uses: `unit`, `look-at`, `up`, `moves`, `zoom`. `zoom` may
stand beside `name`. `unit` must be the scene's own unit, which for sets
and smokes is `m`, and for a named scene the unit it names, such as `a
thousand kilometres`. This package reads any unit; the renderer, which
knows the scene, refuses one that is not the scene's.

### time

A still says `at`. A film says `fps` and `duration`, and may say `start` and
`scene-duration`. A job says one or the other. A film preset's rate is used when the job
says no `fps`. the frame count is `duration * fps` rounded to the nearest whole frame,
with a minimum of one. frame `i` opens at `start + i / fps` in scene time. with
`scene-duration`, it opens at `start + scene-duration * i / frame-count`. sound and
titles continue to follow playback time.

### shutter

`{angle: {value: 180, unit: deg}, glimpses: 4}`. Each frame is drawn
`glimpses` times across the part of the frame's interval the angle leaves
open, and the light is averaged before development. A frame costs
`glimpses` renders. Absent, a frame is one instant.

On the gpu a camera path's own move is also blurred inside each glimpse:
every ray of a pixel looks from where the camera is at its own moment of
the glimpse's share of the open interval. So `glimpses: 1` blurs a camera
move at the cost of one render, and wants `rays: 4` or more.

Things that move in the scene are not blurred by this, only by glimpses:
each glimpse is the scene at one instant. On the cpu a camera move is
blurred by glimpses alone, as before.

### print and stock

`print: {knee, top, bloom, stops}` is the plain tone curve. `stock:
{name, seed, rated}` develops through a ninjafilm stock: `name` is one of
the shelf (`soot`, `ash`, `smoke`, `dusk`, `pollen`, `lantern`), `seed`
fixes the grain, `rated` is stops of push or pull. A job says one or
neither; with neither, the scene's own print is used.

### titles

`{theme: PATH, rows: N, elements: {NAME: {...}}}`. An element is a hud
element as a set writes one (`kind` of `text`, `frame` or `bar`, with its
place and roles), and may add `from` and `until` in seconds of film time.
Outside that span it is not drawn. `theme` is a colourway file; absent, the
hud's own default is used. `rows` is how many rows of cells the picture is
laid out in, so fewer rows is larger type.

### sound

One of:

- `{tune: SCORE, voicing: VOICING}`: music rendered here from a score and
  a voicing, each a path or `@name` for a built-in. The beat at any moment
  is known from the piece.
- `{file: PATH, from: {value, unit}, score: PATH}`: an audio file, read
  from `from` onward. `score` names a score file giving its beats; without
  one the beats are estimated and said to be.

Sound longer than the film is cut at the film's end; shorter sound is
followed by silence.

### outputs

By role, each a path: `picture` (a still), `raw` (a still's light, as a
`.pfm`), `frames` (a film's directory of numbered pictures), `movie` (the
film as an `.mp4`, with its sound), `gif` (a looping `.gif`), and `note`
(one line for the renders page). A film can write any combination of
`frames`, `movie` and `gif`. A job with no outputs uses the verb's default.
MP4 and audio-file decoding use AVFoundation on macOS with cgo.

Set `outputs: {gif: assembly.gif}` or use `slayer draw job.yaml --out assembly.gif`.
The GIF uses the film's `fps` and `duration`, accepts 1–100 fps, rounds
frame delays to centiseconds and loops indefinitely. Each frame gets an
indexed colour palette. To include sound, also specify `outputs.movie`.

GIF output streams directly when no cache is configured. With a cache,
interruptions leave working PNGs for the next draw, and `--keep-frames`
keeps them after a successful run.
Wide V12 loop example (wide-v12-loop.yaml, removed with the wide V12 set)

## Precedence

For every value more than one level can say, the first that says it wins:
the command line, then the job, then the set, then the scene's own default,
then the built-in default. The job records which values it said, so the
levels below know which to leave alone.

## Sequence plans

A sequence-v1 document is still read. `Lift` turns one into a job with the
same frames: `scene` or `smoke`, `film`, `fps`, `start`, `duration`,
`scene-duration`, `print`, `camera`, and `output` as `outputs.frames`.
Nothing in a shipped plan is edited, because a plan's hash is what lets a
film already rendered resume.

## Identity

`Key` is the sha256 of the job's canonical form: every value that changes
the picture or the sound, with defaults filled in, in a fixed order, and
under `inputs` the sha256 of every file the job reads. Output paths,
limits and the note are not in it.

The files are the set or the frames folder (every file directly in it,
by name and bytes), a played scene's cue sheet, the titles' theme, and
the tune, voicing, sound file and beats. `Inputs` names them. A built-in (`@name`) is not a file: the
build that draws the job holds it, and the drawer adds the build to its
own record. Files the set itself reads (terrain, assets) are not covered.

`PictureKey` is the same without the sound and its files: two jobs with
one picture key draw the same frames whatever their sound, so a changed
tune remakes the movie from the frames already drawn. A played scene
(`scene.play`) is the exception: it moves with its tune, so its sound
stays in its picture key, and a changed tune or voicing draws its frames
again.

A job whose canonical form cannot be written as JSON (a number
that is not finite, in a named scene's `with`) is refused. The digests are
worked out once a job, when a key is first asked for.

## What the package gives

- `Read(path)`: a checked job, its paths resolved, its preset applied.
- `Lift(plan fields)`: a job from a sequence plan's values.
- `With(overrides)`: a job with the command line's values laid over it.
- Accessors for each part, each saying whether the job said it.
- `Key()`, `PictureKey()`, `Canonical()` and `Inputs()`.
- `Presets()`: the table, for the editor and for `slayer list`.
- `Schema()`: the schema's bytes, for the editor.

## What it refuses

Each by name, with the file and place:

- a key it does not know;
- two forms of `scene`, or none;
- `with` without `named`;
- `play` without `named`, or without sound to keep its time;
- `at` beside `fps` or `duration`;
- a film with no duration;
- a film with no rate from the job or its preset;
- `wide` beside `tall`;
- `print` beside `stock`;
- a stock not on the shelf;
- a camera that is a name and a path, or neither, or a path without its
  `unit`, `look-at` and `moves`;
- a camera path or zoom the camera package refuses;
- sound that is a tune and a file, or neither, a tune without its
  voicing, or `from` or `score` without a file;
- a title whose `until` is not after its `from`;
- a still with `movie` or `frames`;
- a film with `picture` or `raw`;
- `shutter` or `sound` on a still;
- a `camera` or `shutter` beside `frames`, where nothing is traced;
- an `aperture` without a `focus` or a `focus` without an `aperture`, or
  an aperture as wide as its focus is far;
- a preset it does not have;
- a bound exceeded.

A refusal wraps `ErrRefused`, so a caller can tell a wrong job from a
file that could not be read.

## Choices made in building

The note above left these open; each was chosen here.

- The schema checks shapes, bounds, names and unknown keys. The relations
  in the list above are checked in Go after it, so each refusal says in
  plain words what is wrong and where. The editor's schema does not flag
  them; reading the job does.
- A job is a film when it says `fps`, `duration`, `start` or
  `scene-duration`. A preset's rate alone does not make a film; it is the
  rate of a film that says no `fps`.
- A still that says no `at` is drawn at scene time zero; `At` says it was
  not said.
- The types are exported with private fields, as `set`'s are, so a caller
  can name what it holds; each part has accessors and nothing else.
- `720` and `320` may be written bare as presets, as well as quoted.
- `outputs.note` is the note's words: one line, with no tab and no line
  break in it. It is not a path.
- `print` says `knee` and `top`; `bloom` and `stops` default to none.
  `stock` says `name`; `seed` and `rated` default to zero.
- A title is a hud element of kind `text`, `frame` or `bar`. A set's
  `label` is left out: it pins to a thing on the set, which a job cannot
  name.
- Bounds the note did not give: a shutter opens above 0 to 360 degrees
  with 1 to 64 glimpses; `stops` -40 to 40, since a rig's raw prints at
  moonlake's 23; `rated` -6 to 6; `seed` 0 to 4294967295; `rows` 2 to
  500, as a set's hud; `limits.memory` in GiB up to 1024, `limits.time`
  in seconds up to a week. The time keys keep a sequence plan's bounds.
- The canonical form holds the paths absolute, so two jobs naming
  different files have different keys, and so does the same job in a
  tree laid out elsewhere. It leaves out the preset's name, since its
  size and rate are what it gave, and a renderer the job does not say.

  It fills in quality `exact`, start 0, easing `linear`, up as the
  scene's, zero bloom, stops, seed and rated, a file's sound from 0, and
  a text's alignment `left`. Numbers are written as `encoding/json`
  writes a float64. The titles are a list in it, in their order.
- `With` lays each override over the job and checks the whole again, as a
  file is checked. `Output` is a still's picture, or a film's movie when
  it ends `.mp4`, its GIF when it ends `.gif`, and its frames otherwise.
  The job's other outputs stay.
  `CameraName` takes the place of the job's camera and keeps its zoom. An
  empty override is refused.
- `Lift` takes a `Plan`, a struct of the plain values a sequence plan
  holds, which the session fills; the camera goes as the plan's YAML. It was
  chosen over exported options because it is the smaller door, and the
  job it makes is checked through the same schema as a file.

## checks

`game test -- ./job` checks schema validation, path resolution, and
job identity. this package checks jobs without tracing a scene.
