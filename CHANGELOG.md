## slayer v0.2.1 11 dec 2026

Interface contracts, generated mocks and post-split documentation.

- **Program and set-reader interfaces with mocks.** Added
  `github.com/slayer-engine/slayer/door/bench` (`Slayer`, `Checkout`, `Runner`,
  `NewExecRunner`, `Size`) and `set.Reader` with immutable
  `set.DefaultReader()`, plus generated `mockgen` mocks in `door/bench/mocks`
  and `set/mocks` registered in `.game5/runs/30-mocks.game` so downstream tools
  can test against Slayer's real interfaces without rendering.
- **CLI contract and test auditing.** Added a no-render `door` contract test
  verifying `door/bench`'s emitted `assess` and `draw` arguments parse cleanly
  against `door`'s declarations, and pinned
  `github.com/slayer-engine/tooling/cmd/testaudit` as a Go tool in both the
  root and `door` modules.
- **Post-split documentation.** Unified the Slayer landing page and updated
  reader, package and agent guides (`README.md`, `PACKAGES.md`, `AGENTS.md`,
  `set/PACKAGE.md`) for the split `slayer-engine` repositories.
- **Standalone test readiness.** Declared `SLAYER_ASSETS` in
  `.game5/wants/slayer_assets.game`, switched `doc/examples/jobs/first-film.yaml`
  to the built-in `@leap` score, and localized pre-split test fixtures in
  `session`, `set`, `improv/magnetar` and `improv/quasar/hosted` so `game check`
  passes in a lone `slayer` checkout.

## slayer v0.2.0 11 dec 2026

The engine split: 13 independently versioned `slayer-engine` Go modules
published cleanly to `dist` and `proxy.golang.org`.

- **Standalone module graph.** Extracted shared foundation, assets,
  manufactory, film, typography, tooling and companion apps into their own
  `github.com/slayer-engine/*` modules pinned at `v0.2.0`, and dropped all
  intra-repo `replace` directives so
  `go install github.com/slayer-engine/slayer/door/cmd/slayer@v0.2.0` works
  cold from the public Go proxy.
- **Verification and hygiene.** Added Tier 1 (`tools/check-tier1.sh`) and
  end-to-end smoke (`tools/e2e-smoke.sh`) verification scripts, exported
  `set.EcosystemV2Schema`, updated `SLAYER_ASSETS` and `SLAYER_SETS`
  resolution for standalone checkouts, bumped pinned `game` to `v0.5.7`, and
  refreshed `art/slayer.ansi` (thrash v12).

## slayer v0.1.12 'Eris' 04 dec 2026 

mostly unexpected release driven by external processes.

- The public README and first-render guide now start with a rendered
  example. New studies cover Caprica, the Tidal Basin, Futian and Bajor.
  The Caprica example develops two exposures from the same raw frame.
  [Scene studies](doc/case-studies/README.md)
- Mesh digests reuse the encoded geometry of repeated meshes. The ocean
  FFT processes neighboring columns together. Both produce the same
  output as before.
- Slash reuses the constructor-to-package index for catalogue lookups.
  Maturity queries select the requested rows before building geometry.

### testing

slayer has historically used sets that have been authored with the express
purpose of stretching the render engine in unit/integration tests. while this
is a very honest means of testing, some of these renders take an extremely
long time. in the interest of expediency, synthetic test renders have been
created that fully exercise the render pipeline without taking the better part
of a day.

- Game checks and release preparation run 12 CPU and six native Metal
  image fixtures against references in Slayer Sets. The fixtures check
  plants, materials, optics, water, volumes, terrain and orbital scenes.
  Set `SLAYER_SETS` to a companion checkout with the fixture collection.
  [Draw fixtures](doc/draw-fixtures.md)

## slayer v0.1.11 'Trantor' 04 dec 2026

                   yes, it is time, voxels are here.
                   _______           _______  _       _______
         |\     /|(  ___  )|\     /|(  ____ \( \     (  ____ \
         | )   ( || (   ) |( \   / )| (    \/| (     | (    \/
         | |   | || |   | | \ (_) / | (__    | |     | (_____
         ( (   ) )| |   | |  ) _ (  |  __)   | |     (_____  )
          \ \_/ / | |   | | / ( ) \ | (      | |           ) |
           \   /  | (___) |( /   \ )| (____/\| (____/Y\____) |
            \_/   (_______)|/     \|(_______/(_______|_______)

This release adds shape fitting for mixed voxel forms, including pyramids,
icosahedra and cubes, with mesh and net surfaces. Go callers can supply a
custom fitting function.

- `slayer vaults export` writes the staged static geometry of a YAZ view
  or a named object as a GLB. The optional NanoVDB build can also export
  continuous voxel recipes as level sets and read them back into a set.
  See [Oakland exchange](https://github.com/slayer-engine/assets/blob/main/oakland/EXCHANGE.md).
- Voxel sculptures can use continuous lofts and fitted mesh surfaces.
  Alder Mere Farm uses the new voxel yard fittings, and the manufactory
  adds 617 seeded tree species.

Before you upgrade:

- A `.yaz` is a zip archive now, not one gzip-compressed YAML document.
  Its `yaz.yaml` is the version 1 authoring document, and the bundle's
  files sit beside it at their virtual paths. The document's `assets`
  key, with its inline `text` and `base64` payloads, is gone; `files`
  lists every file in the archive with its SHA-256.
- There is no reader for the old form. Repack a bundle with `slayer vaults pack FOLDER --out FILE.yaz`; `slayer vaults unpack FILE.yaz FOLDER` takes one apart. The construction document's `.yaz` is the
  same container with nothing beside its `yaz.yaml`.
- The document keeps version 1, since version 2 is the construction
  document's; the container is what changed, and it is new in this
  release.
- A file is inflated only when it is opened, and checked against its
  digest as it is read. Limits are 256 MiB a file, 1 GiB for all files
  and 8 MiB for `yaz.yaml`, where they were 2 MiB and 4 MiB inline.
- In Go, `DecodeYAZ` takes an `io.ReaderAt` and a size, `EncodeYAZ` takes
  an `fs.FS` to read the listed files from, and `OpenYAZ`, `Gather`,
  `Unpack` and `Document.Verify` are new. `InlineAsset`,
  `NewInlineAsset`, `MaxInlineAssetBytes`, `MaxInlineTotalBytes` and
  `MaxYAZBytes` are gone.

What is new:
                      
                  did you want fries with that                     
                      _ __ ___   ___ _ __  
                     | '_ ` _ \ / __| '_ \ 
                     | | | | | | (__| |_) |
                     |_| |_| |_|\___| .__/ 
                                    | |    
                                    |_|    
                     
- Interactive Slash exposes Taxa and Code over MCP for catalog lookup,
  code inspection, and scoped Game tests, coverage, and mutations. Rash can
  call tools on configured local MCP servers. [Slash MCP guide](doc/slash-mcp.md)
- A terrain can grow `plants` over its ground, as it strews stones:
  `kinds` of clumped grass, rush or heath in the cells of an outline, on
  one surface of its cover, each as often as it takes to the slope, how
  wet the ground lies (low ground and `wet` lines), how near a cliff's
  `edge`, and its `patches`.
- A terrain's `hedges` and `clumps` stand the set's plant recipes where
  it places them. No plant stands in its clearings, the strew's or the
  terraces'; a cover past 1,000,000 plants is refused.
- With `SLAYER_SCROOGE=1` the cover is a scrooge hierarchy of patches:
  a plant opened at a pixel's footprint is drawn blade by blade, the rest
  thinned.
- The seasonal book has hardy fuchsia (`fuchsia-magellanica`) and the
  rugosa rose (`rosa-rugosa`), shrubs for hedges and clumps.
- A set whose sun is down, and which says no sky, is lit by the twilight
  that sun leaves in the air, computed, where it was black; its exposure
  is the job's or the film's, or else a meter's: a level grey card under
  that sky reads its own reflectance.
- A material may be a `Sheet`, as paper is: a lamp behind it lights its
  face by the share it lets through, and a lamp's shadow ray passes it by
  that share. Gadget assemblies have a `kraft-paper` finish, and `wax`.
- A gadget assembly's lamp may say `candela`, a light of watts a steradian
  at the picture's exposure, its part a flame; a part may `vary` each copy
  by a seed and `settle` each onto the box under it.
- A terrain can lay flights of `terraces`: each tread the ground between
  contours a `rise` apart (or a `tread` deep), level where its cut and
  fill balance; a dry-stone wall of the strew's stones along each riser,
  as high as the drop, leaning by its `batter` under a `cope`; `soil` on
  the treads, `tilled` under a field. A field over a flight is sown along
  its contours, never on a wall; things founded there stand on the treads.
- Inside a flight's outline each tread eases into the hillside across a
  margin, at no more than its `grade` from the natural ground, the rise
  over the grade wide or a wider `margin`; each riser's wall runs on
  across it, tapering to nothing at the outline. No face of bare earth
  stands at the flight's sides, foot or head.
- A flight can carry `water`: a stone-lined channel along each tread at
  the foot of the wall over it, its bed falling at a `fall`; at its
  downstream end the water runs out through a spout in the wall below
  and falls into the next channel, which runs back the other way, from
  the `head` to the `outfall`. The treads stay level.
- No corn stands in a channel. In Go, `terrace.Flight` gains `Water`,
  `Laid` gains `Runs` and `Watered`.
- In Go, `strew.Wall` gains `Batter`, `Cope` and `Heights`, a height at
  each corner to taper by, `cereals.Field` gains
  `Lines`, rows along lines instead of straight across, and
  `cereals.Inside` is exported. The new package is `titan/terrace`.
- A set can keep ground `clear`: named outlines, a walk or a stair, and
  what each is `for`, by the name of a thing, a recipe, a kind, a flight
  or a field. A thing standing in one, or a flight or a field over one,
  that it is not for is refused when the set is read, naming both, so
  `slayer assess` says so before anything is drawn.
- A strew's `clear` outlines keep its strewn stones off their ground, and
  its walls and a flight's stand through them. Before, a wall was cut
  there too, and a flight a set kept clear of stones drew its risers as
  bare earth.
- A strew refused says which wall and why, or how many stones it may lay
  and how many of them in walls. A taper holding a drop only between its
  wall's corners lays no wall; it was a wall of no height that refused
  the whole strew, and with it the set. In Go, `strew.Wall` gains `Name`.
- Fields now follow the terrace contours to each tread's ends and far
  edge. The row planner extends the contour past the tread, mitres bends
  to preserve wall clearance, and skips segments that fold back within
  half a row spacing. The distillery fields now hold about 141,000 plants,
  up from 68,000.
- A flight's channel water is clear water of rank -1, under the rank a
  set's clear things have until they say one, so a set's sea of water's
  index draws beside it at rank 0.
- A terrain cover's surface can say a `sward`: grass that stands as
  blades on the drawn ground within `near` metres of the camera, in tufts
  of shared meshes placed by cell and seed, upright on the ground and
  thinning with the surface's weight. Its height, spread, width,
  density, bend, colours, straw, tussocks, reach and seed are the set's.
  The basin meadow's blades are made by the same code.
- A sward stands at most 600000 tufts (pi near squared density over 24),
  refused at reading past that. Its camera stands at a place: one that
  stands off a thing is refused, as made ground's is. The draw's notes
  say how many tufts and blades stood.
- Within a sward's thinning band the surface's mottle is the mix its
  grains are drawn about, with no relief, and rises to whole at `near`:
  a covered ground with a sward is smoother near the camera than the
  same cover without one.
- A terrain can say a `bed` beside its `sea`, `{depth, slope}`: every
  height at or below the sea is laid on a shelf falling at the slope from
  the nearest land to the depth. A surface model holds the sea as a flat
  face with no bed under it, and a sea set a little above that face was
  a shelf the whole sea broke on, drawn as foam on the CPU. A bed with no
  sea, no depth or no slope is refused.
- Cameras can target terrain-founded placements, including things defined
  with `east` and `north` alone. With generated ground, the placement and
  the camera keep their offset on the rendered mesh. Slayer reports the
  camera adjustment and rebuilds the ground around the new view when it
  moves at least a metre or turns at least half a degree.
- A camera's `loc_relative` may say `standoff_over: ground` (schema version
  2), to stand its `standoff_z` over the drawn ground where the camera
  stands, so 1.65 is an eye's height up any slope. The default, `thing`,
  is what it always was, metres over the thing's feet.
- A Vaults view can say a `when`: a `date`, a `timeofday` and a
  `utc-offset`, meaning what the scene keys of those names mean. Drawing
  the view writes them over the scene it names, so one scene file serves
  many days, and the sun is worked to the bit as the keys in the file
  would work it.
- Searching's film data lives under `searching/` in slayer-sets, with the
  reveal reference kept in that collection's archive. Ferruccio browses
  the companion library and preserves source manifests when saving a
  scene there. Its bundled catalogue and schemas come from Slayer's
  producer files. The refreshed [Ferruccio Quick Start](https://github.com/slayer-engine/ferruccio/blob/main/doc/Ferruccio%20Quick%20Start.pdf)
  shows the companion library workflow, the Larson scenes and the render settings.
- The Alfa golden at `sets/alfa.yaml` has separate views above and below
  the waterline and runs without a source shelf.
- A `when` needs a view with its own `scene`, a scene with a `location`
  and no typed sun, and a plain integer `timeofday`. Packing, a draw and
  the catalogue hold every `when` to its scene through the set reader,
  so a when the scene keys refuse never packs.
- `vaults pack` leaves out dotfiles, dot-folders and its own archive and
  says so on standard error; `vaults unpack` writes the whole bundle or
  nothing. Names that differ only in case are refused.
- The distillery bundle at `distillery/distillery.yaz` in slayer-sets has
  four seasonal views named `spring-arbor`, `midsummer-coast`,
  `harvest-terraces` and `autumn-estate`. The stillhouse has a working
  hall, barrel store and cask detail, with aged oak and darkened steel.
  The same scene includes the cornfields and the luminaria walk from
  the coast to the court, with views at dusk and after dark.

  Select a view with `slayer draw FILE.yaz --camera VIEW`.

## slayer v0.1.10 'Bajor'

Yaz, Qwen: Slayer v0.1.10 'Bajor' is released.

this release gives the Caprica worlds a catalogue of their own and makes
the first edits to a scene from words. Vaults keeps Caprica's named
members, their scopes and their storage, authored in one compressed YAZ
document, and Bajor's Milky Way is now built in Go.

A Qwen 3.5 4B
checkpoint, adapted for one contract and run locally, edits a scene through
rash (its training and evaluation records are kept in
[contrib/local-model](contrib/local-model/README.md)): it proposes one small typed change, and slayer's own reader and
assessor decide whether the change stands.

Scenes are data now. The
authored worlds have moved to the slayer-sets repository, set constructors
declare their options once, and slash, a small shell, walks the checkout
and the manufactory's taxa. Eleven tools that were programs of their own
are verbs of `slayer`. Several command lines, paths and settings change;
they are listed first.

Before you upgrade:

- Authored sets other than the golden sets live in the slayer-sets
  repository. Set `SLAYER_SETS` to a checkout of it, or to the repository
  pinned with `@tag`. `ship-ready` and the Ferruccio build and image
  scripts refuse without it. The golden sets that stay in `sets/` are
  listed in [the sets notes](sets/README.md).
- `SLAYER_DATA` is the root of slayer's data. Heard's star catalogue is
  read under it, at `catalogues/2026-11-14-gaia-previs/stars.json`, and a
  stage that needs it refuses without it. Heard's terrain is read from the
  source shelf. See [getting started](doc/getting-started.md) and
  [the sets notes](sets/README.md).
- The settings file is read strictly: a key slayer does not know, or a
  value of the wrong shape, is refused with the file, the line and the key.
- These programs are gone: `cmd/beats`, `cmd/caprica-lookbook`, `cmd/demo`,
  `cmd/sources`, `cmd/scene-complexity`, `cmd/workload-preflight`, `cmd/system-anchor`,
  `cmd/weather-landmarks`, `cmd/catalogue`, `cmd/swarm`, `tools/lighting-census`,
  `tools/maturity`, `tools/tiers`, `tools/mutate`, `tools/modulezip` and `tools/render`.
  The verbs that replace them are listed below. `game mutants` is the mutation run.
- Packages moved: the lighting census library to `census/`, the
  pterosaur studies to `reptiles/pterosaurs`, and the adult-human studies
  to the `primates` package. `studies/`, `materials/specimen` and the
  analytic and cone conifers are removed; the plants/conifers grower is the
  one conifer path.

- Added: the Yoshino cherry, the American elm and the London plane are
  drawn at every stage of their year: dormant, bud-break, leaf-out, full
  leaf, colouring and falling, and the Yoshino with its bloom open or its
  petals down over each. A recipe names the tree by its binomial.

  `plant: {species: Prunus × yedoensis}` with `season: leaf-out` and
  `bloom: in-bloom`, or `season: by-date`, needs no per-season kind. The
  stages the old Yoshino and elm kinds drew are drawn by them, byte for
  byte. See [a tree drawn by stage](doc/plant-profile-recipes.md#a-tree-drawn-by-stage).

  What a new stage looks like (shares of leaf length and number, bud and
  green colours, litter) is authored, not measured.
- Added: a plant recipe's season may be `by-date`. gophernology works the
  plant's leaf stage and bloom for the scene's date and location from
  the NOAA 1991-2020 daily normals the scene names in `climate-normals`.
  One table gives the stage drawn; a plant that keeps its leaves is in
  full leaf.

  A stage, or for the Yoshino a bloom, gophernology does not know is
  refused, never guessed, and so is a scene without a date, a location or
  the normals, and a profile with no species. An explicit season, stage
  or bloom wins. See [a plant by date](doc/plant-profile-recipes.md#a-plant-by-date).

  Seasonal profiles take an optional `species`, the binomial gophernology
  knows the plant by; the built-in book names it for the valley oak and
  the rows whose kind is a binomial. As of gophernology v0.0.1 no built-in
  plant can be drawn by date yet: none is in its catalogue with fits.
- Changed: slayer requires gophernology v0.0.1 and celestial v0.0.11.
  The built-in seasonal book's bytes change with its species lines, so
  recipe and job keys of sets that read it change; the plants are made
  as before.
- Changed: ferruccio's copies of the ecosystem schemas match slayer's
  again, with the Tidal Basin's ground keys and the staged plant recipe.

- Changed: these tools are verbs of `slayer` now, each with the arguments
  it took before, and their code is in a library package:
  - `cmd/beats` is `slayer beats`
  - `cmd/caprica-lookbook` is `slayer caprica-lookbook`
  - `cmd/demo` is `slayer demo list` and `slayer demo show`
  - `cmd/sources` is `slayer sources fetch`, `check`, `path` and `verify`;
    the pre-build step runs `slayer sources verify`
  - `cmd/scene-complexity` is `slayer scene-complexity`
  - `cmd/workload-preflight` is `slayer workload-preflight`
  - `cmd/system-anchor` is `slayer system-anchor SET`
  - `cmd/weather-landmarks` is `slayer weather-landmarks SET`
  - `tools/lighting-census/cmd/report` is `slayer lighting-census`
  - `cmd/catalogue` is `slayer catalogue`, with `list`, `resources`,
    `inventory`, `census`, `hash`, `maturity`, `render` and `pdf`;
    `tools/maturity` is `slayer catalogue maturity`
  - the Vaults inspector is `slayer vaults`

  `slayer catalogue hash` is new: a SHA-256 of what each kind makes, one
  line for each kind and seed. `slayer pre-flight` lists the settings in
  force, where each came from, and a fix for each failed check; `slayer
  test-slay` draws a clay ball, with the CPU when Metal has no device. See
  [the front door](door/PACKAGE.md).

- Added: Vaults, a catalogue of Caprica's named, durable world members: scoped overlays,
  transactional bbolt storage, frame queries and a scale ladder, authored in YAZ, a
  bounded compressed YAML document that carries its scene and profile assets.

  `slayer vaults DOCUMENT --camera NAME --store PATH` answers which members a camera
  would open. It is a catalogue prototype: it does not decide what the renderer builds.
  See [the Vaults notes](vaults/README.md) and
  [YAZ authoring](vaults/authoring/README.md).

- Added: Caprica local frames. World cameras can sit at metre offsets on a
  body, city platforms are fitted to authored terrain with deterministic
  site planning, the Azure flock and a viewing tank of fish schools are
  attached at a fixed epoch, and Azure has a cloud deck. Bajor's Milky Way
  is built in Go and kept as a set package. See
  [city site planning](doc/city-site-planning.md).

- Added: `rash --scene FILE` in slash, an edit loop on one contract, the body ratio of
  an adult human. The model proposes one typed edit; code does the arithmetic and the
  bounds; slayer's reader and assessor check the result, and confirm nothing changed but
  the named value.

  The scene is copied into a session folder with an append-only record of each turn, and
  the original is never written; `undo`, `redo`, `keep`, `show` and `log` work on the
  session. Edits are spliced into the file's own bytes, so its layout and comments are
  kept. The model is a checkpoint manifest named by `rash-checkpoint` in the settings,
  its files pinned by SHA-256 and verified before it is used; `--replay` answers from a
  recorded session instead. See [the rash design](https://github.com/slayer-engine/slash/blob/main/rash/DESIGN.md).

- Added: **slash, the slayer shell**, `bin/slash` says what each package is on
  entering it, and holds the checkout's own commands beside the coreutils.
  `taxa` enters a view of the manufactory's animal and plant taxa, where `ls -l`
  lists each constructor's parameters and `./NAME --help` describes one; `taxa
  NAME --param value` prints the set that would place it, without drawing.

  `incoming` fetches in the background and shows how far behind the branch is
  and what merges cleanly. The prompt and output are highlighted by role in
  Charmtone, with every colour held to 4.5 to 1 contrast on dark and light
  grounds; the line editor has emacs keys and tab completion. `rash WORDS` asks
  a local model for a set. See [the slash notes](https://github.com/slayer-engine/slash/blob/main/cmd/slash/PACKAGE.md), and
  `cmd/slash/slash.tape` for a recording made with vhs.

- Added: `dispatch`, which picks the local model for a request by counting
  what it asks for, with no model in the loop. Tiers are set in the
  settings file, a tier with no model is skipped upward, and each choice is
  logged. `slayer dispatch-check` measures it over cases. See
  [dispatch](door/dispatch/PACKAGE.md).

- Added: set constructors declare their options once (pose, count,
  representation, phase, seconds, season), the set reader checks them, and
  a constructor can write the set that places its kind. The fish,
  pinniped, theropod, squid and whale books list their species. Packages
  have PACKAGE.md pages saying what each is and where it sits. See
  [set](set/PACKAGE.md) and [the manufactory](https://github.com/slayer-engine/manufactory/blob/main/manufacture/PACKAGE.md).

- Added: vehicles. Aircraft, race cars, trucks and ground-effect craft are
  built from one YAML profile schema, with a built-in profile for each
  vehicle and a sidecar file for a new design. Wheels, duct fans,
  propellers and rotors turn with scene time, open intakes are modelled,
  and installed power units are checked against their mounts and listed in
  `slayer catalogue inventory`. Four sets under `sets/vehicles` show them.

  See [the vehicle profiles](doc/model/vehicles/vehicle-profiles.md).

- Added: native human recipe blocks in sets (proportions, stature, torso,
  skin, ears, pelvis and chest), and face cameras staged from posed
  features, checked for visibility against the scene. See the
  [human notes](doc/model/bioform/human/README.md) and
  [bioform framing](doc/bioform-framing.md).

- Added: an Engines family in the manufactory's gadgets: jet engine
  displays with afterburner plumes, a wide V12 with its firing order and a
  cutaway camera, and Napier Deltic and other power units, with moving
  propulsion assemblies authored in YAML. See
  [the engine displays](doc/model/gadgets/engine-displays.md).

- Added: GIF output for films, with `outputs: {gif: NAME.gif}` or `slayer
  draw JOB --out NAME.gif`, 1 to 100 frames a second, looping, with
  `--keep-frames` to keep the PNGs. CPU renders have their own Azazel lane
  and wait on the host's load. See [jobs and film](job/README.md) and
  [Azazel](doc/azazel.md).

- Changed: `azazel submit` starts a worker when none holds the queue, so
  submitted work no longer waits for someone to run `azazel work`. Azazel's
  queue verbs read slayer's config, whose new `queue` key stands in for
  `--queue`. See [Azazel](doc/azazel.md).

- Changed: Azazel governs how many CPU renders run by measurement, not a
  fixed two. Another starts while memory pressure is normal and the
  one-minute load, counting the workers of starts it cannot show yet, is
  under seven eighths of the processors. `--cpu-jobs` and the new
  `azazel-cpu-jobs` key in slayer's config set a ceiling, 64 by default.
  A busy GPU no longer holds CPU work.

- Changed: tests that read moved worlds stand on small fixtures in their
  own `testdata`, the suite has its documented time limit, and command
  tests no longer read personal settings. Ferruccio's schemas are kept in
  step with the set schemas, and its build takes the slayer-sets folder.

- added very superficial voxel support; this will be expanded. stay tuned.

## slayer v0.1.9 

this release moves us closer to constructing whole planetary systems and
choosing where to look within them. it also gives ferruccio more of the
tools needed to work with a scene, and adds native people and articulated
animals. the planetary system work is still in progress: a single set
containing every Caprica body, its flock and all of its cameras is not yet
the delivered interface.

- Added: set constructors for generated rocky planets and gas giants,
  binary stars, and lava-drop systems with locked planets. Generated worlds
  gain coast and biome colouring, atmosphere and cloud controls, banded gas
  and opt-in spherical relief. Finite local cloud decks have feathered
  boundaries. `coastcams` helps choose camera positions near coasts.

- Added: an experimental flowing gas giant for fixed, metre-scale stills,
  with one directional sun and shadows from static bodies. Optional samples
  across a distant solar disc soften opaque shadow boundaries; shadow fill
  is an artistic control. This path still refuses binary or additional
  lights, films, shutters and moving cameras. See
  [the flowing-giant notes](doc/flowing-giant-multiple-bodies.md).

- Added: the Caprica look-book inputs and planetary studies, including
  Azure's Hatzegopteryx flock. These are authored studies. The restored-scale
  binary system draft in Slayer Sets remains unassessed;
  its comet pieces, haze and illuminated polar crown are visual choices,
  not a simulation of comet deposition or atmospheric evolution.

- Added: two native adult-human anatomy families, articulated eyes, procedural skin and
  rooted grooms. Set YAML can animate supported human and orca joint clips and attach
  props to named bones. Live pose clips and the opt-in skin diffusion, thin-tissue and
  fibre studies use the CPU renderer; the densest grooms exceed the catalogue face
  limit. See the [human notes](doc/model/bioform/human/README.md) and
  [pose clips](doc/model/bioform/pose-clips.md).

- Changed: ferruccio can open its playground and examples, browse surveyed
  sets on a map, search and edit supported objects, and retry after missing
  shelf data is repaired. Its working view has camera, film-frame, light
  and volume context; it is a preview, with disclosed proxy and precision
  limits, not the final render. Full stills retain supported authored
  camera paths, zoom and time, and provide output and progress details.

  The packaged app can start a private Azazel queue or use an existing one.
  Ferruccio submits stills; inspecting a film in the working view does not
  submit a film render. See the [quick start](https://github.com/slayer-engine/ferruccio/blob/main/doc/quick-start.md),
  [working view](https://github.com/slayer-engine/ferruccio/blob/main/doc/WORKING-VIEW.md) and
  [full still notes](https://github.com/slayer-engine/ferruccio/blob/main/internal/preview/FULL-RENDER.md).

- Added: exact totals of 1–64 samples per pixel, including eligible native
  Metal pinhole stills, and the 1080 × 960 `half-portrait` film preset.
  Existing region, lens and renderer restrictions still apply. `rays`
  remains a per-side count: `rays: 3` is nine samples per pixel. See
  [jobs and film](job/README.md).

- Fixed: ReSTIR shader insertion after the surface-lighting interface
  changed. The catalogue now lists the native human and material studies;
  historical seeded scavenged scenes keep their original candidate order.
  Set schema checks and snake-pattern checks now account for the newer
  flowing-body, cloud-deck and warped-coat controls.

- Changed: planetary examples and study jobs use portable output locations
  instead of machine-specific paths. The build's research citations can be
  fetched with `game run sources-fetch -- --research`; `SLAYER_SHELF`,
  `SLAYER_DATA` and `SLAYER_CACHE` can point at shared data and caches.

## slayer v0.1.8 25 nov 2026

- i am still not a potato

## slayer v0.1.7 25 nov 2026

- fussing with github actions to get ferruccio built with releases

## slayer  v0.1.6 25 nov 2026

i accidentally shipped 014 as 015, so we skipped 014, and the nominal current release as
of today is 016. today's release is primarily a reorganization of taxonomy, so we can
move towards a common constructor for all procedurally generated things.

to state things clearly: the goal from here forward is to be able to procedurally
generate anything from a single domicile to an entire planetary system without bespoke
constructors or even weird yaml. the goal is to have fewer than sity-four parameters
necessary to generate anything from a pebble to a planetary system, and have slayer
understand how to represent and construct that, and only render what you want at the
time you want it rendered.

this means it would undersand that there's ten planets around a binary star system, but
might only be interested in the third planet, and just one thing orbiting that planet.
but you'd be able to preserve that because the constructors are deterministic. anyways,
now that we have that out of the way.

this release is a mid-week release (we've been releasing on mondays, about once a week,
with about 300kloc of diff per release, and this cadence suits the project well). the
reason for this is we are shipping Ferruccio properly today, and that is meant to be the
graphical (native, golang, metal) interface to slayer. this will be built with github
actions and available from the releases tab. i can't afford the apple tax for having my
binary signed and that's okay.

there's kind of a lot of organizational changes in this release but
fundamentally there isn't much change in how slayer, azazel, or ferruccio
actually work. so i'm going to omit the big dramatic changelog entry, and next
monday we'll include something more interesting here.

please keep your arms inside the car at all times, and do not touch any of the
space telescopes or mosasaurs.

## slayer 0.1.4 23 nov 2026

this is an incremental release. the code is a lot cleaner, the documentation
is getting better, and it's better organized. for the most part, it builds,
and should do so easily on your system if you follow quickstart.md.

if you have questions, open an issue in the repository. i will be
reorganizing a little bit, primarily moving models out to their own
repository, so that this repository can focus on the tracer and renderer.

- Changed: the observatory summit is two sets, `sets/golden-hour-summit.yaml`
  (the golden hour, was `doc/golden-hour-site.yaml`) and
  `sets/moonlit-summit.yaml` (a low full moon at 23:00, was
  `session/testdata/quality-summit-moon-preview.yaml`). The other
  `quality-summit-*` sets are gone. `slayer draw FILE --width W --height H
  --rays N` draws either at another size, and `--camera` picks a camera.

- Added: `slayer draw --fetch-terrain` and `--refresh-terrain` tend the
  set's datasets and then draw; `slayer assess --check-terrain` exits 1
  where the shelf differs from the source.

- Added: `--places PATH` on `slayer draw` and `slayer assess` writes the
  table of where each thing was stood, as `hillside -places` did.

- Changed: the package that opens a job, stages its set and draws its
  frames is `session`; it was `hillside`. Code that imports
  `github.com/janearc/slayer/hillside` imports
  `github.com/janearc/slayer/session`, and the names in it are the same.

  The command `hillside` is on its way out. What it drew from a set file
  or a sequence plan, `slayer draw FILE` draws; `slayer assess FILE` says
  whether a file will draw, and how many frames, without drawing.

- Added: `sets/spitzer-specimen.yaml`, `sets/hubble-specimen.yaml` and
  `sets/webb-specimen.yaml`: one telescope each, in space, under one sun
  and a black sky. They take the place of `doc/space-spitzer.yaml`,
  `doc/space-hubble.yaml` and `doc/space-webb.yaml` for looking at a
  craft; those hang it 100 m over a patch of ground and are black only
  under the old command's `-sky black`.

- Added: `slayer prove JOB RAW`, which does what `hillside -prove` did:
  it replays chosen pixels of a raw drawn on the cpu through the exact
  tracer and holds each to the raw bit for bit. `--pixel "X,Y;X,Y"` names
  pixels, `--many N` has the raw's own bytes pick more, `--frame N` says
  which frame of a film the raw is, and `--proof DIR` says where the
  sheet goes.

- Changed: `hillside` has no `-faces` flag, and no scene is refused for
  how many faces it keeps. A command line that passes `-faces` now fails;
  leave it out. No thing is refused for its faces or its leaves either: a
  thing past the old face budget is flattened and a tree past its cell
  budget is grown, and both are drawn. Only a tree whose cells cannot be
  counted is refused, by its own error.

  Portofino's holm oaks, some past 1024 cells, now draw.

- Changed: a film's pixel samples start at the points of the
  (0,2)-sequence, moved to the middles of their strata, and a set's film
  says the filter they are spread under: `tent`, `trapezoid`, `box` or
  `grid`, the tent where it says none. The pattern of each pixel's own
  left a grain along every straight edge; a straight edge is now drawn
  the same all along it, and sixteen rays give seventeen even shades.

  A picture drawn from a set that names no filter is drawn from other
  points than before, so its noise and its edges change; its mean light
  does not. Both schemas say the filter, and `doc/sets.md` says what each
  costs in contrast.

- Changed: a set that gives a sun an azimuth without an altitude, or an
  altitude without an azimuth, is refused by the schemas. A moon scene
  whose date and place work a sun above the horizon is refused by the set
  reader.

- Fixed: bright single-pixel specks in haze lit by many lamps. A step
  through a medium walked the lamp tree from its root, and where the point
  was inside a node's box, or near it for the box's size, the node's worth
  was wrong: a lamp close by was taken rarely and then counted for it, a
  weight many times the step's light.

  A step now splits such a node, after Conty Estevez and Kulla, "Importance
  sampling of many lights with adaptive tree splitting" (2018), into at most
  eight nodes and takes one lamp from each, and takes a sun at every step and
  not by chance.

  While the split is not full, no pick weighs more than four times the light of
  its node's lamps; where lamps are thick the eighth node, the one round
  the point, is still walked the old way, and some grain stays there.

  The mean light is the same; a picture with lamps in air is drawn with other
  noise, and a step may ask up to eight lamps of the tree where it asked
  one, so such a picture takes two to five times as long to draw. The
  picture meter reads lamp-lit fog more truly for it: a one-ray picture
  with the old pick mostly missed the lamps and opened the exposure.

- Fixed: the shoulder is continuous at the knee for a saturated colour.
  A colour whose luminance was under the knee but whose brightest part was
  over white was clipped a part at a time, and the same colour a hair over
  the knee was drawn toward white, so the print jumped there.

  Such a colour is now drawn toward white along its hue under the knee as
  above it. A colour that fits under white is unchanged. The GPU developer's
  kernel restates the same.

- Fixed: `noise.Fractal` and `noise.Fractals` at a point where every
  coordinate is zero, with a very large number of octaves, no longer loop
  for every octave. The sum ends when an octave's share has fallen to
  nothing, and the result is the same.

- Fixed: black lines along the crests of a sea. A look mirrored off one
  wave into the next met the second past the bounce limit and was drawn
  by clear water's own colour, which is none. Water there now takes the
  sky along its mirrored way by Fresnel's share, on the CPU and on the
  GPU, whose last bounce had kept the black lines.

- Fixed: nested rings and shards in the sea near the camera. A look
  leaving the sea started inside the touch within which the sea's search
  counts a ray as met, so a bent look began above the surface it had just
  crossed and met it again. It now starts two touches away, on the side
  it leaves toward, on both tracers. The sea's shading slopes are read by
  cubic convolution, which has no kinks at the sample lines.

- Fixed: a rough sea mirrored the sky as polished metal. The slope the
  waves do not carry, and that of the bands a pixel is too wide to show,
  went to the sun's highlight alone, so the mirrored sky saw a surface
  with no wave shorter than the finest band.

  A look that enters a sea from above is now mirrored by four small faces
  drawn from the same Gaussian of slopes as the highlight, each weighed by the
  area it shows the eye and Fresnel's share at its tilt; the last bounce's sky
  the same. The bend is not roughened.

- Fixed: almost no white water where a sea meets the land. Land samples
  beside the water carried no breaking share, so the water between them
  and the next sample read as barely breaking. At the waterline every
  wave has broken, and it now shows.

- Fixed: a ray over a sea with no edge that used up its search steps was
  dropped as a miss. It now ends on the mean plane and is counted.

- Fixed: grain in a wrinkled surface drawn at more than one sample a
  pixel. Both tracers faded a wrinkle by the width of one sample, not of
  the finished pixel, so at four samples a side the fade began four times
  too far away. The kernel now reads the samples along a pixel's side from
  the exposure row, which a closed shutter carries too, and the processor
  measures the finished pixel's width. Texture footprints stay a sample's.

- Fixed: a ridge of surveyed ground shaded by the wrong side. Where a mesh
  is shaded smooth and the normal its corners blend to opposes the face
  the eye sees, as the ground's does at a ridge where a survey has four
  metres between samples, the point the lamps and the sky were asked from
  was raised under the face, where every ray is shut out.

  Such a normal is now turned over to the eye's side of the face, and the
  point is not lifted across it. Where a smooth normal does not oppose the
  face, a mesh is shaded as any shape is.

- Fixed: a lit window of a tower drawn at a coarse level lost its light.
  A band drawn bare, and a window drawn coarse, now keep their lit windows.

- Fixed: a draw on the GPU kept waiting on the device after its context
  was cancelled. The wait now ends with the context, and a stop lowers the
  ceiling on a band's size.

- Fixed: `azazel`, the queue. A render whose supervisor died while the
  render lived is written in the ledger, with its process group and since
  when, and cancelling it signals the group. A group recorded under
  another boot is not taken as ours. A stored start time after now no
  longer holds the GPU's spacing, and a lease held by a running render is
  renewed.

- Changed: the cement-bound aggregate of a bridge deck has no gloss. At a gloss of 0.1 the
  slab was a faint but perfect mirror, since a surface's gloss is not
  blurred by its roughness: the water showed on the deck's underside and
  a laser beam drew a sharp line across its edge. A rough slab throws no
  mirror image, so its gloss is nought. Every bridge made from the bridge
  culture changes.

- Changed: the GPU draw refuses a world with a lamp tree and more than
  seven distant lamps, suns. A step through a medium asks every distant
  lamp, a lamp outside the tree and eight from it, and the kernel holds
  sixteen asks; a world with eight suns and a tree would have lost a
  lamp of the tree with no word, and drawn unlike the CPU.

  It is now refused with the numbers, and the world can be drawn on the CPU or
  with fewer suns. A world with no lamp tree is unchanged.

- Changed: `noise.Fractal` and `noise.Fractals` give NaN for a point with a
  coordinate that is NaN or infinite, as `noise.Gradient` does. They gave
  zero. A caller that passed such a point and read zero as no noise now
  reads NaN.

- Changed: `noise.Fractals` panics when `into` is shorter than `seeds`. It
  wrote past the length of `into` when its capacity allowed.

- `noise.Gradient`, `noise.Fractal` and `noise.Fractals` are not exact to the
  last bit across machines: the compiler fuses multiplies and adds on arm64
  and not on amd64. The recorded bit tests for them run on arm64 only.

- Changed: `maths.Rotation`, `maths.Upright` and `maths.LookAtUp` give an
  orientation of no numbers for a vector too long for `Len` to measure, a
  part past about 1e154, as they do for one that is no number or infinite.
  They gave an orientation that was not a turn. `maths.View` already refused
  such a vector, and its error no longer calls a finite vector non-finite.

- Changed: `maths.Fresnel` gives NaN for an index of zero or less, an index
  that is no number, and an infinite index. It gave one at some cosines and
  NaN at others for an index of zero, and a number with no meaning for a
  negative index.

- Changed: where two runs of a row of a `contour` stand meet, the second is
  drawn from another number if its first bay is the colour of the last bay
  of the first and its culture says no two neighbours share a colour. The
  terraces each kept that rule within themselves and not across the joint,
  where it was broken one joint in as many as the palette has colours.

  `cities.Run`, which `TerraceRun` gives, now carries `First`, `Last` and
  `Differ`. A stand's runs may be drawn from other numbers than before, so
  its colours may change where a joint clashed; a stand with no clash, and
  every stand that is not a `contour`, is unchanged.

- Changed: a still that says no exposure is exposed by what its camera
  sees. It was exposed by the sky meter alone, a level grey card under the
  sun and the sky; at sunset a level card is lit by the sky alone, so a
  camera looking toward the low sun through haze printed white, and
  `futian-shore` showed a blown-out sky and haze.

  Once the still is staged, the picture meter draws a 48 pixel wide picture of
  the first frame, one ray a pixel, keeps no rows, and sets the print's
  exposure so the picture's log-average luminance prints at the grey card's
  0.18. The lights stay as the sky meter made them.

  A set or job that says an exposure is not metered. `futian-shore` prints at
  0.33 times its old exposure.

- Changed: a set's film `print` rows, knee, top and source, develop its
  picture on the staged path too. They were heard on the other path only,
  and a staged set was developed by the tone `hillside` chose. A film that
  says no print keeps that tone, and its exposure stays with the lamps.

- Changed: a scene of more than sixteen lamps that stand at a place and
  fall off by the inverse square picks its lamps from a tree built once a
  picture, on the CPU and on the GPU. Every step of a ray through haze
  priced every such lamp: `futian-shore` has 5,161, most of them lit
  windows, about 1.5 million lamp lights a pixel and three quarters of a
  CPU draw's time.

  A point on a surface now walks the tree and takes eight lamps; a step
  through a medium splits the tree, as the fix for specks in haze above says.
  The mean light is the same; the noise is not. A scene of sixteen lamps or
  fewer is drawn as before.

- Changed: the GPU draws what it refused. A sea with no edge, and the
  Beckmann highlight of a sea with `cox-munk` glint, which `hillside`
  refused to draw on the GPU and said so; flat air and its glow; a tube,
  as its own mesh, grown once a tube and stood where it is placed; and a
  clear sheet with vertex slopes as the tracer draws it. It now refuses a
  ground cover, and a posed mesh painted at its rest points, by name.

- Changed: a draw on the GPU holds less memory and sets up faster. The
  meshes' trees are grown on every processor before encoding; a slayer
  mesh's faces and its own tree are packed straight into the kernel's
  bytes; the device holds a stream's triangles once, not twice; the
  encode's freed memory is handed back when it is done, which gave back
  2.8 GiB on the nine-block `neon-street-nine`.

  A band's size is worked from its time, down to part of a row. The kernel
  walks only the beam lamps in a beam march, only the cone lamps in a clear
  single scatter, and skips a volume whose box a shadow ray misses; spheres
  and conifers stand under one box tree.

- Changed: wrinkles and procedural textures finer than a pixel fade to
  flat by the pixel's footprint, asphalt, paving, stucco, canvas and the
  rest, on the CPU and on the GPU, which had left them to grain.

- Changed: the manufactory's solar arrays are made by one maker, from
  boxes and tubes: the wings of Webb, Hubble, Mariner, Roman, SOHO and
  Spitzer are arrays with cells and covers, hinged or rolled, where they
  were slabs and crossed bars. Their counts of parts change. See
  `sets/arrays-webb.yaml`, `sets/arrays-hubble.yaml`,
  `sets/arrays-mariner.yaml` and `sets/arrays-close.yaml`.

- Changed: many Go packages export fewer names. Names that only a
  package's own code or tests used are unexported or gone, in
  `manufacture`, `manufacture/cities`, `thing`, `shape`, `mesh`, `gas`,
  `skyglow`, `titan`, `terrain`, `planet`, `mie`, `quasar`, `embers`,
  `texture`, `diskcache` and others, and many refusals are constants.

  A caller outside the repository that named one fails to build. Names a
  package readme teaches, or that the changelog called unfinished, were
  put back.

- Changed: while `SLAYER_SCROOGE=1` is set, a draw with a sea with no edge
  takes it as its mean plane past where a pixel is as wide as the sea is
  tall, on the CPU and on the GPU; a shadow ray asks whether it meets the
  sea and not where; a beam march refines inside each beam's cylinder and
  not the union of the boxes; a named building, and each thing and member
  of a stand, is made part by part at the rung its span in pixels asks.

  Also, a tower's gargoyles are made only as fine as the picture shows:
  under a pixel the wall stands for the mount, up to four pixels a plain
  block of its box, above that the gargoyle whole, and a tower out of
  view makes none. Unset, a draw makes everything, as before.

- Added: five mangrove kinds, `kandelia-obovata`, `aegiceras-corniculatum`,
  `avicennia-marina`, `bruguiera-gymnorhiza` and `sonneratia-apetala`,
  profiles in `manufacture/plant-profiles.yaml`. A profile may now carry a
  `roots` block, upright pencils or arching props that show above the
  ground; the mangroves do, and the other kinds are unchanged.

  The `above` and `below` of a stand already stood it in a band of heights, so
  a shore is a stand between a little over the sea and high water; see
  `sets/mangrove-shore.yaml` and `sets/mangrove-study.yaml`. The geometry
  reference rows for the new kinds are not yet recorded.

- Added to `maths/noise`: `Mix`, splitmix64's finaliser; `Unit`, the top 53
  bits of a hash as a number from zero up to one; `Golden`, the odd constant
  a word is stepped by before it is mixed; and `Bits3`, the whole 64 bit
  hash of a seed and three indices, which `Hash3` takes the top of. Packages
  that stirred a word themselves ask here.

- Added: rows of terraces on a steep slope. A stand of the habit
  `contour` with a `climb` lays rows along the ground's contours, one
  above the next with a lane between, each bay founded at the ground
  outside its door on a plinth to the lowest ground under it, doors
  downhill or uphill as the set says. Sets that do not use `climb` are
  unchanged. See `doc/sets.md` and `sets/terraces-on-a-steep-coast.yaml`.

- Added: scrooge, in `maths/strategies/scrooge`, and the switch
  `SLAYER_SCROOGE=1`, on trial. A set is a description, and a draw made
  all of it before the first ray, at any picture size; with the switch
  set, a draw makes no more of the set than its picture can show, and
  nothing finer than a pixel shows.

  It holds the node, the resolver, the cut and the pixel's footprint, and
  imports only `maths`. See `doc/scrooge.md`. `SLAYER_TRIAL_PLAN=1` leaves out
  the things and stand members the camera cannot see, to measure the plan
  against the same binary without it.

- Added: `maths/strategies`, with a box tree by the surface area
  heuristic laid out for a fixed stack, one light tree for the tracer and
  the GPU, cut for a point and walked from a node or by power, and the
  eye, moved here from `manufacture/sensor`. `mesh` lets a caller read a
  tree's boxes and its order, grown at the first ask. `maths` has
  `NewRay`, `NewBox` and `NewBand`.

- Added: `assess --plan`, which says what a picture needs of its set
  from its numbers. It places each thing, sizes each from its kind's
  extent and each stand from its designs and region, and says how many
  pixels each covers at the job's size and camera: build, average or
  drop. Nothing is made.

  `assess --refusals` says what the GPU path would refuse in a file's first
  frame, every refusal and not the first, grouped by reason. See
  `doc/plan-before-staging.md`.

- Added: environment switches. `SLAYER_CPUPROFILE` names a file for a CPU
  profile of the draw; `SLAYER_HEAPPROFILE` names a file for a heap
  profile taken at the heap's peak; `SLAYER_MEMORY_STAGES=1` writes
  process-memory observations as JSON lines to standard error;
  `SLAYER_LOW_RETENTION=1` pools each mesh as it is grown, which holds
  less memory and rebuilds the trees of an unchanged frame.

  See `doc/memory-stages-trial.md` and `doc/low-retention-trial.md`.

- Added: a still keeps its rows under the cache, picks up from them, and
  says its progress on standard error, as `door` does. A rig's instants
  keep no rows, since a row's key holds no instant. The help says which
  stills keep none and how a film's frame stops. `diskcache` removes one
  entry by its key.

- Added: the restir shortcut, `restir`, under `fastlight` or `vibes`:
  direct light from a crowd of lamps by reservoirs over a light tree,
  with noise, bias and a lag in time that the job records by name. It
  never changes a picture drawn with the shortcuts off.

  A set says a crowd in one `lamp-fields` block, a count of lamps scattered by
  a seed from one block; see `sets/restir-crowd-1k.yaml`, and the same at 10k
  and 100k. See `doc/restir.md`. A lamp may have a colour of its own, carried
  from a drawn lamp to the tracer.

- Added: a sea with no edge. A set's ocean that says no extent and no
  samples is the sea with no edge: wave bands summed at every point, drawn
  by both renderers, with a swell the set can say, and met by the ground
  where the set has one. `arid`, `oceantex` and `hillside` carry it; the
  packages `scene/ocean` and `scene/cove` are now in `arid`.

  A fourth band of short waves, bands read at eight samples a wave, peaked
  crests, short waves riding long ones, and a bound on each step by
  place. A set's draw says the sea asked, held and drawn. See
  `sets/waves-open-water.yaml`, `sets/waves-quay.yaml` and
  `sets/grazing-sea.yaml`.

- Added: surf. What the bottom does to a sea's waves as they come in:
  they shoal by group speed, turn toward the shallows, break in a share
  that gives a foam coverage laid on the highest crests, and run up the
  beach. A surfing sea's foam is laid over its water. The sea's line in a
  set says crests and breaking, and a sea with no edge over ground takes
  the surf.

- Added: ground by rule. A terrain's `made` key lays ground finer than a
  window's survey, with its seed, steepness, flutes and beds, as the
  camera sees it; a terrain `cover` colours the ground by height above
  the sea and slope, rock, grass and sand, each surface blended across a
  stated width.

  A stand may say how steep its ground may be; a window placed by latitude and
  longitude may be made too; a near window may lie inside a far one; a degree
  grid is read as a map of the earth. See `sets/honopu.yaml`,
  `sets/rarotonga.yaml` and `sets/portofino.yaml`, and `doc/sets.md`.

- Added: a set's sun worked from a date, a clock time and a place. A box
  may have a `heading`, from 0 through 360 degrees, so a quay can follow a
  shore that is not along east and west. A `channel` is a walled cut for
  still water in flat ground, and the habit `frontage` lays terraces,
  trees and boats along its line; see `sets/groningen.yaml`. A stand that
  floats says its least water.

- Added: the air in a set. A mist's particles and gas, a lid, a thinning,
  a cloud deck, a layer's reach and bent plumes; `Aerosol`, a flat layer
  of haze by Angstrom's law, 1.3 by default; flat air over no terrain and
  no globe, with the glow of a city's emitters added to the march and
  solved by `skyglow`; and a terrain layer that may reach past the
  terrain's edge.

  See `doc/atmosphere-layers.md`, `doc/skyglow.md`, `sets/haze-proof.yaml` and
  `sets/skyglow-clear.yaml`.

- Added: towers. Facades are drawn by detail level, each storey and its
  windows levelled separately: curtain wall, stone reveals, cast aggregate
  panels, rooms behind clear glass, a ground floor with plinth, lit lobby
  and shops, roofs with telescopes and billboards, and balconies. Six
  skins, lobed and elliptical plans, planted towers, and one generator
  from the seed at an irregularity; see `sets/tower-skins-lineup.yaml`.

  Fasteners, bolts down posts and anchor plates on bands, and gargoyles,
  creatures carved in granite or cast in cement-bound aggregate on a corbel or in a cornice row
  with exposed spouts; see `sets/gargoyle-tower-gothic.yaml`.

- Added: signs and shops. The kinds `sign-roof`, `sign-screen` and
  `sign-blade`, and a tower pin `signs`: true tube letters on standoffs,
  five makes of face, frames, cabinets and feeds, awnings, trades and wear,
  in Latin capitals or Simplified Chinese (`script` on a recipe, with the
  two Noto faces pinned on the shelf).

  The kinds `frontage-one` and `retail-block`, units as yaml data, and a
  podium of shops on each wall of a tower that fronts open ground. See
  `sets/signs-study-kinds.yaml` and `sets/retail-street.yaml`.
  `typography.Outlines` gives the rings of each letter's outline.

- Added: the `street` kind, a cambered road with dishes, kerbs, footways,
  paint and gratings, wet as a film a recipe says; lashings, cables across
  a street with lanterns, banners and bundles; weathering agents laid on
  any surface by rule, graffiti drawn as shapes in layers and a wet agent
  that damps walls low where a wet street splashes them.

  See `sets/wet-road-wet.yaml`, `sets/lashings-street-03.yaml` and
  `sets/graffiti-sheet.yaml`.

- Added: the `superblock` kind, a parcel built over plot by plot, planned
  at nought and grown over at one, with people, crowding and accretion
  said in the set; `neon-street.yaml`, one hundred and forty-four towers
  in a street, and `futian-shore.yaml`, a city on a shore with
  mangroves, boats, a village, a fan of beams and lasers. A laser is an
  object of the manufactory.

- Added: dwellings and boats. The kinds `yurt`, `winnebago` and
  `bivouac`; `village-house` and `village`, a recipe that says its
  parcel; `condominium`; `pier`; a `bridge` whose structure is buildings;
  a scavenged cluster built of whole kinds docked in orbit.

  The boats `sampan`, `fishing-boat` and `ferry`, each by seed with their
  lights and each also `-at-anchor`, with hull plating, bulwarks, deck gear
  and painted letters at the detail level.

  Buildings on a slope stand each on a plinth to the lowest ground under it.
  See `sets/yurt-study.yaml`, `sets/boats-by-day-sampans.yaml` and
  `sets/bridge-of-buildings.yaml`.

- Added: animals. `bioforms/skeleton`, a shared package of bones posed by
  turning joints, with bone forms, composed turns, aiming, skin weighed by
  nearness and a fin's web stretched between rays.

  Built on it: the walrus, the orca, the harbor seal and `hawaiian-monk-seal`,
  each with bones, a skin bound to them and poses, hauled out, at sea or
  swimming.

  One bird maker, a species a row of `manufacture/birds.yaml`, among them
  `white-tern`, `grey-heron`, `great-frigatebird` and
  `white-tailed-tropicbird`.

  One fish maker, a species a row of `manufacture/fish.yaml`, with
  `convict-tang`, `dusky-grouper`, `mediterranean-chromis`, `european-perch`
  and `flathead-grey-mullet`; and `giant-kelp` with a stream of air bubbles,
  and `kelp-forest`. See `sets/bioforms/` and `sets/kelp-forest.yaml`.

- Added: seven native plant kinds as profile rows, `pandanus-tectorius`,
  `scaevola-taccada`, `metrosideros-polymorpha`, `barringtonia-asiatica`,
  `quercus-ilex`, `erica-arborea` and `salix-alba`, each citing the page
  that calls it native, sown by height, slope and distance in
  `sets/honopu.yaml`, `sets/rarotonga.yaml`, `sets/portofino.yaml` and
  `sets/groningen.yaml`. See `sets/native-flora-study.yaml`.

- Added: spacecraft. Voyager 1 and 2 with their deployed assemblies, New
  Horizons, Cassini and Huygens, SOHO, Mariner 10, the deployed JIMO
  concept, the deployed Roman observatory with its fabric shade, weather
  satellites and the Probe far-Infrared Mission for Astrophysics; a nickel-aluminium
  bronze material with its optical estimates stated; and propeller trails
  that disperse with bounded meander and radial dilution.

  See `sets/voyager-1-hero.yaml`, `sets/roman-observatory.yaml` and
  `sets/prima-spacecraft.yaml`.

- Added: `ferruccio` has a Settings sheet, on command and comma and in the
  menu, and the flags `--renderer` and `--processors`, resolved from flag,
  environment, then file.

  `ferruccio look` prints the newest look at a set, or all of them, from the
  file `set.looks.txt` beside it; a Describe button and the D key write a
  look.

  `ferruccio check` says whether the working display would take each set. A
  failed render shows the child's last line first and keeps its output. `open`
  refuses without a cache, naming `--cache` and `SLAYER_CACHE`.

- Added: every maker says how big it is and whether an eye sees it, and
  `manufacture.RungsOf` says which complexities a kind makes without
  making one. The sea, a plume, a text, an ecosystem and an atmosphere
  layer are objects of the manufactory, each with its box.

- Removed: `flame.Sampled`, the roman candle of `embers`, and
  `cheeptune.Pairs`, which only tests called.

## v0.1.3 18 november

- Known: `grissom` is not built in this release. It reads weather
  through celestial-data's netCDF adapter, which celestial-data v0.0.4
  does not carry; `cmd/grissom` builds only with `-tags netcdf`, and
  that build fails until a celestial-data release does.

- Known: `TestVersionOneReadsAsItAlwaysDid` in `set` is disabled for
  this release. Seven set readings moved with the telescope names and
  the sets moved out of `doc/`, and are not yet re-recorded.

- Known: `TestNoOpticsShaderSourceMatchesBaselineWithSpectralNormals` in
  `gpu` is disabled for this release. The gravity fix changed the shader
  source, and its baseline is not yet re-recorded.

- Known: `TestNoCommitChangesTheHarnessAndWhatItJudges` in
  `burning-trousers/rules` is disabled for this release. Two commits of
  it change the harness and what it judges together. All three tests
  return in 0.1.4.

- Slayer requires celestial-data v0.0.4 and celestial v0.0.10, and its
  `go.mod` has no `replace`, so a clone no longer names a folder on
  one machine.

- Fixed: on the GPU, light from a volume inside a gravity field took the
  frequency shift to the fourth power, held to 50, while the CPU took its
  cube, unclipped. The GPU now takes the cube too, with no light for a
  shift that is not a finite positive number, and the two agree again.
  A world with no field draws as before.

- The example jobs are in `doc/examples/jobs/`: ten single-file jobs,
  from a smoke still to a film with music and a city at night, and
  `alfa/`, a submarine clip planned frame by frame. Each reads only files
  in the repository. Jobs that need data slayer does not ship, such as a
  terrain model or a star catalogue, are not among them yet.

- Sets name the three amateur telescopes they place by what they are:
  `36-inch Dobsonian`, `5-inch refractor` and `24-inch SCT`. Their kinds,
  `dobsonian-36`, `apo-refractor-5` and `sct-24`, are unchanged.

- Ferruccio builds against gogpu v0.54.1 with one patch, in
  `ferruccio/native/patches/`: on macOS the app can start in the
  background without taking focus. `ferruccio/scripts/patch-gogpu.sh`
  applies it to the released module before a build.

- The build configuration is `.game5/`, read by game5, in place of `.game`.

- A job's film may say `mode: wire`: the edges of every mesh face the
  picture's first rays meet, from the same rays, camera, time and things
  as the light picture, so the two lie one over the other.

  Edges are a pixel wide at any size; a surface with no polygons is a
  flat tint, a height field shows its sample cells, the sky and volumes
  are black, and nothing is lit. CPU only (`trace.Wire`); `renderer: gpu`
  is refused by name. A job that says no mode, or `mode: light`, keeps its
  key and its picture. See `job/README.md`.

- `film: {preset: half-portrait}` is 1080 by 960 pixels, 9:8: one half of
  a 1080 by 1920 portrait frame split top and bottom. It sets pixel
  size only; the gauge and the camera's framing stay the shot's. See
  `job/README.md` and `ninjafilm/doc/filming.md`.

- `slayer assess JOB --census PATH` writes the geometry a job stages
  for its first frame to PATH as JSON, drawing nothing: each placed
  thing's faces, a mesh group's instanced and stored faces and its
  instances, analytic shapes and volumes by kind with no faces, and a
  height field's grid.

  It ends with a receipt: the job's sha256 and key, its scene and camera,
  the set's sha256, the time, the camera as staged, the build and commit.

  The scene is opened by draw's own runner, so the counts
  are the ones draw traces; they are faces staged, not faces visible.
  New: `thing.Count`, `hillside.Session.Census`.

- Moonlake's visual metronome and its show package read the score's
  `meter`: a score in three draws three squares a bar, and its bars,
  cues and the lights' bar arithmetic count three. A score that names no
  meter is in four, as before, and its frames and cue lines are
  unchanged.

- `visualizer draw` films a tune's instruments for placing a part by ear
  and by eye.

  It writes raw rgb24 frames to standard output, for ffmpeg
  to put the song under, as the moonlake metronome does: the playhead as
  `BAR.BEAT.SIXTEENTH` counted from one, a square for each beat of the
  bar and a tick for each sixteenth, and a lane for each argument of the
  form `NAME=SCORE#ROLE`, its notes scrolling past a fixed line and
  glowing while they sound (a percussion lane has a row for each hit).

  `--fps`, `--width`, `--height` and `--seconds` (the score's length and
  two more when left out) are the flags.

  The scores are read with
  `cheeptune.ReadScore`; they must agree on tempo and meter, and bar one
  beat one is the start of the song. See `improv/visualizer`.

- The GPU's tree file, `trees.bolt`, is bounded and listed like every
  other cache. It had no cap and never shrank: its key holds the running
  program's hash, so every build that drew a scene kept the scene's trees
  again (about 588 MB for moonlake's) beside the last build's, and it
  reached 35 GB of a 40 GB cache. Each tree now has a recorded last use.

  At a run's end the run writes the use of the trees it took and, if the
  file is over 8 GiB, drops the least recently used until 6 GiB remain
  (never one used in the last ten minutes) and writes the file fresh under
  its own lock, renaming it over the old, which is what gives the disc
  back; a process that waited for the lock opens the new file.

  The trees of an older build have no recorded use and go first. `slayer
  cache` lists it as `trees (one file)`, and `slayer cache --clear trees`
  and `--clear` clear it as well as the `trees` folder, one kind kept two
  ways.

  Pictures do not change; a cache changes only speed.

  New package
  `treebolt`; see `doc/caches.md`.

- A scene of nine to sixteen lamps now lights every lamp at every point.

  The exact tracer picked among them past eight, so a nine-lamp scene
  (six street lamps, a sun, a flood and a flare) was sampled; a scene of
  eight or fewer, or of more than sixteen, is unchanged, and the Metal
  kernel does the same.

  The lamp store takes up to sixteen lamps where
  it took eight, and refuses more by name. A lamp with a direction that
  sends no light to a point is no longer asked about there, which changes
  no picture: the city wave went from 86.5 s to 0.455 s.

- The GPU is told less to do again. A film's retained drawer keeps its
  mesh trees and packed faces across frames by a sha256 of their bytes,
  where it kept only slayer's own meshes by pointer and rebuilt the rest
  every frame: the heard finale's 39,112 meshes cost about fifteen
  seconds a frame for nothing.

  A timed scene drawn again at the time it was
  last drawn keeps its generation, so a moved camera takes the
  camera-only path.

  Metal builds a hierarchy in one command, a level to an
  encoder, keeps every mesh structure and rebuilds only the nodes that
  changed, and reuses its vertex, scratch and instance buffers; and it
  holds a mesh that no node placed in the last two passes no longer, so a
  film whose meshes rebuild every frame stops holding one more structure a
  frame. No picture is meant to change.

- A band that the window server stops is drawn again.

  On Apple Silicon the
  system stops a GPU command that keeps the display from presenting
  (`MTLCommandBufferErrorDomain` code 1 over `IOGPUCommandQueueErrorDomain`
  code 14).

  Such a stop is now known by those codes, and its band is sent
  again half as tall after 100 ms, up to eight stops, and then fails
  naming its rows.

  Each band's receipt says the time since the machine's
  last input and whether the display sleeps.

  A drawing that stops early
  waits out the bands in flight.

  `SLAYER_BAND_TIMES` adds each band's
  time on the device and, on a failure, its encoders' states;
  `SLAYER_BANDS` fixes the band heights; `SLAYER_WORK_COUNTS` counts
  twelve kinds of work in each sample, in place of its light, and
  `SLAYER_ONLY` draws a window of the picture at its place in the whole,
  for finding what holds the device.

  All are off unless set, and a picture does not depend on its bands,
  which a test shows bit for bit.

- Contract change, an environment variable: `SLAYER_TREE_CACHE` is gone.

  The GPU's trees are kept in the cache home, `SLAYER_CACHE`, always, in
  `trees.bolt` beside the `trees` folder, and `SLAYER_TREE_STORE` only
  picks the form. A run that needs the trees and has no `SLAYER_CACHE`
  refuses by name, where it used to grow a cache of its own without a
  word. Help prints with `SLAYER_CACHE` unset. The trees line is
  said only when the cache took or grew a tree.

- `sources fetch` shows a live two-line status on a terminal, with a
  spinner, the bytes that have come and how many sources are done, redrawn
  in place; where output is not a terminal it writes one line a source, as
  before. It names the first source before the first draw.

- `azazel/pages` keeps what the operator sees of a render: the render folder's
  page, as `frames-index.sh` writes it, never over a page made by hand
  (set aside once, as `index-before-azazel.html`); the film so far,
  `partial.mp4`, with its music, at the rate the render's files say;
  `latest.html` and the two indexes, as `latest.sh` and `indexes.sh`
  write them; and Barkeep's line. Every write is whole, by a rename.

  A job request may say `pictures`, the folder's count when the render is
  done, for Barkeep's total. `azazel publish` publishes one folder once,
  for the operator. `azazel pages --serve` is the queue's one coordinator,
  reading the ledger as `status` does; the operator starts it for now.

- `manufacture.MaturityReport` counts, for every kind, its parts, its
  separate constructed pieces, its mesh faces, the details it can be made
  at, its size, and the named numbers it reads, measured and picked apart.
  Pieces do not change with tessellation. `catalogue maturity` prints the
  table (`game run maturity`). It counts and does not judge; see
  `doc/model/spacecraft/object-maturity.md`.

- `research.Observe` lets a caller watch which measured numbers are read.

- `simulation/waves` keeps a mode's contribution when its drift or
  acceleration coefficient, or its phase, is too small to hold by itself
  and the spectrum it multiplies is large. Four results that were nought
  or five parts in a thousand million out are now right to rounding. The
  Metal path and its float32 range are unchanged.

- The print has one definition, in `ninjafilm/colour`. `render/colour`
  held a copy of its tone, bloom, encoding, false colour, mask and grain,
  and `ninjafilm/colour` held another with the old cornered shoulder;
  `render/colour` now keeps its names and hands each picture to
  `ninjafilm/colour`, and its pictures are the same to the bit.

  `ninjafilm/colour`'s `Tone.Scale` is the shoulder's solved scale. The
  Metal developer in `improv/moonlake/omnipositor/gpudevelop` restated
  the old shoulder with a denominator of its own; it now takes that
  scale and the bloom's weights from the print, and a draw-tagged test
  holds its bytes to the CPU's within a bound derived from float32.

  Films through a stock change where the screen's shoulder rolled light
  off, as the plain prints did when the corner went.

- The print's shoulder no longer turns a corner at its knee. Above the
  knee it was knee + room ln(1 + (y - knee)/room) / ln(1 + (top -
  knee)/room), whose slope there is about 0.17 at a top of a hundred
  where the light below has a slope of one: a smooth gradient that
  crossed the knee showed a contour, the seam across Venus's sky.

  It is now knee + a ln(1 + (y - knee)/a), the scale a solved once a
  picture by bisection over the floats so the top still lands on white.
  Below the knee nothing changes; the hue is kept and a saturated colour
  bleaches as before. Every picture with light above a knee changes.

  The computed sky no longer turns with azimuth at the zenith. Inside
  the centre of the top and bottom view bins, 14.4 degrees from the pole
  on Earth's bins, the reading is drawn toward the bin's mean round the
  azimuths, by (1 - s)^2 (1 + s), s the look's sine over the centre's.
  A ring 0.9 degrees from Earth's noon zenith swung by 76% of its light
  and now swings by 5%; the light the air scatters once there swings 6%.

  Earth's noon sky was checked against an exact sum of the light its
  shells scatter once, with a bound past it: the solver's top bin at 550
  nm is 1.21 times the light scattered once, inside the bound of 1.25.
  The zenith over a level grey card is 0.35 to 0.46 of it by the sum;
  the field's 0.45 is the air's.

- The computed sky and sun are no longer purple. `airlight` handed each
  of its 21 wavelengths to moonlight's `Picture` as one line, and the
  picture weighs a line by the observer's mean over a 24-an-octave bin
  that is narrower than the 20 nm the line stands for and not centred on
  it: light of even power came out x 0.341 y 0.323, not a third each.

  Each wavelength's power is now laid evenly over its own band, and the
  same light is white. Earth's zenith moves from x 0.262 y 0.256, below
  the black-body locus, to x 0.258 y 0.265, above it. Sets with no air
  draw as before.

- A set may name Earth's air, `air: earth`: `airs.Earth` walked at
  4,000,000 photons a wavelength, on finer bins than Venus's, 32 of the
  view's cosine and 16 of azimuth, since Earth's clear sky changes
  fastest near the horizon and about the sun. `sets/kilauea-iki-noon.yaml`
  is the first set under it.

  The computed sky is read as a cubic through the bins' centres, by
  Steffen's slopes, so its slope runs on unbroken across each centre.
  Read linearly, the bins' noise made a crease at a centre that showed as
  a curved seam across Venus's sky. The sky above the horizon and the
  light from below are read apart, each held to the horizon.

  The sun's spectrum is read from the shelf, pinned in `sources.yaml` as
  `tsis1-hsrs-p1nm`; `airlight/sun.csv`, of the entry below, is gone.
  `airlight.Named` takes the sun, and `airlight.NewPlan` takes a
  `Known`, which now holds the air's bins.

  Refused, each saying why: an air with a planet in the sky, whose light
  the computed sky does not hold; and `-sky black` under an air, whose
  sky is its air's.

- A terrain set lit by the sun may name an air, `scene: {air: venus}`,
  and its sky, its sun and its exposure are then the air's, computed:
  no painted gradient, no fill lamp. Sets that name no air draw as
  before.

  Package `airlight` walks the air with `skylight` at 21 wavelengths
  from 380 to 780 nm, from the set's ground, and reads it through the
  CIE observer by moonlight's route. `NewSky` is the sky, `Sun` the one
  distant lamp, `Meter` the exposure an incident meter gives.

  The meter's exposure is used where neither the job nor the film says
  one. The fields are kept in the `air-fields` disc cache, keyed by the
  air's columns and sun at every wavelength and the walk's settings.
  The first run of an air and a ground walks for minutes.

  The run says the air, the wavelengths, the photons, the time or the
  cache, and the exposure. An unknown air is refused naming the known
  ones; so are an air under a light other than the sun and a tinted
  sun under an air.

  `sets/venera-13-plain.yaml` names Venus's air and gains a camera,
  `sunward`, with the sky in the frame. The sun's spectrum is kept in
  `airlight/sun.csv`, the TSIS-1 spectrum averaged to whole nanometres,
  since it is not on the shelf a render reads.

- `skylight` is new: light in a planet's air at one wavelength, worked
  out by following photons through spherical shells with as many
  scatterings as the air asks. Nothing uses it yet.

  `Solve` takes a `Column` of `Shell`s and a `Grid` of kept heights and
  bins. It gives a `Field` of radiance by height, sun zenith, view
  cosine and azimuth, with the direct sun's `Transmittance` and the
  counts behind each bin, and a `Budget` of where the light went.

  Its checks: the budget balances, no air gives no sky, a thin layer
  gives single scattering, and slabs agree with a separate plane walk.

- `mie` is the scattering of light by a homogeneous sphere, after Bohren
  and Huffman. `Sphere` gives the extinction and scattering efficiencies
  and the asymmetry parameter for a size parameter and a complex index.
  It refuses a size under 1e-4 or over 20,000, and an index with gain,
  no real part, or equal to one.

- `mie.Population` is a log-normal distribution of radii. Its `Average`
  gives, at a wavelength, the mean extinction cross section, the
  single-scattering albedo, the asymmetry (weighted by scattering) and
  the mean geometric cross section of a particle, by a fixed sum of 257
  radii out to four standard deviations of the log radius.

- `airs` is a planet's air as the solver of light in air takes it.
  `airs.Venus(nanometres)` gives the shells from the ground to 90 km,
  each with the gas's Rayleigh scattering and absorption and the
  particles' extinction, albedo and asymmetry, all a metre, and the
  ground's albedo. Its numbers are in `venus.yaml`, each noted as read,
  with where, or picked, with its range.

- Venus's cloud and hazes are Titov and others 2018's Table 1 modes,
  scattered by `mie` and scaled to a depth picked at 630 nm. The gas is
  carbon dioxide and nitrogen: Rayleigh cross sections from
  Bideau-Mehu's index and the King factor in celestial's research data,
  with celestial's dry air in nitrogen's place. The ultraviolet and blue
  absorbers Tomasko describes are in the data at nought, to be fitted.

- `airs.ReadSun` reads the TSIS-1 spectrum, and `Sun.AtVenus` gives a
  band of it at Venus's mean distance, in watts a square metre a
  nanometre.

- `airs.Earth(nanometres)` is Earth's air beside Venus's, from 300 to
  1000 nm, as data and not paint: celestial's standard atmosphere and
  Rayleigh cross section, the Nimbus-7 TOMS ozone profile at 300 Dobson
  units with Serdyuchenko and others' cross sections, and a clear day's
  aerosol. Each number in `earth.yaml` is noted as read or picked.
  `Column` gains `AbsorptionDepth`.

- A set's `world` may hold an `ocean`: one finite, still sample of sea,
  drawn as a height field with a clear interface.

  It names a world
  material that has a `clear` block, a `middle` (east, north, up), a
  square `extent`, `samples` a side (2 to 1024), the sea (`wind`,
  `fetch`, `depth`, `toward`), a `seed`, a `time` and a `source`; none
  has a default, and the reader refuses one that is missing.

  The run
  reports the spectrum model's significant height and peak period once
  per scene, labelled as the model's estimate and not a measurement.

  `shading-normal: bilinear-vertex-slopes` or `spectral-slopes` smooths
  the sheet's normals; `glint` (`artistic` with a `roughness`, or
  `cox-munk`, derived from the wind) shades the sun's highlight below one
  cell; `motion: scene-clock` (version 2 sets) draws each frame of a film
  with the sea at that frame's time. `cox-munk` is CPU only and `renderer:
  gpu` refuses it by name.

  A camera inside the sea must still name its
  medium.

  Nothing here is a shore, a choppy displacement or a coastal
  coefficient. See `doc/sets.md` and `doc/model/ocean/water-ocean-design.md`.

- Water that takes light out as it goes: a material's `clear` block may say
  `extinction-per-metre: [red, green, blue]`, the Beer-Lambert loss in
  inverse metres over each path through the water, which needs a `source`
  string.

  A camera that stands in a clear material says so with
  `initial-media: [NAME]`, the ordered stack it starts in; slayer does
  not infer it from where the camera is. At most 16 media may be named.

  Both are read on the CPU and on Metal for a fixed camera; a moving job
  camera, a composite pass and the gravity kernel refuse them.

  A material
  that says nothing draws as before.

  No water coefficients are supplied:
  the values are the set's, and it says whether they are measured or
  picked. See `doc/sets.md`.

- A `clear` block may also say `scatter: {coefficient-per-metre, phase-g,
  steps, max-distance}`, single scattering in the same water.

  The
  coefficient may not exceed the extinction in any channel; the rest is
  absorption.

  With `world.ocean.in-scatter: spot-lamps`, the spots below
  the water's surface and pointing down light the water the camera sees
  through; flood and other lights do not, and the lamp's light is not
  bent at the surface. Both CPU and Metal draw it, for a fixed camera
  and a closed shutter. See `doc/model/ocean/ocean-spot-scattering.md`.

- Sun and moon in the water.

  `world.ocean.direct-sun: mean-plane` (CPU
  only; `renderer: gpu` is refused) lights surfaces under the sea by the
  sun refracted through the flat mean surface, with Fresnel loss and the
  water's extinction over the path to the sampled wave.

  It needs `light:
  sun`, one named extinction-only ocean and no other directed lamp,
  volume or haze. `direct-moon: mean-plane` does the same for `light:
  moon`, on the CPU and, for calm water, on Metal. A set may not say
  both.

  The run's receipt says `direct-sun=mean-plane`. The waves' own
  normals, focusing and caustics are in neither. See
  `doc/model/ocean/ocean-mean-plane-direct-sun.md` and
  `doc/model/ocean/ocean-direct-moon.md`.

- A scene with no ground may stand under Earth's air: `air: earth` with
  `groundless-air: {coordinate-origin: earth-mean-radius,
  reference-altitude, boundary: earth-standard-land}`.

  The sky and the
  sun are the air's, computed, at that one height over the Earth's mean
  radius; a full moon is `light: moon` with a `moon` azimuth and
  altitude.

  Every manufactured thing then needs an explicit `position`
  (east, north, up in metres; new for set things, and refused beside the
  old `east`, `north` and `height`), and `world.unit` must be 1.

  The
  boundary is the air model's fixed 0.15 land albedo and continental
  aerosol, not an offshore measurement. See `doc/model/sky/groundless-earth-air.md`.

- A sea that goes on: `world.ocean.flat-mean` takes `mean-level`,
  `collar-width` and `extends-to-infinity: true`, and past a smooth collar
  the sea is an infinite flat plane at the mean level, solved exactly
  where it is a plane. It does not add distant waves.

  It is CPU only;
  Metal draws it only where every wave sample is the mean, which it
  lowers to a plane, and refuses displaced water.

  Three opt-ins need it
  and are refused without: `interface-events` (1 to 16 reflections and
  refractions followed at the sea's surface, so a ray one wave reflects
  can leave through another; CPU only; the default is the old one
  mirror), and `diffuse-sky-samples` and `clear-cloud-sky-samples` (1 to
  256 sky directions refracted into the water).

  `shading-normal` cannot
  be said beside `flat-mean`. See `doc/model/ocean/ocean-interface-events.md`.

- A wake on the sea: `world.ocean.surface-wake` (`origin`, `heading`,
  `speed`, `amplitude`, `half-width`, `length`, `wavelength`,
  `add-to-spectral-shading`) raises a tapered train of troughs and ridges
  behind an authored point, in the same height field slayer intersects.

  It is a shape, not a fluid solve; the craft's own motion must be
  authored to match, and slayer does not bind them.

  Under
  `shading-normal: spectral-slopes` it must say `add-to-spectral-shading:
  true`, and refuses it otherwise. `foam` (`coverage`, `band`,
  `reflectance`, `satin`, optionally `pattern-wavelength` and
  `width-scale`) mixes an opaque, rough white into the wake's surface by
  a noise mask; CPU and Metal draw it.

  A textured, emissive or shining
  surface refuses foam, as do the mean-plane lights. See
  `doc/model/ocean/ocean-surface-wake.md` and
  `doc/model/ocean/ocean-wake-foam.md`.

- Clouds of fine bubbles in water, as scattering and not as spheres.

  A set's `fizzes` or `vapor-cavities` entry may say `clear-water: true`,
  which wraps it in a `ClearCloud` and lets the water's extinction and
  single scattering act between samples of the cloud's own density;
  `phase-g` (above -1 and below 1; 0 is isotropic) gives the cloud its
  own Henyey-Greenstein scattering where it would otherwise follow the
  water's (whose 0 is Rayleigh), and needs `clear-water`.

  A `fizzes`
  entry takes an `axis` to point its column along a slipstream; nothing
  said keeps it upright.

  `vapor-cavities` (`blades` 1 to 16, `rpm`,
  `slipstream-mps`, `tip-radius`, `core-radius-m`, `length-m`,
  `density-per-m`, the `fragment-*` breakup, and `visual-onset: true`)
  draws a helical vapour core from each blade tip, locked to the screw;
  its pressure keys shape the picture and predict no onset.

  CPU draws all of it; Metal draws it for the calm-water moonlit route. New:
  `medium.NewClearCloud`, `NewClearCloudWithHenyeyGreenstein` and
  `NewPropellerCavitation`; `manufacture.NewCavitationCloud`.
  `game run cavitation-cloud` and `cavitation-field` write the YAML.

  See `doc/model/boat/alfa-cavitation-cloud.md`,
  `doc/model/boat/alfa-propeller-cavitation.md`,
  `doc/model/ocean/residual-bubble-population.md` and
  `doc/model/sky/clear-cloud-phase.md`.

- `world.ocean.clear-cloud-water-step-mode` is `per-gap`, the default, or
  `ray-spacing`. The default repeats the water's whole scatter budget in
  every gap between cloud samples; `ray-spacing` spreads it by distance
  along the ray. It is a different quadrature that trades quality for
  time, not the same picture.

- A hidden cloud no longer stops the GPU drawing the sea. A world whose
  only volumes are hidden clear-water clouds was refused as a mixed cloud
  and water draw; it now draws as the sea, named medium and all, and the
  refusal is kept for a cloud that is visible.

- Metal draws the moonlit sea under the Alfa: finite, flat water or a
  calm infinite plane, the tagged moon through it, and a native
  propeller or Fizz cloud under it, front to back, with no density grid
  and no particle geometry.

  Waves, sky samples, clouds that cross the
  surface and arbitrary cloud fields are refused by name, not drawn
  wrongly; so are Fizz controls too small for float32 to hold.

  `game run
  check-gpu-water-moon`, `check-gpu-water-propeller` and
  `check-gpu-calm-infinite` run the contracts, each with a `-metal` twin
  that uses the device. See `doc/design/gpu-water-moon.md` and
  `doc/design/gpu-calm-infinite.md`.

- In a gravitational field the CPU tracer shifts an emitting volume's
  light by the cube of the total gravitational and Doppler frequency
  shift, since specific intensity over frequency cubed is invariant
  (Noble and others, ApJ 692, 2009). It was the fourth power held to
  50. A hot pixel is no longer clipped, and a ray whose shift is not a
  positive number gives no light, where a bad geodesic could spread a
  NaN. A picture drawn through a field with a moving emitter, a jet
  among them, changes.

- `part-spin` turns one material group of a placed thing in a space
  set: `material` (the exact name; none matching is an error), `pivot-metres`
  and `axis` (the factory's own x, y, z, with y up), `rpm` (signed, to a
  million) and `phase-radians`. It moves the group's shared geometry by the
  thing's motion on CPU and GPU, and makes no new mesh.

  A YAML anchor on
  `rpm` can give a cavity field the same speed; a cavity never turns a
  blade by being there. A ground set refuses it. See `doc/model/spacecraft/part-spin.md`.

- `titan` refuses a place only when the map lacks a height beside it. A
  measured corner the map does not know is carried down the walk as
  unknown, and refuses when its height is used: as an end of an edge a
  corner is made on, or a corner of the last triangle. Gaps in the map
  far from the place, as Magellan's are, no longer refuse it.

- A set's `terrain` may be placed by `lat` and `lon` on a map of a sphere,
  with `detail: {seed}` to ask for ground finer than the map, made by
  `titan`. `titan.NewSphereMap` is the map as titan's `Provider`,
  `terrain.BuildWindow` makes a window from heights worked out by the
  caller, and hillside's run says how much of the ground was made.

  A window placed by `west` and `north` reads as before; giving both is
  refused. `sets/venera-13-plain.yaml` stands the lander at Venera 13's
  landing place. The disc cache for ground on a sphere is keyed by the
  place, the window, the seed and whether detail is asked.

- `terrain` reads signed 16-bit samples and one projection, equirectangular
  on a sphere, from a file's own GeoKeys. It adds `EquirectangularSphere`,
  `EquirectangularElevation` (bilinear by longitude and latitude, absent
  beside no-data) and `GroundSpacing`, for the USGS Magellan Venus topography
  in `sources.yaml`. `doc/terrain-streaming.md` says what is still not read.

- The Hubble and Spitzer tubes are shaded as the round tubes they are.
  Each was 96 flat polished strips, and each strip mirrored the world at
  its own angle, 7.5 degrees from the next: a shadow's edge seen in the
  inner wall broke into a black sawtooth, one tooth a strip.

  The tube's faces are unchanged; its corners carry the round wall's normals
  (`roundProfile` in `manufacture`). Their primary mirrors carry the
  paraboloid's (`roundDish`), and no longer mirror in rings. Other turned
  parts and dishes stay flat.

- A mirror on a smooth face keeps its mirrored ray above the face. Where
  the eye grazed it, the ray turned about the smooth normal could point
  into the face and meet it at once; it is now turned back about the
  face's own plane, on the CPU (`trace`) and in the kernel alike.

- `materials/specimen` accounts for identified solid masses and densities,
  porosity and partial pore saturation in SI units. It derives specimen
  volumes and wet/dry density without assigning appearance. Numeric refusals
  name the failing input or calculation; generated expectations derive from
  inputs independently. See `doc/model/material/specimens.md` for scope and numerical limits.

- Contract change, the dependency: Slayer requires celestial v0.0.9 as
  released, and `go.mod` replaces nothing. The Metal geodesic shader is
  Slayer's own, `metal.GeodesicLibrary`, with the two march numbers it
  needs beside it. celestial is not changed.

- With celestial v0.0.9 the extreme ultraviolet ends at 121 nm where it
  ended at 120, so `scene/thing`'s `Range` answers extreme ultraviolet for
  a band at 120 nm. Ultraviolet is 100 to 400 nm as before.

- Known: `TestRangeEdgesAndOverlaps` in `scene/thing` is disabled for this
  release. Its row at 120 nm was written for the earlier limit.

- Tests run in four tiers: hot path, non draw, draw, and all tests.
  `game check` and `go test ./...` run the non draw tier and open no GPU
  device. `game run test-draw` runs the draw tier one package at a time.

- The film compositor is in the tree, under `improv/moonlake/omnipositor`,
  with the packages it is built on (`lights`, `cues`, `ocean`, `mist`,
  `matte`, `develop`) and azazel's budget and process work. `DEBT.md` says
  what it owes, the light show told twice among them.

- One placed Kerr field renders on Metal through `gpu.Sampled`.
  `gpu/GRAVITY.md` says what it refuses.

- The Larson's dome is set into its deck, not standing on it.

- Contract change, names in a scene: three cameras of `improv/cloudsea`
  lost a prefix and are `close`, `overhead` and `south east overlook`.

- The plans and jobs of `improv/searching` and `improv/magnetar` name
  their sound, score and outputs with no machine path. A plan's song and
  score are read from beside it; a job's outputs go under a renders home
  when one is set, and beside the job when not.

- Every function, method and type has a comment above it, and notes of
  who asked for a thing and who decided it are taken out of code and docs.

- The full Glass Hour editorial draft runs at 320 pixels and four fps,
  with marked missing shots. Its final flow scene holds through the music
  release instead of returning to the earlier observatory coda.

- Short searching previews retain only their excerpt's audio. An optional
  `--defer-movie` mode writes PNGs, releases the scene, then encodes them;
  its receipt separates encoding time from drawing and PNG output.

- Hubble and Spitzer gain service hardware and housing details; Webb gains
  a braced rear structure. Authored proportions remain separate from
  retained physical dimensions. Small studio studies expose current limits.

- The heard. flow study supports an eased logarithmic camera retreat.
  A music preparation verb binds a Cheeptune composition and voicing to
  exact sample duration, source hashes and a browser-readable beat grid.
  Tempo changes and silent bars retain their positions.

- Catalogue plans can place a camera inside an intact observatory, with
  checked procedural skies, thin air and paired beam studies. Matched
  on/off recipes cover both Kecks, Subaru, Rubin and ELT. Sourced Maunakea
  layout studies place the campus and downslope VLBA on retained terrain.

- Rubin's photographic model now has a narrower vented enclosure, sloping
  service tiers and a triangulated optical frame. The camera sits between
  the mirrors; M2 has an intact convex face. Dimensions beyond the retained
  mirror diameters remain authored, and the model is still static.

- Keck's instrument gains an angular braced frame and a secondary cage.
  A curved-envelope regression catches the upper ring piercing the dome,
  which the rectangular bounds check missed. Catalogue night studies use
  checked local light sources to illuminate reflective mirror surfaces.

- The Project 705 Alfa is a kind, `alfa`, and `alfa-hero`, the same boat
  in a near-black paint where `alfa` is bare titanium.

  It is made from
  slayer's own lofts and turned parts, with no imported mesh: a hull, a
  sail with its rescue sphere, bow planes, a cruciform stern, a five-blade
  main screw and two two-blade screws on pods. Length and beam are cited;
  the shape and every other size are authored from photographs, and
  `manufacture/alfa.yaml` says which is which.

  `quick` is the default;
  `complexity: demo` adds four antenna rods, two sail covers and a scoop
  plate. See `doc/model/boat/alfa-model.md`. The sets `sets/alfa-san-onofre.yaml`
  and its `-deck-on` and `-deck-off` pair stand it on a sea under
  Earth's air.

- The Pratt and Whitney J58 and its test stand are kinds, `j58` and
  `j58-test-stand`.

  The engine has its cases, compressor face, six bypass
  tubes, burner, turbine, afterburner with two flame holders, and a
  variable nozzle of sixteen flaps; four mount lugs, two a side.

  The stand is a cradle on flexures over a base pad, with a pin into
  each lug, a load cell and thrust post, and a bellmouth on two legs, and
  places an engine by its lugs. The engine's largest radius is read and
  the rest picked; no source for a stand was found, so every size of it
  is picked (`j58-stand.yaml`).

  Eight sources for the A-12, the J58 and
  Project 705 are pinned in `sources.yaml` with their bytes on the shelf.

- The Venera lander is a kind, `venera-lander`, remodelled from the
  lander's photographs: the sphere with its band and two camera windows,
  the dished drag plate with its lip, collar and twelve stays, the tri-leg
  struts, the ring and its teeth, the parachute can with its aerial
  wound round it, and the spring arm lying flat on the ground with the
  lens caps and colour chart. Every part is matte grey paint, not metal.

  Its bolts, ring holes, legs, stays and pipes are shared mesh groups, so
  `demo` constructs: it drew 171,876 faces and was refused over the
  100,000 limit, and now stores 63,852 and draws all of them.

  `slab` and `chip` are new kinds, plates and grains of dark basalt that
  break along upright joints and lie packed in layers by the lander, with
  no dust on them for now; a plate has no face without area.

  A terrain
  may say `reflectance: [red, green, blue]`, the share of light the soil
  gives back, and `detail: {seed, relief: {slope, longest}}` asks `titan`
  for ground below the map at least that steep, up to that many metres
  an edge. `sets/venera-13-plain.yaml` uses all of them and gains cameras
  `across` and `above`.

  `sets/venera-lander-on-basalt.yaml`
  stands the lander on a Hawaiian lava lake, as a test of the kind.

- City buildings are kinds: `city-rowhouse`, `city-apartment` and
  `city-tower`, seeded for their size, storeys and materials, and the
  recipes `city-grid-10000`, `city-clustered-10000`,
  `city-clustered-green-10000` and `city-clustered-night-10000`.

  `city-grid-10000` is a 3.2 km square of 10,000 lots with cross alleys,
  setbacks and raised roundabout islands.

  Disjoint surfaces are baked
  into material meshes of at most 60,000 faces. `hull` and `quick` are
  the two levels; `demo` adds a street level of shared facade strips,
  with recessed openings, sills, mullions, lintels on rowhouses, and an
  entrance with a canopy.

  A recipe may say `batch-placement: nested` to choose the older transform
  path, which changes allocation and not the picture. `game run
  check-city` checks it. New: `manufacture.City`, `PlanCity` and
  `DefaultCityGrid`. See `doc/model/city/city-buildings.md`.

- Five kilometre-scale kinds: `macro-terraced-arcology`,
  `macro-twisted-spires`, `macro-inhabited-bridge`,
  `landform-mountain-massif` and `landform-caldera-volcano`.

  Their sizes
  and looks are authored, and none changes a shot that does not name it.

  `world.griffith-basin` puts the Griffith ridge and its Los Angeles
  basin, made by the shared `scene/city` package, into a set, with `at`,
  `heading`, `scale`, `relief-scale`, `city-forward`, `ridge-forward`,
  `city-detail`, `terrain-samples`, `city-light-scale` and
  `city-light-footprint`. See `doc/model/terrain/macrostructures.md` and
  `doc/griffith-basin.md`.

- The catalogue's card for Webb looks from the sun's side. Webb is staged
  with its measured sun 135 degrees from the mirror's line of sight, on
  the shield's side, and the camera looked at the mirror's side, which the
  shield keeps in shadow: with nothing else in space to light it, the
  card drew black.

  The camera now turns 180 degrees and looks up from 30
  below at the bus, the panel and the shield's sunlit underside. The
  sun's direction is unchanged.

  The catalogue menu also lists `slab`
  and `chip`, which it refused to run without.

- A narrower guide beam. Ground scenes in `improv/searching` draw the
  guide-star beam 30 cm across, the nominal width published for the ESO
  4LGSF (`eso-4lgsf` in `sources.yaml`), where it was 76 cm, and the
  peak is rescaled so the beam carries the light it did.

  The beam's
  scattering is drawn as a second pass at full output resolution and
  added in linear light before exposure, bloom and tone, with its
  geometry and extinction as before. Surface beam lighting stays in the
  first pass. See `improv/searching/README.md`.

- The heard. progress watcher reports completed PNGs, bytes, recent pace
  and a provisional ETA without restarting a render. An atomic status file
  feeds the Barkeep side column; a separate adapter can send meter messages
  and render-state signals through Carrie's Barkeep API.
  A busy message queue is left alone; incomplete frames are not counted.

- The heard. sequence overlaps GPU drawing with the previous frame's CPU
  development, PNG writing and movie submission. Work is bounded to two
  frames, output stays ordered, and errors join the output worker before
  cleanup. A serial control and stage timings support matched comparisons.

- The heard. preview can combine checked named-scene cuts, a pinned Gaia
  display sample and its authored flow study. Missing shots have explicit
  slates. A synchronized making-of page uses the same movie and frozen beat
  grid; changed recipes or scores are refused before it is published.

- heard. has an opt-in YAML flow study: explicit 3D paths, beat-driven
  travelling light, a local fold, fixed landmarks and an answering pulse.
  The searching preview accepts up to 1280 by 720. The study's geometry
  is authored, not a measured Laniakea reconstruction or a plasma model.

- Welcoming GitHub landing page, contributing and practical testing guides,
  mathematical-model examples for the Larson and trees, and an Azazel guide.

- Local bootstrap with read-only prerequisite inspection, isolated Game
  configuration, module/source preparation and a Game build.

- New beginner and build guides, including Game's purpose and setup,
  with small runnable picture and soundtrack-film jobs.

- Expanded renderer, light, modes, optimization and music documentation,
  covering retained resources, section reuse, native traversal, field and
  light grids, streaming, compositing, gravity and render admission.

- `doc/optimizations.md` has a section for a film that has to look right,
  arrive quickly and go on YouTube, "So you want to produce content for
  YouTube", which calls that path gonzo mode. It is not a flag of its own:
  a job asks for it with `renderer: gpu`, `vibes: on` and a short, low-ray
  draft first, and with `vibes: off` nothing in it changes a pixel.

  It
  lists what gonzo mode uses today (native Metal traversal, `lamp-store`
  and `sky-looks`, section reuse), says that reservoir resampling for
  many lights and rasterized first hits are not built, and says to caption
  such frames as rendered and not as measured. Slayer uploads nothing.

- A visual guide to slayer, `doc/visualguide/README.md`, with its pictures
  and film, linked from the README. `game run visualguide-pdf` sets it as
  a Letter-size PDF, `out/visualguide.pdf`, with pandoc and Prince.

- The guide's tools. `catalogue resources [KIND...]` builds each model at
  every detail it offers, seed 1, and writes a JSON line for each without
  drawing; a failed row stays an error row and the exit fails.

  `game run scene-complexity -- report JOB.yaml` counts a job's first
  frame without drawing (`--frames first,last,12` or `--all`).

  `game run workload-preflight -- report` sets a recorded memory peak
  beside the host's capacity and says so when it has no evidence; it
  advises, never admits and never changes a job. See
  `doc/model-resources.md` and `doc/render-optimization-controls.md`.

- Optional metrics and profiles, off unless asked. `SLAYER_METRICS_ADDR`
  serves Prometheus text on `/metrics`, and `SLAYER_PPROF_ADDR` Go profiles
  on loopback, from `slayer`, `azazel work --serve` and `grissom`, one
  address a process; a listener that cannot start is
  reported and the work goes on.

  Azazel does not pass its addresses to
  its renderers; a job's `environment` may.

  `SLAYER_OBSERVE_FRAMES: "on"` in
  a queue request's `environment` writes `SEQUENCE.ATTEMPT.frames.jsonl`
  beside the queue logs: each frame's index, scene time, kept or drawn
  and stage times, best effort, in at most 64 MiB, and a receipt with no
  terminal line is incomplete. The endpoint has no authentication; bind
  it to loopback. See `doc/observability.md` and `doc/azazel.md`.

- `grissom` has three verbs, `window`, `draw` (`--shot`, `--view`) and
  `film`, which draws the earth turning to PNG frames (`--into`,
  `--frames` 372, `--turns` 2, `--tilt` 35). `--weather FILE` (with
  `--weather-var` and, for `window` and `draw`, `--weather-time`) lays a
  netCDF cloud cover over the earth; `--earth-only`, `--no-hud` and
  `--distance` frame it. See `doc/grissom-setup.md`.

- Ferruccio, a separate application for editing a slayer YAML file on
  macOS, comes into the tree under `ferruccio/`: open, check, edit, save
  and render a 640 by 360 preview through Slayer's own tracer, with Stop
  for that render's process group. `game run ferruccio-package` builds
  `bin/Ferruccio.app`. It installs nothing; see `ferruccio/README.md`.

- The heard. preview can combine checked named-scene cuts, a pinned Gaia
  display sample and its authored flow study. Missing shots have explicit
  slates. A synchronized making-of page uses the same movie and frozen beat
  grid; changed recipes or scores are refused before it is published.

- heard. has an opt-in YAML flow study: explicit 3D paths, beat-driven
  travelling light, a local fold, fixed landmarks and an answering pulse.
  The searching preview accepts up to 1280 by 720. The study's geometry
  is authored, not a measured Laniakea reconstruction or a plasma model.

- Omnipositor can composite ordinary GPU set jobs from a sharp scenery
  plate and the scene's 3D scattered light and RGB transmission. The new
  `scene` verb exposes reduced mist resolution and explicit plate reuse,
  with a full-render comparison path. Moving cameras require fresh plates;
  this is an artistic preview mode. See its `SCENE.md` for limitations.

- Editable audio beat grids and a cue clock for supplied music, with a
  source hash, explicit estimated status and optional aligned drum stem.

- Named scenes play cues on playback time during a hyperlapse, instead of
  accelerating their music clock with scene time. Audio trims retain the
  original song's bar numbering.

- The visual metronome labels estimates and takes Pzm flags through
  `game run metronome -- draw`; its positional invocation is replaced.

- Something answers is a small multi-set music shoot: YAML song cues,
  beat-shaped continuous camera motion, optical searches, a shared lock,
  two dish fields and stylized blazar component views. Its preview command
  retains sets between frames and writes PNGs plus a native movie with the
  source soundtrack. Assembly articulation and spectral physics remain
  illustrative; see `improv/searching/README.md`.

## v0.1.2 12 november

A front door for drawing, a document that says how to draw, films
written without ffmpeg, and a synth that now lives in the tree. Also: a
live view and an editor for jobs; blur and depth of field in the kernel;
disk caches; an opt-in fast light for mist; and the shorts that explain
pictures (the cloud sea, a real magnetar, moonlake's light show), with
the tools that make them.

Also in this release, from earlier in the week: the spacecraft metals'
optics, read from the database; the yard built from materials and
finishes; what a material takes from an x-ray beam; the MCRN Larson,
landed.

Review: on the evening of 12 November seven areas were each read by a
session that wrote none of their code: the GPU kernel where four
changes met, the job package, the door with watch and edit, the render
session, the disk caches, the movie writer and reader, and the voting
server.

What they found and what was fixed is under "Review fixes",
below. Nothing else here was read that way; "landed" means merged, not
accepted.

### Contract changes

What changed in something a script, a job file or a habit could have
depended on. Each is one line; the sections after say more.

- Removed: `slayer set FILE`. Use `slayer assess FILE --judge`. The old
  word prints that line and exits 2.
- Removed: `slayer smokes` and the `smokecheck` command (and its Game
  run). Use `slayer assess --smokes [GROUP|N...]`; `checksmall` is
  `--small`, `-fresh` is `--fresh`, `-out` is `--out`. `game run
  smoke-one` now runs that.
- Removed: the `develop` command (and its Game run). Use `slayer develop
  JOB RAW...`. Differences: each raw is its own picture, `--sum` adds
  them; `-exposure`, `-knee`, `-top` and `-bloom` are the job's `print`
  keys `stops`, `knee`, `top` and `bloom`; `--white 0` no longer means
  no balance, so leave the flag out.
- Unchanged: `slayer render FILE`, still read ahead of the door in its
  own flags, and `hillside` with its own.
- New document: job-v1, `https://github.com/janearc/slayer/schemas/
  job-v1.json`. It is closed: a key it does not know is refused with its
  file, line and column. Three of its choices:
  `outputs.note` is words, not a path; `print.stops` runs from -40 to 40;
  a camera path's `unit` is the scene's own.
- Still read: sequence-v1 plans. `slayer draw` lifts one into a job with
  the same frames, and `hillside sequence` reads it as before.
- A film's frames are working files. A film that writes a movie and no
  frames removes its frames once the movie is written; name
  `outputs.frames` or pass `--keep-frames` to keep them.
- A resume key now covers the content of every file a job reads, and the
  build. A job file's text alone no longer decides it.
- Catalogue: `catalogue render` carries on past a failed specimen and a
  second run resumes the book. It used to stop at the first failure and
  refuse an existing book.
- cheeptune score format: an optional loudness mark on a note, chord or
  hit (`c5:1/2@p`); an optional top-level `tempos` list; a slide mark
  `>`; hits struck together `(k h)`. A score with none of them is read
  as before.
- cheeptune voicing format: `machine` may be `studio`, with its own
  channel kinds and a mix section. `gameboy` voicings are unchanged. On
  the studio the drum letters `k s h o t b` mean one thing in every
  voicing and no others are allowed.
- cheeptune: cut sheets, `NAME.cuts.json`, are a new kind of document.
  A library tune is named `@NAME`, and may not take a built-in's name.
- The Metal kernel's header grows from 256 to 336 bytes: five rows
  (`close_origin`, `close_right`, `close_back`, `optics`, `exposure`)
  are appended, for blur and depth of field. With
  the shutter closed and no aperture, pictures are the old kernel's,
  byte for byte: `gpu/kernel_unchanged_test.go` pins their hashes.
- One exception: a thin lens's rays are now made
  in the kernel even with the shutter closed, where the CPU made and
  sent them (it saves about 800 MB and 8 s a frame on the night fire).
  Such a picture agrees with the old within the exact tolerance, not
  byte for byte, and is pinned as it is drawn now. The CPU tracer, which
  the proof path replays, is unchanged.
- New job keys: `film.aperture` and `film.focus` (a job says both or
  neither); `vibes`, `fastlight` and `shortcuts` (`lamp-store`, `sky-
  looks`), each `on` or `off`; a set says `vibes` and `fastlight` under
  `scene`. Nothing said is the exact tracer, as before. Said, they are
  in the job's canonical form, so they change its picture key.

  The door takes a flag for each: `--vibes`, `--fastlight`, `--lamp-
  store`, `--sky-looks`.
- New verbs: `slayer cache`, `slayer watch`, `slayer edit`, `slayer
  schema`. `slayer draw` takes `--fresh`.
- Bare `slayer`, at a terminal, runs `slayer edit` on the newest job file
  in the working directory, or a new `job.yaml`.
- Removed: `cmd/tunefilms`. Its five verbs are `slayer tunes` with `--check`, `--films`, `--plates`,
  `--page` and `--sounds`; `plate DIR NAME OUT` is now `--plates`, which
  writes every still, or the names given, into a folder.
- New key of a mist: `asymmetry` (forward scattering of droplets), in
  the set reader and both schemas. Unsaid or nought is as before.
- `trace` and `scene/thing`: a field may say `LetGo`, the radius in
  masses past which outgoing light is let go straight. Nought keeps the
  old 12. Smoke 36 is byte for byte as it was.
- A set's `weather` block may say `pace` and a turning, so a planet
  alone is drawn as a film. Unsaid, every frame is the still.
- Frames of a film of maps (the weather) are working files too.
- A pinned file (the elevation model) is re-hashed only when its path,
  size, time, inode or device changed since the last run. See "Disk
  caches".
- Set files: `fizzes` is a new key of a world, and `setting: space` is
  now drawn by hillside (a space set refuses ground, a planet, recipes
  and burning things by name). Every other v2 key hillside does not
  draw is refused by its own name, as before.

### One front door

`slayer` is the one command to draw a job. It has nine verbs: `draw`,
`list`, `tunes`, `assess`, `develop`, `cache`, `watch`, `edit` and
`schema`. Bare `slayer` at a terminal is `edit`.

- `slayer draw FILE` draws a job, a sequence plan or a set file here:
  frames, a movie with its sound, titles and a stock. A set file drawn
  directly is a still with the set's own defaults. The flags `--out`,
  `--width`, `--height`, `--rays`, `--at`, `--camera`, `--renderer` and
  `--quality`, and for each flag and shortcut `--vibes`, `--fastlight`,
  `--lamp-store` and `--sky-looks` (`on` or `off`), stand over the job.

  `--replace` draws a still over another job's; `--keep-frames` keeps a
  movie's working frames; `--fresh` draws a still even where the cache
  holds its picture; `--dry-run` prints the job in its canonical form
  and each file it would write, and draws nothing.
- `slayer assess FILE` says whether a file will draw, without drawing:
  the same reading, flags and refusals as `draw`, then each piece `draw`
  uses is opened and let go. `--judge` is what `slayer set` did (a set
  drawn as the terminal shows it and as a picture, the one judged against
  the other) and `--smokes` is what `slayer smokes` and `smokecheck` did.
  A judgement that is not honest fails.
- `slayer list [HEADING]` says what there is: scenes, smokes, presets,
  stocks, tunes, voicings, library and kinds, each read from the
  registry that owns it, never from a list kept in the door. `--json`
  writes the same for a program.
- `slayer develop JOB RAW...` develops light already drawn through a
  job's print or stock, with its titles at each frame's film time.
- `slayer tunes DIR` serves a tune library's voting page, and writes the
  library's films, stills and page with a switch. See "Hearing tunes
  and keeping them", below.
- `slayer cache` says what the disk caches hold; `slayer cache --clear
  [KIND]` empties them. See "Disk caches".
- `slayer watch JOB`, `slayer edit JOB` and `slayer schema [--where]`.
  See "Watch and edit a job".

To make a short: `SLAYER_RENDERS=... SLAYER_TEAM=... slayer draw JOB`.
Under a renders home a still goes into `frames/DATE-NAME/` and a film
into `animations/DATE-NAME/`, the job file is copied beside them, and
one line of the job's `outputs.note` goes into the team's notes file.
Control-c stops between frames, throws the movie away and leaves the
frames to resume. A second run resumes.

- Verbs return errors and say them in words; nothing in the door exits
  the process but `main`.
- `slayer draw` says one plain line for each finished frame, with the
  time split into draw, develop, titles, write and encode, and
  the time left once the meter can say it. No escape bytes.
- Not here: `slayer send`, which `job/README.md` names. `slayer render
  FILE` is not on the door yet; it is still read ahead of it, in its own
  flags.

### A job says how to render a scene

The `job` package reads and checks job-v1: which scene, the film's size,
rays and lens, the renderer, the time or span, the camera, the
development, the sound and titles laid over it, and what comes out.
`jobs/` holds nine examples. The package draws nothing and imports no
renderer.

- A scene is one of `{set: PATH}`, `{smoke: N}`, `{named: NAME, with:
  {...}}` or `{frames: DIR}` (frames already drawn; only development,
  titles, sound and the film are done).
- Precedence is the command line, then the job, then the set, then the
  scene's own default.
- `film` takes a preset (`portrait`, `portrait-preview`, `4k`, `2k`,
  `720`, `320`, `imax`, `imax-2k`, `video-preview`, `video-preview-720`;
  `slayer list presets` says each size and rate). Width and height run
  from 1 to 8192, rays from 1 to 16.
- `stock` develops through a ninjafilm stock: `soot`, `ash`, `smoke`,
  `dusk`, `pollen` or `lantern`, with a seed and a push or pull. This is
  the first time a command reaches a stock: one roll a job, grain fixed
  by seed and frame. A stock print at 1080 by 1920 costs about 0.6 s a
  frame (pollen 3.9 s).
- A job's `Key` is the sha256 of its canonical form, with the sha256 of
  every file it reads. `PictureKey` leaves out the sound, so a changed
  tune remakes the movie from the frames already drawn.
- Camera paths may say the scene's own unit, so a path can be written in
  the orbital's thousand kilometres.
- Not here: files a set itself reads (terrain, assets) are not in the
  key. A set whose terrain changes under it resumes frames drawn from
  the old terrain.

### A scene drawn a frame at a time

`hillside.Open` stages a job's scene once, and its frames are drawn one
at a time at any size, as undeveloped light. The caller develops them.

- A job's width, height, rays, `wide` or `tall`, exposure, renderer and
  camera stand over the set's. A smoke drawn from a job takes the job's
  renderer; a smoke with bands, a gauge or a palette is refused by name.
- A still takes a camera path. A film's shutter draws glimpses across the
  open interval, and `Drawn.Light` is their mean, with `Drawn.Glimpses`
  beside it.
- A film is drawn through a set's lens rig when the set has one: each
  glimpse at its own time, the lens refocused from each eye, the frame
  the lens's exposure. A job's shutter beside a rig is refused by name.
  `jobs/moonlake-film.yaml` draws this way.
- A session draws the named scenes (swarm, orbital, ring, moonrise) from
  a job, equal to their commands.
- On the GPU a film keeps its kernel, its inputs and its hierarchy on the
  device across frames and sends only what changed (`gpu.Frames`). When
  only the camera moved it sends the header alone. It is proved bit for
  bit against the per-call path, which stays as the reference. `hillside
  sequence` prints each GPU frame's stage times.
- A set with `setting: space` is drawn: manufactured craft placed by
  east, north and height with no ground, a fixed camera, the sun as one
  lamp at any altitude and a black sky. `sets/webb-at-l2.yaml` is smoke
  50 as a set.
- Not here: a session cannot yet draw frames already rendered (the door
  does that through `render/finish`). The tracers do not report rows, so
  the progress sink is told once a frame, with the whole frame as one
  band.

### Frames are working files

A film that writes a movie and no frames draws its frames into a working
folder and removes them when the movie is written and closed well: frames are not
kept when there is a video and they are not hard to make again.

- The folder is `cache/TEAM/NAME-DIGEST` under the renders home when
  `SLAYER_RENDERS` and `SLAYER_TEAM` are set, else `slayer-frames/` in
  `TMPDIR`. The digest is the first twelve hex digits of the sha256 of
  the job file's path, so one job has one folder on every day.
- `manifest.json` in the folder holds the frames' key, each frame's
  name and sha256, and the movie made from them. It is written before
  any frame and after every frame. Rewriting it costs 3.6 ms at 6,000
  frames.
- A second run keeps a frame whose file is there with its hash and draws
  the rest. A folder with another key holds frames of an earlier version
  of the job, its files or the build: the door says so, removes the frames
  the manifest lists and only those, and draws again.
- It refuses, by name and removing nothing, a folder with a picture the
  manifest does not list. A manifest that does not read is refused.
- A still drawn under the renders home is refused where its folder
  already holds a picture from another job file of the same name;
  `--replace` draws over it. A resume finds an earlier day's folder, so a
  film resumed after midnight finishes where it began.
- Notes are appended with one write and never rewritten; a folder's last
  line stands.

### Movies without ffmpeg

`interfaces/movie` writes H.264 and AAC mp4s through AVFoundation, with
no ffmpeg and no shell, and reads them back.

- The coded height is a multiple of 16: another height is refused by
  name, or padded at the foot when the request says so (the door says
  `padded 180 rows to 192 for the film`). The width is even, the colour
  is BT.709, a keyframe comes at least every 48 frames, the level is the
  lowest that fits and at most 5.2, and the index is at the front. The
  file is published on close; an abort leaves nothing.
- `Probe` reads a file's facts back, `ReadSound` reads any sound file
  the system reads, and `OpenFilm`, `Film.Next` and `FrameAt` read a
  film's pictures. A 4096 by 3008 HEVC film reads at about 5 ms a picture
  scaled to 1080 across.
- Only on macOS. Elsewhere every call that touches a file returns
  `ErrNeedsMacOS`.

### Faster frames

Each was measured by the slice that made it, on a shared laptop, and was
not run again for this note.

- `maths/noise`: `Gradient` is 9.1 times faster (a table in place of a
  twelve-way switch, the corner hash shared across a cell), every value
  unchanged to the bit.

  The night-fire film's per-frame encode halves at three cores (1.66 s
  to 0.84 s); a 320 by 180 film frame goes from 2.66 s to 1.79 s on the
  retained path; a 1080 by 1920 frame from 4.35 s to 3.54 s; orbital CPU
  frames are 3.5 times faster; the gpu test suite runs in 86 s where it
  took 164 s.
- `gpu.Frames`: on the night-fire set, a camera-only frame at 320 by 180
  goes from 2.73 s to 0.18 s. A film frame, whose time changes, goes from
  2.82 s to 2.64 s.
- `gpu`: the standings' tree is sorted once an encode instead of three
  times: about 190 ms a night-fire frame at three cores, by profile.
- `maths/noise`: `Fractals` asks one point for several seeds, bit for bit
  `Fractal`; plume's eddies use it: about 70 ms a frame, by profile.
- Orbital gains `-gpu`: one 640 by 360 frame of the near view takes 39 s
  on the CPU and 1 s on the GPU.

### The catalogue carries on, and has a book

- `catalogue render` carries on past a failed specimen: the card is
  marked failed with its reason and the run ends non-zero naming every
  failure. A second run on the same `--out` resumes the book, keeping
  cards drawn under the same plan. `pdf` names the cards that keep a book
  from composing.
- `catalogue pdf` composes a cover, a contents page and one page per
  specimen with its picture, description, notes, references as links,
  provenance and page numbers, with an outline, set in Helvetica. It
  refuses a character outside WinAnsi by name. `--with-failures` gives an
  unrendered card a page saying why.
- The menu holds 106 kinds. A whole book draws in about 20 seconds and
  the PDF is 113 pages, 2.4 MB.

### The synth, in the tree

`cheeptune` is the synth `tune` (its main at 5a0d353) brought in as one
package: score and voicing parsing, rendering to samples and a WAV, a
playhead that says the beat and bar at any moment, the built-in scores
and voicings, and a piano-roll picture. `cmd/tune` was left behind. The
name `cheep` is held for a later library. Writing and choosing music is
in `doc/music.md`.

- Two machines. The Game Boy machine is four channels simulated at the
  register, byte for byte as it was. The studio is new: FM, a filtered
  analogue voice with a four-pole ladder filter, a plucked string,
  struck objects (modal), synthesised drums and struck-metal drums, real
  chords, a reverb and a delay, up to sixteen channels.
- Marks in a score: loudness `@pp` to `@ff`, tempo changes at bars
  (`tempos`), slides (`c3:1/4>`), hits struck together `(k s)`. The
  studio plays them; the Game Boy machine reads loudness and slides and
  plays the score as if they were not there.
- Eight studio voicings are built in (`@acid`, `@acid-clockwork`,
  `@glass-bells`, `@glass-struck`, `@night-pad`, `@analog-drive`,
  `@wire-harp`, `@iron-works`) beside seven for the Game Boy. The acid
  voice has accents that open the filter, fold, overdrive and slides.
- Cut sheets, `NAME.cuts.json`: mood, feeling, intent, parts with bars
  and seconds, and the voicing, read and checked against their score. A
  library of 33 tunes written for videos is compiled in, each named
  `@NAME`; `OpenTune` and `Library` read it. `VIDEO.md` teaches writing
  a tune for a video, `SOUNDS.md` designing an instrument and
  `SCORING.md` the format.
- A job names a library tune as `sound: {tune: "@tune-name", voicing:
  "@voicing-name"}`, the voicing its cut sheet names. A tune that loops is
  played again to the film's end and cut there; one that does not is
  followed by silence.
- Not here: a gradual tempo change (write one change a bar). The
  studio's engines were measured by the sessions that wrote them (peaks,
  spectra, lengths), since a session cannot hear; how they sound is for
  a listener to say.

### Hearing tunes and keeping them

`cheeptune/audition` makes, for a folder of tunes, a film of each tune's
piano roll with its parts marked and named as they begin, and a page to
hear each and keep or toss it. `slayer tunes DIR` serves the page on
this machine only (`127.0.0.1:8417` unless `--address` says another
loopback address) and records votes in `votes.json` in the folder.

- A vote is `keep`, `toss` or `clear`. A vote moves nothing on disk. It
  needs JSON and this machine's host and port, which shuts out a web page
  in a browser posting to it. It does not shut out another program on
  the machine: there is no login.
- A tune added while serving can be voted on, and a vote for a tune gone
  from the folder can be cleared. The page is written from scores and
  cut sheets and renders nothing; instruments lead the page.
- Without serving: `--check` (length, peak, voicing; fails if any will
  not load), `--films` (`NAME.mp4`), `--plates` (`NAME.png`), `--page`
  (`index.html`), and `--sounds` with voicing names for a sheet with one note of
  each instrument.
- The library began as the 23 tunes Ten have been added since (zappy's
  theme, `glass-acid` and `glass-chase`; see "Zappy's theme"), 33 in all.

### Moonlake's explainer

`improv/moonlake/show` reads moonlake's score and cue sheet, moved out
of `cueshow` and `metronome` so three commands share one reading.
`explain` composes the explainer frame, the finished film with a panel
under it that shows the beat, the lamps' cues, the chant and one plain
sentence; `explainer` is its command and writes the shorts.

`lightshow`'s output is unchanged. Not here: the transcribed chant notes
time a line too sparsely, so the song's own lyric track times it.

### Watch and edit a job

`slayer watch JOB` draws a job live in this terminal and draws it again
when the job file, the set it names or its title theme is saved.
`slayer edit JOB` lays out three panes in the current tmux window: the
agent console across the foot, the editor on the right third and watch
where `edit` was run. Bare `slayer` at a terminal is `edit`.

`slayer schema` prints the job schema, or with `--where` the path of its copy
in the user's cache folder.

- `render/live` is the view. It draws the frame small at once and then
  finer: a ladder of sizes and rays at preview quality, a rung whose
  predicted time passes 15 seconds not started. A key or a save while a
  rung draws cancels it. A job that does not read leaves its error on
  the foot row and keeps the last good picture. The status row says
  when a picture is a preview.
- Keys: left and right or `[` and `]` step a film; space plays it; `c`
  changes the camera; `e` and `E` change the exposure a third of a stop;
  `f` draws the frame full size; `s` writes the moment, camera and
  exposure back into the job file, comments kept; `?` is help; `q` or
  control-c quits.
- `.NAME.watch/` beside the job holds `frame.png`, `screen.png` and
  `status.json` (`slayer-watch-status-v1`), each renamed into place, for
  a graphical front end to poll. `render/live/README.md` lists the keys of
  `status.json`.
- `contrib/nvim/slayer.lua`, loaded by `edit`, starts the YAML language
  server with the job schema, rereads the file as watch or the agent
  saves it, and maps leader-d to `slayer draw %`.
- A job that is not there is written from a template, with `SLAYER-JOB.md`
  (the schema's keys) and `SCORING.md` beside it.
- `edit` needs tmux and nvim; hover needs `yaml-language-server`; the
  console is carrie. Neither of the last two is on this machine's PATH,
  and `edit` says so by name and does without. Outside tmux it prints
  the three commands and runs watch.
- Not here: a first picture of the night fire takes about 18 s (the
  scene opens first). The tmux layout was never run in a real tmux. `f` shows the frame when it is done, not row by row. `s`
  cannot save a film's frame position. Frames already rendered are
  refused by name; `draw` develops them.

### Blur and depth of field

A film may say `film: {aperture: A, focus: F}`, both in the scene's own
unit, and a shutter, and the kernel makes both at the primary ray: each
sample of a pixel takes its own time in the shutter and its own place on
the aperture. A film frame used to have no depth of field, and its
motion blur cost a whole render a glimpse. Now N samples a pixel give
both for about the cost of N samples.

- `rays: 4` or more reads as blur; fewer is noise.
- Only the eye moves. A thing that moves while the shutter is open is not
  blurred here; glimpses (several draws averaged) still do that.
- A set whose film has a rig takes its lens from the rig, and an
  aperture over it is refused by name. `jobs/blur-fire-night.yaml` is
  the night fire through a lens and an open shutter.
- With the shutter closed and no aperture the picture is the old one,
  byte for byte. The kernel's header grew by five rows; see "Contract
  changes".
- Design note: the head of `gpu/exposure.go`.

### Disk caches

`diskcache` is the one place Slayer keeps what it worked out before. A
file an entry, written whole and renamed into place, with its key's
record, its length and its sha256; an entry that does not check is a
miss and is never served. Every entry is exact: a hit is what a fresh run
computes, byte for byte, and a change of one byte of what it was made
from is a miss. `doc/caches.md` has the detail.

- Kinds today: `skies` (the moonlit and twilit sky tables), `ground` (a
  set's elevation window, cut and smoothed), `pictures` (a set's finished
  still), `pin-checks` (the sha256 of a pinned file, by path, size,
  time, inode and device, so the 1.8 GB elevation model is not hashed
  whole each run) and `trees` (the GPU's trees, one file each, when
  `SLAYER_TREE_STORE=files`).
- `slayer cache` says each kind's folder, entries, bytes against its cap
  and oldest and newest use; `slayer cache --clear [KIND]` empties them;
  `--dry-run` says what it would remove.
- `slayer draw --fresh` draws a still even where the cache holds its
  picture.
- Home: `SLAYER_CACHE`, else `cache/` under `SLAYER_RENDERS`, else the
  user's cache folder.
- The GPU's tree cache is still one bbolt file, `SLAYER_TREE_CACHE`.
  `SLAYER_TREE_STORE` picks how trees are kept: `bolt` (unset; the one
  file), `files` (a file a tree in `diskcache`) or `pids` (each run
  writes its own file and merges at its end, so no reader waits for a
  writer). The three were put in so they can be measured against each
  other; none has been chosen.
- A plain glow table of the flame is made once a process and shared.
- Not here: files a set reads are in the pin checks but not in the
  frames key (see "Found, not fixed"). The tree cache's bolt file is
  not capped and has never shrunk (647 MB on 12 November).

### Fast light

An opt-in way to draw mist and smoke in less time, for pictures to watch
and not to measure. GPU only. Off unless said. A picture drawn with it
says so: in the job's canonical form, in the copy of the job beside the
frames, and in a `fast light:` line.

- Three keys: `vibes: on`, `fastlight: on` and `shortcuts:` with
  `lamp-store` and `sky-looks`. A shortcut is decided by the first that
  says anything: its own word, then `fastlight`, then `vibes`, each read
  from the command line, then the job, then the set. `vibes` is the flag
  for every flag; `fastlight` is the flag for the light shortcuts.
- `lamp-store`: mist and smoke lit from a store of each lamp's light,
  baked on the device once a frame, in place of a march to every lamp at
  every step. A shadow cast into mist is as soft as a cell of the store
  (12.5 m on the cloud sea).
- `sky-looks`: the sixteen looks at the sky from a surface point are
  shared among a pixel's rays. Needs `lamp-store`. At one ray a pixel
  nothing changes.
- Refused by name: on the CPU; through a rig's lens; for a named scene;
  beside `-prove`; `lamp-store` with more than eight lamps or beside
  `volume-lighting: cached`; `sky-looks` without `lamp-store`.
- Measured on the cloud sea's hero camera, 1920 by 1080, four rays a
  pixel, on a GPU shared with a dozen other renders, two frames drawn
  one after the other: exact 115.8 s of trace, 136 s for the whole
  command; lamp store 46.6 s of trace, 89 s for the whole command. About
  two and a half times on the trace.

  Earlier the same day the same exact frame traced in 41 to 54 s, so
  read the ratio and not the seconds. The two pictures differ by 1.98
  percent of the exact picture's light in sum, all of it in the mist
  between the trees.
- Not here: the sky-looks timing is not in `doc/fast-light.md` yet.
  `disc-shadows` was built and taken out; it saved nothing. Cascades
  were not built: the cloud sea has five lamps and a store for each is
  simpler and nearly exact. The stricter replay path called
  science takes no shortcut; see `doc/flags.md`.
- Not here: `mist-once`, `stop-early` and `dither` were proposed as
  further parts of `vibes`. None is in the tree, and `vibes` holds only
  the two shortcuts above.

### Named scenes: zappy, the magnetar and the weather

- `zappy`: the lantern grown up, a star in nested shells of black-glass
  panels that tumble, with two beams that spin and precess, in a thin
  haze. It has channels (`lantern/zappy-channels.yaml`) that music can
  move: `scene: {named: zappy, play: SHEET}` with a tune as the job's
  sound; `cuesheet` plays them.

  With every channel at rest the picture is zappy unplayed, byte for
  byte. A shell's kept mesh trees are reused between frames (`gpu`: a
  frame of a film that only turns and tumbles its shells used to grow
  every ring's face tree again, 3.5 to 5 s of the encode).
- `magnetar`: SGR 1806-20 at its true size, 10 km across: its field
  drawn turning, hoops where the field falls to named strengths, the 2004
  giant flare (the times are measured, the brightnesses picked) and
  zappy beside it at its own 9,000 km. Every number it draws by is read
  from `research` with its source, or computed from those. It draws at
  eight rays by default.
- `weather`: a planet's air stirred by storms, drawn as three maps
  (spin, bands, age), a second kind of named scene with no world and no
  eye. `slayer draw` draws it from a job; `cmd/weather` is thin over it.
  It runs on the GPU where there is one and no renderer is said. A
  second of scene time is an hour of weather unless `pace` says another.

  `sets/weather-giant.yaml` is Melancholia's giant alone, its weather
  run from still air to 10^7 s over twelve seconds, the planet turning
  once.
- Not here: each of zappy's beams on or off alone (the kernel draws both
  poles of a polar emitter alike, and that is in `gpu/trace.metal`); the
  star's glow does not follow its temperature, only its light does.

### Shorts that explain a picture

Short vertical films with a picture on top, labels on it pointing at real
places, and a plain panel under it with two or three numbers and a
sentence. Each number says where it comes from.

- `improv/walk`: the library. A script of shots with labels at places of
  a set, or at pixels, or at points of a scene that is not a set; scale
  bars; a facts panel; a rigless film is the pinhole hillside draws.
- `improv/host`: a host laid over any film: clips by name, a seeded drift
  inside a box, jumps and a lift on the kicks, an intro, the tune's own
  sound. A frame drawn twice is the same frame.
- `improv/moonlake/untraced`: the light show in four panes in step with
  the song, the finished film, the explainer, and two drawn views of the
  rig. `-passes` traces the two views' passes and sums them at the cue
  levels. `improv/moonlake/rig` is the light show's geometry and pass sum,
  moved out of `lightshow` so the drawings use the same functions; the
  light show's output is byte for byte as it was.
- `improv/cloudsea`: the cloud sea with its guide stars corrected
  (the dome turned so its slit faces the moon; four launch tubes on the
  slit's rim; one aim; GALACSI's 64 arc seconds of offsets; 30 cm beams
  from ESO's page), a walkthrough script, and seven shorts over glass
  hour, each from its own bar.
- `improv/magnetar`: the magnetar's short, in the same form.
- `improv/pan`, command `improv/pan/cmd/pan write SCRIPT --out FILM.mp4
  [--dry-run]`: a film of stills, each moved under a window the film's
  size (a real crop, never scaled up), cut on a tune's bar lines, with
  optional fades and a small title. For a quick upload when tracing
  motion would cost too much.
- `improv/quasar`: the arithmetic behind the photon ring shorts: `rings`
  (which image of the disc a ray brings back and how thin it is),
  `facts` (every number a sentence says, from `research` or computed; a
  sentence naming a number neither gives is refused), a diagram, the
  pull-back's steps and the commands that compose them.

  The photon ring short itself was dropped on 12 November: the pictures
  were plain. `improv/quasar/NEXT.md` is for whoever builds a better
  looking model.
- `research` gains the values these read: the photon ring, M87, Sgr A*,
  TON 618, Porphyrion, Neptune's axis, a real magnetar, the sun's and the
  earth's nominal radii, the eye's sharp middle.
- Not here: the cloud sea's beams have no glow (that needs multiple
  scattering) and stop at 1 km where a real one reaches about 90 km; the
  1.6 km ground edge shows from high cameras; the air above the deck
  thins over the deck's depth, not a scale height. Moonlake's views stay
  black with the print pushed 20 to 26 stops.

  `untraced`'s other cameras are drawn, not rendered, for the beams,
  haze and water; rendering them from another camera would take a
  general camera in `lightshow`.

### Zappy's theme and other tunes

Ten tunes joined the library.

`zappy-ident` and `zappy-ident-falling`, three beds (`zappy-bed-
curious`, `-ominous`, `-awe`) and three big pieces (`zappy-engine`,
`zappy-big-minor`, `zappy-big-phrygian`) are written around one motif of
five notes, each to a plan in its score's comment, and a test holds that
each states the motif where its plan says.

`glass-acid` and `glass-chase` join `glass-hour`. Eleven candidate
voicings for the studio, measured on one riff, are in
`cheeptune/candidates` with `WANTED.md` files for what the studio could
not do; they are not built in. `cuesheet` gains tempo steps, steps that
count and follows that breathe. Not looked into: how any of it sounds.

### Smaller, later

- `finish`: a stock's screen rolls highlights off instead of clipping
  each colour at white. The night fire through lantern had come out one
  flat yellow at every rating. A picture whose luminance stays under the
  screen's knee prints byte for byte as before through all six stocks.
  `ninjafilm`: a roll says the clearest its print passes.

  Not fixed: pushed three stops the fire is far past the end of
  lantern's curve, so its inside prints pale and nearly flat.
- `scene/thing`, `trace`: a field's `LetGo`, see "Contract changes".
- `trace`, `gpu`, `set`: a prescribed mist's `asymmetry`, a forward lobe
  for droplets (Jendersie and d'Eon 2023). On the GPU it adds no field or
  row. The shipped cloud sea leaves it off: one scatter with the moon
  behind the camera darkens the sea.
- `hillside`: a session says the size it draws at and its exposure; a
  smoke's open shutter is tested.
- `terrain`: a window as bytes and back, the same to the bit.
- `sources`: a shelf may check a file's pin by a hash it is given.
- `terminal`: `Live.Foot` writes lines on the last rows.

### Smaller

- `render/finish`: the darkroom end of a film. Development through a plain
  tone or a stock, the mean of a frame's glimpses, titles with a span,
  frames read from a directory, and the cut that fits them to a film's
  shape.
- `render/progress`: bands of finished rows, a meter with an honest time
  remaining, plain and human lines, a throttle.
- `terminal`: `Live` (size, resize events, decoded keys, a clipped
  present, a status row), a key decoder and `LeaveOnSignal`. Byte 0x1d is
  reported as its own key and never bound.
- `hud`: an element can carry a span of film time to be drawn in;
  `DefaultTheme` is light ink on a dark ground at 11.7 to 1.
- `scene/named`: the swarm, the orbital, the ring and moonrise are built
  through a registry with typed parameters, and their commands draw the
  same pictures byte for byte. `ring` refuses `-around` below 8 instead
  of drawing 8.
- `render/smokejudge`: the six smokes that are not honest are named in
  its test, with why smokes 49 and 50 are not.

### Found, not fixed

- Smoke 36's eye is at 50 masses, outside the field's reach of 40, so
  the tracer draws light straight from the eye to 40 masses before it
  starts bending it. The shadow's edge lands about 6 px low at 1080. A
  reach of 60 costs nothing and removes it and the faint creases inside
  the disc.

  A stair-step on the disc's outer rim against the sky comes from the
  let go of outgoing light past 12 masses or the step length (constants
  in `trace/field.go`). An existing numbered smoke is never changed in
  passing, so smoke 36 is as it was.
- GPU frames differ by 2 to 6 bytes between runs on some frames. At pixel
  (106, 16) of `doc/fire-night.yaml` at 320 by 180, one frame in six
  differs in depth by one unit in the last place; a fresh kernel every
  frame does too. `DEBT.md` holds the report.
- Frames' resume key does not cover files a set itself reads.
- Cloud sea, 1920 by 1080, no mist, four rays a pixel: 0.7 s of trace
  with no trees and 22 to 31 s with them, on the shared GPU. An earlier
  reading blamed closest-hit queries through overlapping instances; it
  was wrong and is withdrawn.

  Measured since: first hit not asked 0.05 s; first hit found and
  nothing shaded 1.5 s; skylight returning nought 3.7 s; whole frame 28
  to 31 s. The cost is the sky's sixteen shadow rays round the normal at
  every surface point of every camera sample (`skylit` in
  `gpu/trace.metal`), about 133 million a frame and 24 to 27 s of it.

  It is not the hierarchy. `sky-looks` shares the sixteen among a
  pixel's rays; the exact picture still pays them all.
- No key covers the files a set reads in turn (terrain, shelf assets,
  its hud theme): a film resumes old frames after one of them changes.
  Mending it needs the set package to say what it read. Until then a
  kept still is not served by default (see "Review fixes").
- A pinned file's re-hash is decided by its size, time, inode and
  device. A file replaced in place with all four kept is taken as
  unchanged.
- Cloud sea (for `DEBT.md`): beams have no glow and stop at 1 km; the
  1.6 km ground edge shows from high cameras (a wider window is a
  setting, but stands and mist follow it; an edge fade is code); air
  above the deck thins over the deck's depth.
- Moonlake's views stay black with the print pushed 20 to 26 stops; the
  crater-moonrise set refuses a 16:9 job because its rig fixes the
  frame's shape.
- Owed: the frame-time table after the two cuts in "Faster frames"
  (`slayer-frames/scratch` holds the slice's harness) is not re-run.
  Lint on `cheeptune` was not run by the slice that brought it in (it
  timed out).
- The orbital's `-cells` still draws on the CPU and refuses `-gpu`.

### Review fixes

- A played scene's cue sheet is an input whose bytes are in the key,
  and its sound stays in its picture key: frames drawn to old music are
  no longer taken for new.
- A job whose canonical form cannot be written as JSON is refused; it
  used to get the key of nothing, shared with every other such job.
- A kept still is served only where `SLAYER_KEPT_STILLS` is `on`.
  Stills are kept either way.
- `slayer watch` gives the terminal back when the view or a frame
  panics.
- A rig's film refuses fast light when it opens; it used to draw exact
  light and say nothing. A cancel stops between a shutter's glimpses.
- The movie writer's finish waits a minute a thousand frames, not one
  minute: a long film's final rewrite could time out and be thrown away.
  Seeking allows a nanosecond, so a moment at a frame's edge shows that
  frame.
- The build's digest is taken as the binary starts.
- The sky's looks are shared only where they are dealt evenly: one, two,
  four, eight or sixteen samples along a side.

Left, with their reasons in the summary:

- Two job files of one name drawn on one day share a dated folder, and a
  film of the second draws over the first's movie. A claim by the job
  file's bytes was tried and taken out again: it refused the same job
  redrawn after an edit. Claiming by the file's path is owed.
- Low findings in the voting server and the movie writer.
- Refusals the session makes at the first frame rather than at open.
- The door's handling of a second control-c.
- Where a job's outputs may point.

### A fizz a set file can say

A set's world takes a new list, `fizzes`: the mist of bubbles too small
to see, as smoke forty-three has it, a column on its foot that thins as
it climbs and widens. Each says its colour, foot, radius, height, thick,
rise, churn and seed.

The set package reads it, both schemas hold it, and stage builds it as
`medium.Fizz`, which the tracer and the GPU already move on with the
clock. `sets/fizz.yaml` is the smoke's column as a set, and `slayer
assess sets/fizz.yaml --judge --at 2s` draws it two seconds on and
judges it.

(`slayer set`, which this was written for, is gone; see "Contract
changes".)

- Only the churn climbs; the column stands. A fizz with a churn of
  nought, or a rise of nought, is one picture at every moment, and may
  be said.
- Not here: the glass, the drink and the bubbles big enough to see. A
  set cannot say a clear thing or a turned shape yet, so smoke
  fifty-two's glass of cola is still a smoke.
- No verb films a set that says only a world: `hillside sequence`
  refuses one with "sequence currently requires ground scenery". The
  film of this fizz was drawn a moment at a time with `slayer set -at`, now `slayer assess --judge
  --at`.
- Drawn at a hundred moments 40 ms apart with `-k 1`, the set verb
  called the terminal picture honest at 92 and not honest at 8, each of
  the 8 for one pixel at the plume's edge, 0.030 off. At `-k 2` the two
  moments tried were honest. Not looked into.

### The GPU draws the studio

The three glass smokes, 49, 51 and 52, could not be drawn on the GPU at
all. Asked to, the kernel refused them twice, and neither refusal was
about glass.

- **A spot.** The studio is lit by a `film.Spot`, which the GPU refused
  by name. A spot is a point emitter kept to a cone, which the kernel
  already drew: the same place, the same inverse square, and the same
  smooth edge written the other way up. The encoder hands the kernel a
  spot as that emitter and the kernel learned nothing.

  On the GPU the two are one picture to the bit; in the tracer they
  agree to rounding. A spot soft all the way to its middle, or aimed no
  way, is refused by name, since the cone cannot say it.
- **A plain mesh shaded smooth.** A `shape.Mesh` with normals and
  `Smooth` was refused. It is now bent by its corners' normals, as
  slayer's own mesh is, with one difference the tracer has too: slayer's
  mesh is also lifted toward the surface its normals draw, and a plain
  mesh is not.

  A smooth face says which it is in a spare number of its first normal.
  A smooth mesh whose normals are no longer one to a vertex is refused
  by a name of its own. In a group a smooth mesh is still refused.
- **The three smokes, drawn both ways.** The glass of water, with its
  turned tumbler that outranks the water, is 3.5e-7 off the tracer on
  average; the ball of water with bubbles 1.3e-6; the cola 2.6e-6, with
  one pixel of 6,144 past the limit, where a ray grazes the rim of a
  fizz ball. Nothing drew a smoke on the GPU before this.
- Not done: nothing draws a smoke on the GPU outside these tests. The
  smoke check still uses the tracer, and a smoke still has no moment,
  so the fizz does not yet move.

### The yaml a picture was drawn from

- The catalogue's book links each specimen to the settings it was drawn
  with, as `settings-yaml.txt` beside its `settings.yaml`: the same
  bytes under a name a browser shows, where it downloads a yaml and
  shows nothing. The link reads "The yaml it was drawn from". A book
  drawn before this still links the yaml.

### Held to the bar

Nothing here changes a picture. It is what the tests found.

- By each package's own tests `scene/sky`, `scene/thing` and
  `materials` run every statement; `trace` runs 98.3 percent, and all
  of `surface.go`; `cmd/catalogue` 94.5. `DEBT.md` names every
  statement left and why.
- The lamps' highlights and the wide sun's soft shadow had no test in
  the tracer, only pictures. A highlight is now held to the lamp's
  light times what the surface mirrors times its lobe, to the seven
  figures a pixel keeps; a soft shadow to the share of the sun's eight
  ways that pass what stands in them.
- The star catalogue's index has no mutant left alive: 151 killed and
  12 let by with a reason each. Its sum test failed about one run in
  forty, by disagreeing with the catalogue in the last bit about a
  star exactly on a disc's edge; it allows either answer within 1e-12
  of the edge now.
- A material is a page of data and one function makes them all, where
  each of thirteen had a function of its own with errors it could not
  have. No reading moved.
- Two comments said what was not so. Silver does not mirror "0.98 or
  more of every colour": its blue is 0.9786. Aluminium is not "about
  0.91 of every colour": its blue is 0.919.
- Every test file this work wrote has an anti-test for every test.

### Webb, lit by the Larson

- Smoke 50: Webb in its own frame with the sun 135 degrees from its
  line of sight, on the shield's side, as it stands at 20:53 UTC on
  2027-05-22 with its mirror on Gaia DR3 4081136684118965760; and the
  MCRN Larson hovering over it, in Webb's shade, its lamps lit. It is
  the first smoke made of the manufactory's things: `stood` makes a
  kind, stands it in a world, and lights whatever lamps it carries.
- Not right yet. Webb's place on its orbit around L2 is not drawn. The
  gold mirror shows black, which is what a mirror facing empty space
  shows, but for three segments that mirror the Larson's rim. The rim is
  in the sun, and has to be: the Larson is 12 m across and the widest
  circle the kite holds is 11.78.

  Tipped 55 degrees to put its belly lamp on the mirror it is 0.93 m out
  of the shade; level it would be 0.11 m out. The Larson's lamps want an
  exposure of 15000 to show at all, and why a 1500 W lamp reads so faint
  is not understood. The check calls the smoke not honest, worst 0.19.
  Its stars are under Real stars, below.
- A set file with `setting: space` is drawn by hillside now, and
  `sets/webb-at-l2.yaml` is this smoke as a set; see "A scene drawn a
  frame at a time", above.

### The Larson's lights keep a programme

- A manufactured light may keep a part in a programme that a set of
  lights keeps together: for the first of each cycle every light is
  lit; then they are lit in turn, so many at once, a lap at a time; and
  a light that is not lit is low. A light with no programme is as it
  was, and no geometry reference row moved.
- The MCRN Larson's lights keep one, six seconds long: all lit for a
  second and a half, then the twelve running lights chase round the
  rim three at a time for three laps while the belly lamp is low. The
  cabin lamp is steady. Each light has its name and its place on the
  rim. A still picture, taken at the start, has every light lit, as
  before.
- `improv/larson/landed-night-from-above.yaml` is the night scene with
  the camera above the rim; `slayer render` it with `-at` for a frame
  at a moment. A film of one cycle is 72 frames at twelve a second.
- Not done: no set file addresses a light by name or gives it a
  programme of its own; the programme is the Larson's and is in its
  numbers. The portholes' own glow does not change with it, only the
  light each throws.

### Real stars

- `sky.Catalogue` is a sky of real stars: each a small disc of its own
  light where it is, and the dark between. It keeps its stars in cells
  of equal area and looks only in the cells round a direction; a
  property test holds it to the sum of every star taken by hand, and
  two more to finding stars across the poles and the line its sectors
  wrap at.
- `sky.BrightStars` reads the Yale Bright Star Catalogue's file,
  `ybsc5`, as celestial-data's bsc5 adapter fetches it: each star's
  place at equinox J2000 and its visual magnitude. The columns were
  checked against the file's own Sirius and Vega. The stars are all one
  colour; the catalogue's colours are not read.
- Smoke 50 has them behind Webb when `SLAYER_STARS` names the folder
  the file is in, turned into Webb's own frame: its mirror on Gaia DR3
  4081136684118965760 and its shield's side toward the sun at 20:53 UTC
  on 2027-05-22. Unset, its sky is black as before.
- `oceantex.SunAmongStars` is the first half of `oceantex.Sun`, split
  off: the sun's right ascension, declination and distance at a moment,
  by the Naval Observatory's approximate formulas. `Sun` calls it and
  gives what it gave.
- **The date is held to the geometry.** A test finds the sun 135 degrees
  from the star at that minute, to half a degree, and not a month
  earlier. Until now the date was worked by hand outside the tree and
  nothing checked it.
- Left out and said: the equator's turn between J2000 and 2027, about
  0.4 degree; Webb's place on its orbit about L2; the stars' colours.
  With the shield a kite the Larson no longer fits wholly in its shade,
  and its rim and its reflection in the mirror burn out in sunlight.

### Stacks: capsules, stages and launchers as data

- A craft that is a body of revolution is now data.
  `manufacture/stacks.yaml` lists each as its sections from the bottom
  up: how wide at its bottom and its top, how long, what it is made of,
  how that was finished, and where its numbers were read.
  `manufacture/stack.go` turns any such list into a kind.

  A craft that cannot be built is refused when the file is read, by
  name, and a file that cannot be read stops the build.
- The first: `apollo-csm`, the Apollo command and service module on its
  engine bell, 10.11 m tall and 3.91 m across, from NASA's Apollo 204
  spacecraft page and NSSDCA, with two figures from Wikipedia said to
  be. In the catalogue under Crewed spacecraft, in both set schemas,
  with its eight reference rows.
- Its numbers are read off pages and are not pinned sources: cmd/sources
  does not hold them to their pages' bytes, and the file says so. Its
  looks are picked. It has no windows, antenna or thrusters.
- Three more, as rows: `soyuz-ms`, 7.48 m, without its solar arrays;
  `mercury-capsule`, 3.3 m, without its escape tower; `gemini`, 5.736 m
  on its adapter. Their sizes are from secondary pages, which disagree
  in places; each craft's rows say which page and what it conflicts
  with, and Soyuz's say unverified.
- Two launchers, as rows: `saturn-v`, its three stages and instrument
  unit, 85.6 m, without the Apollo spacecraft; and `sls-block-1`, its
  core stage, adapter and upper stage with a solid rocket booster on
  each side, 86.7 m, without Orion. A stack may now have smaller stacks
  beside it, so many round its foot: a launcher's boosters.

  The stage and booster sizes are NASA's, as a search of nasa.gov
  relayed them on 2026-11-12; the documents themselves were too large to
  open, and the rows say that. The SLS upper stage's size is a table row
  inferred to be it, and its adapter's height is picked.
- `saturn-ib`, a third launcher: the S-IB, the S-IVB and the instrument
  unit, 43.16 m, with no spacecraft on it. Each stage's length and width
  is as Wikipedia's Saturn IB page writes it, read 2026-11-12 and not
  pinned; they come to the page's own 43.2 m. Its infobox gives the
  second stage the first's width; the text's 6.61 m is used.

  The Redstone, the Atlas and the Titan II are not made: the pages read
  give each only as a whole with its capsule on, and no stage's length.
- `saturn-v-apollo` is the whole vehicle as it stood on the pad: the
  Saturn V, the lunar module's adapter, the service and command modules
  and the escape tower, 110.64 m, NASA's 363 feet. The total is NASA's.
  The adapter's 28 feet is unverified and the tower's length is what is
  left of the 363, and the rows say so; a test holds the sections to
  adding up to it.
- A section may be painted: `finish: painted` and `paint:` naming one
  of the swatches. Saturn V is chalk white with a slate instrument
  unit; the SLS core and adapter are rust, for their foam, and its
  boosters and upper stage chalk. The nearest named colours, not the
  craft's own. A paint that is no swatch, and a paint named on a
  section that is not painted, are refused.
- Neither launcher has engines or fins, and Saturn V's black markings
  are not made: they are stripes down its sides, which a body of
  revolution cannot carry yet.
- `apollo-lunar-module` is the Apollo lunar module on its four footpads,
  7.04 m tall and 9.4 m across them. It is no body of revolution and has
  a maker of its own, `manufacture/lunar_module.go`, with its sizes in
  `lunar-module.yaml` and where each was read: NASA's Apollo 204
  spacecraft page, NSSDCA and Wikipedia.

  Its descent stage wears a blanket of Kapton over aluminium, thing's
  own film over thing's own metal, which is why such a blanket is gold.
  It is plain: each stage an eight-sided prism, each leg one strut.
- `venera-lander` is the lander of Venera 9 to 14, which Vega 1 and 2
  flew again, standing on its impact ring: 1.97 m tall and 2.15 m
  across its drag plate. It is a placeholder and has a maker of its own,
  `manufacture/venera_lander.go`, with its sizes in `venera-lander.yaml`
  and where each was read: Schroeder, Bayandor and Samareh, NASA
  Technical Reports Server 20170002533, pinned in `sources.yaml`.

  A flat ring, eighteen struts, a sphere for the payload module, a disc
  for the plate and a cylinder for the parachute can, all titanium. Where
  the legs meet the module, the ring's tube and every finish are picked.
  The pressure vessel, the heat shield and the mass are held and checked,
  and not drawn. Its eight reference records are not yet captured.
- Owed, and asked for: the rest of the plan's launchers
  (Redstone, Atlas, Titan II, Saturn IB, the R-7 family, Proton, Delta
  IV, Centaur, Atlas V, Titan IIIE and IVB, Ariane 5, the shuttle),
  none of whose sizes has been read; and pinning every stack's numbers
  as sources.

### A glass of cola

- Smoke 52: the tumbler filled with a dark drink, forty-six bubbles
  rising in it, ninety balls of tan foam in a ring at the top, and
  twenty-eight drops thrown over it. The fizz is placed by the golden
  angle and two square roots, with no dice. A test reads the built
  world and holds every bubble inside the drink, the foam at its top
  and inside the glass, and the drops over it.
- **A look may bend through eight clear surfaces, where it was four.**
  A bubble in a drink in a glass is six. The limit is raised in the CPU
  tracer and in the GPU's own copy of it alike; the tracer's and the
  GPU's tests are as they were, the fizzing glass still the one red.
- Not right: every number of the cola is picked; its brown is at its
  faces and not through its depth; the foam is balls, not films;
  nothing moves; and the inside of the glass is dim, a clear thing
  blocking a lamp whole.

### Water with bubbles in it

- Smoke 51: a ball of water floating over the oak table in smoke 49's
  studio, with seven bubbles of air in it. A bubble is a clear thing
  inside a clear thing, its face water against air, and past the
  critical angle that face mirrors: the bubbles have bright rims. It is
  the picture the tracer's nested clear things were for, and the check
  judges it honest.
- When it was made a look through two bubbles, six bends, went dark at
  the tracer's four; with eight it draws the bubble behind. Not right:
  the ball's shadow is solid, a clear thing blocking a lamp whole.

### Webb's shape, by its papers

- Webb is laid out as McElwain et al. 2023 lays it out. The spacecraft
  bus hangs under the sunshield, on the sun's side, with the solar
  array and the antenna; until now it sat on the cold side, between
  the shield and the mirror. The telescope stands on a tower that comes
  up through the shield. The instrument module is on the primary's back.
- The secondary stands 7.169 m in front of the primary's vertex and is
  0.738 m across, the paper's table 2; both were picked before. The
  paper is registered in `sources.yaml` and the two numbers are in the
  research file with the table's own row.
- Six probes in `testdata/spacecraft.yaml` hold it: structure under the
  shield and none between shield and telescope, the array, the module
  behind the mirror, and the secondary where the paper puts it and not
  where it used to stand.
- The sun side is laid out from NASA's picture of it, by eye: two long
  pallets down the shield's middle, a boom out to each side corner, five
  solar panels in a row running aft from the bus, a radiator on each
  side of the bus, the round interface under it, the antenna, and the
  flap at the aft tip. No size of these is from a paper.
- The sunshield is a kite: a long diamond with its tips fore and aft
  and its corners out at the booms, each edge drawn in toward the
  middle as a tensioned membrane's is. It was a hexagon with flat
  sides. Its length and width are still the published ones; the kite
  and the depth of its scallops are by eye from NASA's picture.
- Authored, because neither paper gives them: the size of the bus, the
  tower, the antenna and the instrument module. The module is one
  closed box; the four instruments in it are not made. Not here yet:
  the frill and bib.
- The sun-facing membrane has its seams: a grid of thin strips where
  its gores are joined, across the shield and along it, each as long as
  the kite is wide or long where it lies. That the membrane is seamed
  in a grid is NASA's picture; the spacing, the width and that the
  seams run straight through are by eye from it.
- The shield's layers fan: "closer together at center and further apart
  at the edges" (NASA). Each layer's middle sits lower than its rim, by
  more the further it is from the sun, and the sun-facing layer is
  flat. By how much is authored. A plate may now have a dish, how far
  its middle sits below its rim; nought, as every other plate has, is
  the flat plate it was, and the producer shows no other kind moved.
- Webb's and the Larsons' geometry reference rows were re-captured
  through the producer with sign-off;
  `testdata/reference-recapture-2026-11-12.txt` says what moved and why.

### Webb in what it is made of

- Webb's mirrors are gold and its sunshield is aluminium, each from the
  metal's published optical constants: gold's are Johnson and Christy's
  measurements, aluminium's are Rakić's model fitted to measurements.
  Until now both were picked colours: a flat gold and a flat grey that
  mirrored nothing.

  `manufacture/webb-surfaces.yaml` names each surface's material and
  finish and says where that was read; a part Webb has not, or a
  material or finish slayer does not know, is refused by name.
- The catalogue's plan gains `studio: true`. Webb's entry is staged in
  space, where a mirror shows the dark; a plan that asks for its studio
  lights a staged entry in the plan's own room, so what it is made of
  can be seen.
- Not right yet. The sun's side of the two hottest shield layers is
  doped silicon over the aluminium, and pink; here it is aluminium. The
  mirror's SiOx overcoat is not drawn. Webb's structure keeps its picked
  dark grey: black Kapton has no optical constants here.

  A mirror seen in a mirror is black, because the tracer follows one
  reflection: the shield's lower layers and a patch of the primary show
  it. And the model's shape is still authored: the bus is on the cold
  side, and there is no tower, instrument module, solar array or
  antenna.

### A studio: a cove, a wooden table and a glass

- `texture.Wood` is sawn timber: a tree's rings, counted out from its
  pith, cut through by whatever faces a board has. A board shows arches
  on its face and rings on its end, and they meet at every edge.
  `swatches.Oak` and `swatches.OakLate` are its two woods.
- Smoke 49, a glass of water on a wooden table in an infinity cove: a
  floor that turns up into a wall with no line, an oak table, and a
  tumbler of clear glass, turned as a potter turns one, most of the way
  full of water.
- **One clear thing may stand inside another.** The tracer knew only the
  air against a thing. A look now carries the clear media it is inside,
  and a surface's two sides are worked out from them: water against
  glass bends by 1.33 over 1.5.

  `thing.Material` gains `Rank`: where two clear things overlap, the
  point is made of the one of the higher rank, so water that runs a
  little way into a glass's wall meets the glass with no gap of air and
  no two faces in one place. A surface that is then no boundary is
  passed straight through and does not cost a bend.

  One clear thing in the air is exactly as it was, and the tracer's own
  tests hold that.
- **The Metal kernel knows it too.** For a morning it did not: the
  tracer's change moved a picture the two are held to agree on,
  `TestTheGPUDrawsAFizzingGlassAsSlayerDoes`, bubbles in a ball of
  water, and the GPU was 0.0028 off the CPU on average and 0.87 at most.

  The kernel now carries what a look is inside, as the tracer does: a
  material's rank goes to it in a spare whole number of the record it
  already had, and the bend loop of `shade` asks what each clear surface
  is to the look, bends at a boundary and goes straight through a
  surface that is none, on its own count.

  That test is 0.00001 off on average. A glass of water with and without
  a rank, and a glass bead under water, are each drawn both ways and
  agree to about a part in ten million. Every test the GPU had passes as
  it did: a clear thing in the air bends and splits by the numbers it
  always did.
- When the water was poured its top surface was a black ellipse: a look
  down onto it wants a fifth bend and the tracer followed four. With
  eight the top is water. Not right in the smoke yet: the glass's shadow
  is too solid, a clear thing blocking a lamp whole.

  And the check judges the smoke not honest, worst 0.023: the grain is
  finer than the terminal's picture, and `Wood` does not yet blur itself
  for a big pixel as other textures here do. Water's index is 1.33 as
  the tracer's tests have it, not yet read from the database.

### The MCRN Larson, landed

- A second kind, `mcrn-larson-landed`: the same saucer with its gear
  down and its stairs out. Three legs, each a strut, a brace and a round
  pad; and one flight of nine steps from the belly disc to the ground,
  built by the stairs constructor from `saucer-landed.yaml`. The ground
  is not booked: it lies where the stairs' foot stands, so the top tread
  meets the belly disc.
- Every family of the gear names its material and its finish, and its
  look is made from the two by `thing.Made`: titanium, weathered, for
  the legs, stringers, rail and posts; aluminium, brushed, for the
  treads.
- The saucer in flight, `mcrn-larson`, keeps its shape: a ship in flight
  has its gear up. Its geometry does not move, but its portholes glow
  now, so its look has.
- The Larson has fourteen lights, each by a name a scene can address:
  `cabin`, the red lamp under the dome; `belly`, a floodlight down from
  the belly disc; and `port-0` to `port-11`, the portholes, which are
  its running lights and whose glass glows. Before this only the cabin
  lamp existed, and no picture had ever shown it.
- Landed, the saucer's origin is the ground under its feet. A scene
  stands a thing's origin on the ground, and the origin was the belly,
  so the legs and stairs were buried and the hull sat on the ground.
- Both Larsons are kinds a set file may place. Neither was on the set
  format's list, so no set file could place one.
- `improv/larson/landed-night.yaml`: the Larson landed at night, lit by
  nothing but its own lights.
- Owed at the merge, and to be agreed first since it re-captures a
  compatibility record: the Larson's rows in `testdata/saucer-reference-
  arm64.txt`, through the reference's producer. The landed kind has none
  yet.

  The flying kind's eight no longer match, because its portholes now
  glow and the record hashes a look's glow: an earlier commit here said
  its records would not move, and that was wrong. Webb's eight rows in
  `testdata/spacecraft-reference-arm64.txt` no longer match either,
  because its looks are now gold and aluminium.

  Until the rows are re-captured
  `TestAuthoredCatalogueMatchesItsGeometryRecords` fails on those
  sixteen, and on nothing else.
- The Larson's own tests were run once when its lights went in, and
  passed. One of them tests less than its name says, found by a reviewer
  on 2026-11-12 and not yet mended: `TestTheTopTreadMeetsTheBellyDisc`
  checks the ground's formula against itself and not where the built
  tread lies.

  The same reviewer found smoke 48's check that lead is black passed for
  anything under two parts in a thousand; it now holds lead to a
  billionth.

### What a material takes from an x-ray beam

- A material can carry its mass attenuation coefficients, mu over rho,
  each at the photon energy its table gives and with the row it was
  read from: `Attenuation`, `Attenuations`, and a material's
  `Attenuating`. A coefficient is answered at an energy a table gives,
  `At`, or for every row in one of celestial's ranges, `Within`;
  nothing is interpolated.
- A material's density can carry its source: `AtDensity` and
  `DensityFrom`.
- `Passes` is the share of a beam that gets through a thickness: e to
  the minus mu over rho, times the density, times the thickness. It is
  derived each time and never stored, and it refuses a material with no
  coefficient at that energy or no density cited.
- Lead and water are materials now, and aluminium has its density: each
  with its coefficient at 60 keV (`FilmEnergy`) from its page of NIST's
  X-Ray Mass Attenuation Coefficients (Hubbell and Seltzer, doi
  10.18434/T4D01F) and its density from that database's tables of
  material constants.

  Only the rows used are quoted; the pages are held by celestial-data's
  nistxray adapter. Through a centimetre at 60 keV, lead passes about 2
  parts in 10^25, aluminium 47% and water 81%.
- Lead's atomic weight, 207.2, is its number over the ratio of number
  to mass in NIST's Table 1.
- `thing.Stopping` is the bridge to the tracer: a material's
  coefficients and density become a `Radiant` that passes, of a band
  whose photon a coefficient was read at, the share one unit of the
  thing passes. A band no row was read at is stopped whole.
- Smoke 48, lead, aluminium and water on an x-ray film: three balls two
  centimetres across in front of an x-ray source, seen at 60 keV. No
  share in it is picked.

### The smoke check draws a smoke's bands

- The check drew only what the eye sees, at a fixed exposure, and never
  read a smoke's `Bands`, `Palette` or `Tone`. A smoke lit only in a
  band, as smoke 48 is, was a black picture both ways, which the check
  compared with itself and called honest.

  It now draws each band and lays it over the visible in false colour,
  in the palette's colour where there is one, through the smoke's tone,
  as the `Smoke` type always said. A smoke with no bands is developed
  exactly as before, pixel for pixel.
- Judged at full size with their bands drawn: smokes 20, 25, 26, 28 and
  48 are honest. **Smokes 21, 31 and 33 are not**: worst 0.031, 0.072
  and 0.418. They were called honest before only because their bands
  were never looked at. Why is not known yet. Smoke 29, which is heavy,
  was not judged.
- `improv/xray`, the stand-in that drew smoke 48's film while the check
  could not, is removed.
- Its three judge tests, the light group's test and the command's
  default test were run once when it went in, and passed.

### The yard built from materials and finishes

- Added `flat`, an eighth finish: gloss nought and satin nought, no
  colour of its own — the material's colour and no sheen at all.
- `painted` is now a pigment coat rather than an eggshell one: gloss
  nought and satin nought, so paint colours and covers whatever it
  meets and does not polish the surface. The colour still travels with
  the paint, in `Painted`.
- The yard's six looks are now made rather than picked: each is
  `Made(materials.ByName(...), thing.Painted(colour))` — steel, ochre,
  white, timber, tyre and window, each a material record with its
  authored formula and nothing cited beyond it, painted in today's
  authored colour.

  The geometry digests did not move: each look keeps its name ("yard
  steel" and so on) and its eight numbers, colour for colour, gloss and
  index still nought.
- Stairs are built by a constructor now — a flight booked in yaml by
  its steps, rise, going and width, its treads, stringers, posts, rail
  and infill of bars or a panel each naming a material and a finish,
  laid out through the same box and rod calls a hand-placed design
  uses — and `access-stairs` is rebuilt by it: the same eighteen parts
  in the same order, and no geometry digest moved.

### The spacecraft metals' optics

- The five spacecraft metals — gold, silver, aluminium, beryllium and
  titanium — now come from the materials package, read out of the
  database rows it commits, and no look moved: every n and k the
  constructors return is what it was, and the geometry records did not
  move.
- Aluminium's blue-band n is corrected to the published row, by
  decision: 0.64439, the row `4.5833e-01 6.4439e-01 5.3994e+00` of
  main/Al/nk/Rakic-BB.yml in the refractiveindex.info database release
  v2026-05-24, in place of the 0.6444 the metals had carried. Every
  other metal value, every band, is unchanged.

### The candidate of 10 november: the music, the trees and a more muscular GPU

This part was written for a v0.1.2 of 10 November that was never
tagged; it ships in this v0.1.2.

Reviewed so far: muscle-weather on 2026-11-09, and the release candidate
at 9d7ba53 by three reviews on 2026-11-10. Nothing else here had a review
on record before those, and "landed" below means merged, not accepted.

### Lights played to music (moonlake)

- Added `cueshow`, the cue compiler: a score (the track's measured beat
  grid and transcribed notes) and a cue sheet written in bars compile
  into a moment's light state as key=value lines. `lightshow` run with
  `CUES` obeys them; without it, it free-runs as before. Editing the
  cue sheet is how the show changes; nothing recompiles. Ten tests,
  one end to end.
- Added `metronome`, the score checked by eye and ear: raw frames to
  ffmpeg with the song underneath, a flash on each measured beat and a
  band for each cue as it fires.
- Added the moonlake improv tools, each its own small program:
  `seawater`, `seamatte`, `mistlake`, `mirrorlake`, `lightshow`,
  `passes`, `pfmstat` and `scalepfm`; `sets/moonlake.yaml` is the set.
  OPERATION.md gains the music heading; `improv/moonlake/README.md`
  is the worked example, with every flag and variable the tools read.
- Added hillside improv flags (`-lake`, `-lakeglow`, `-moon`,
  `-moonglow`, `-giants`, `-close`, `-closeglow`). These are scene
  content; the set says them under a `fantasy` block (see "One render
  library", below), and the flags still work.
- `make_score.py`, the score's generator, remains outside the
  repository; the README records where it is and how the score was
  pulled from the song. Bringing or porting it is still owed.
- moonlake stages with no flag: its default of 3,117,848 kept faces is
  inside the memory budget that `-faces` defaults to. Its improv flags
  such as `-giants` and `-close` can still need `-faces` raised.

### The trees

- Added `manufacture.Taller`: a whorled tree grown taller rather than
  magnified - the trunk taller and thicker with more whorls, branches
  as long as the tree is tall, every branch and needle its own size.
- Added `manufacture.Branched`: a whorled tree whose branches carry
  side branches of their own; a grown tree's limbs flow thicker.
  Today's trees are unchanged, face for face.

### The GPU, more muscular

Stage 0, stage 1, stage 4 and part of stage 2 landed.

- Stage 0, nothing paid twice while its inputs are unchanged: one
  compile per distinct kernel source through a shared cache; Grid on
  the streamed band path, one copy per input, drawing a band ahead of
  the one being read; a grid stream kept between pictures updating
  what changed; crossing arrays sized to the scene's own volume count
  under a 256 ceiling, replacing the fixed 32-volume budget.
- Stage 1, refraction: a clear surface bends the ray by Snell's law in
  trace and the kernel alike, held to what the kernel can unroll.
  Mirrors do not refract, bent legs do not mirror again, and past the
  critical angle the bend is the reflection.
- Stage 2, in part: `metal.WaterLibrary` (Quan-Fry, Fresnel, Cox-Munk,
  Smith, every sourced number passed in so sources.yaml stays the one
  ledger); `shape.HeightField`; and the kernel marching height fields,
  water and ground alike, against the tracer at a stated tolerance.
  The cascade packing and resolved-variance shading remain open.
- Stage 3 groundwork: titan's made ground hangs on grissom's
  whole-number corner names instead of float64 bit patterns, so a GPU
  refining the same ground derives the same moves the CPU does. This
  changed what ground a seed makes. The celestial pin is read by an
  absolute path in `go.mod`, so the build needs a machine that has the
  directory named in `go.mod` until the pin is replaced through the proxy.
- Stage 4: `medium.Fizz`, the haze of microbubbles over something
  dissolving, scattering light the way a whitecap's foam does.

### Weather, lighting and performance (a checkpoint)

- Bounded current-frame incident-sky lighting prepared on the GPU and
  shared among media; normalized sky illumination for painted media on
  CPU and Metal; projected specimen extent choosing island foliage
  detail. A matched populated 720p scene traces in about one second
  against six seconds of direct tracing; whole-frame gains are smaller
  and recorded, not generalized.

  The figures are as recorded on 2026-11-10 in
  doc/model/sky/volume-environment-lighting.md; no command in the repository
  reproduces them and they were not rerun.
- The same 4K scene still reaches its 150,000-instance allowance
  before GPU rendering begins. Vegetation preparation, grouping and
  residency remain active work toward the 4K film.

### Doors, names and typed quantities

- `scene/bodies` is behind constructors: `NewBody` checks a body's
  core and hangs its parts, and every part - ground, gas, air, clouds,
  cities, aurora, rings, disc, jets, flare, coma, tail, plume, horizon,
  moon - is made by its own constructor. Every reader documents its
  unit.

  Of the eighteen constructors in `parts.go`, fifteen make parts;
  `NewShell`, `NewAuroraColours` and `NewFineness` make values that
  parts hold. Each refuses an argument that is not a finite number.
  `NewAuroraColours` only holds three colours, and `NewAurora` checks
  them.

  `NewBody` and `With` refuse a nil part and a part that did not come
  from its constructor, so `bodies.Gas{}` cannot be hung on a body.
  `With` returns an error, `Aim` is the value verb `Aimed`, `Tilting`
  sets a tilt without the day, and a copy of a body owns its moons,
  tails and plumes. `Binary` makes the checks `Place` makes.
- Shots adjust by verbs (`With`, `WithoutMoons`, `Resized` and kin)
  instead of reaching into fields. The templates propagate errors;
  `template.Named` and `stage/build.go` stop swallowing them.
- Constructor parameters are typed quantities, so a call site reads as
  a sentence and a length cannot stand where an angle or a share goes,
  inside the part constructors: measure's lengths, angles and kelvin;
  `maths.Portion`, where `Percent(50)` is half and an amount that reads
  as a fraction is refused with the fix in the complaint; `Loss` for
  extinctions per kilometre.

  `Omega`, `Binary`'s distance and the template helpers take typed
  quantities too. `Body.Spinning` takes a plain number, because a
  spin is signed, and the function `Stand` takes world units.

  Two arguments of one kind can still be swapped: a disc's inner and
  outer edges are both lengths.
- `bodies.Span` holds kilometres exactly as written: a trip through
  measure's natural units costs a last digit, which the worked halves
  and quarters cannot pay.
- `maths/hexes` speaks its own vocabulary - along and across, column
  and row, side and steps - and its value types carry the value vow
  maths already uses, rather than doors that would re-say their
  documented zero readings.

### The catalogue

- Added the stage lights to the manufactory's book: seven lasers and a
  strobe, with their menu rows and sources, so the catalogue again
  holds every kind the manufactory makes - the two-way check is a
  test, and `game run catalogue-render` draws all 87.
- Added `catalogue pdf`: a finished book composed into one PDF to
  send, a cover and four specimens a page, refused while the book
  holds pending or failed cards. `game run catalogue-pdf` is the short
  form; doc/browsable-catalogue.md says the rest.

### One render library, gas in the kernel, Melancholia (10 and 11 november)

Merged on `night/integration` and `11-11-melancholia`; reviewed by the
session that wrote it and by agents it briefed, not yet by anyone else.

- `hillside` is a library: `hillside.Run` stages and draws a set file.
  `cmd/hillside`, `slayer render` and `azazel/engine` are thin callers of
  it. A set's `world` half and its terrain half stage into one world.
- Added the set's `fantasy` block: `lake`, `lakeglow`, `moon`, `moonglow`,
  `giants`, `close` and `closeglow`, the hillside scene flags of the same
  names, each with its flag's type. The block states what a scene does
  that the physics does not say, and the render prints one line for each
  key. A flag given on the command line stands over its key, and the line
  says so. The flags still work; celestial is unchanged.
- `render/trace` is deleted; `trace` is the only CPU tracer. Scenes
  written for the old tracer have their lamps scaled by pi. Six smokes
  with one sun on both a matte surface and a volume (10, 11, 16, 19, 24,
  38) do not match their old pictures; the brief lists them for review.
- The Metal kernel draws gas: `gas.Optical` volumes, ring slabs asked in
  closed form, and orbital's wake. Orbital and Melancholia draw on Metal.
  The tolerances against the CPU are stated beside each test.
- The face budget is in bytes: 5 GB at a measured 1,300 bytes a kept
  face. Melancholia stages with no flag.
- `planet.Face.Within` is 7 to 8 times cheaper with every bit kept, and
  makes nothing on the heap for each point.
- The tree cache (`SLAYER_TREE_CACHE`) and striped lens rays are in.
- Melancholia's fifteen fires are recipes; the legacy `alight` form is
  gone from the set. A kind is refused in a sequence when it gives lamps
  sampled at construction, not for its name. The recipe lamps number 402
  against 422; the bonfire's brightness is within its flame seed's spread.
- Added `planet.Chart`: a face painted once onto a grid, a tile at a time
  as rays land, and read between its points. On Metal a planet with a
  flow is drawn from a chart with two points to a pixel unless the set's
  planet says `chart:`. `chart: 0` works the face out for every ray, and
  the CPU always does.
- The chart changes Melancholia's Metal picture. At 1024 wide and 16
  rays it is 0.45% of mean light from the uncharted one, and the render
  took 4m03s against 5m51s on a loaded machine.
- Added `planet.Face.Laid` and `planet.GridFlow`: a face with a grid's
  weather laid out as tables a renderer can paint from. Nothing reads
  them yet but their test.
- A sequence draws in sections. A frame wider than 320 pixels is split
  into sections 64 pixels square; the next frame keeps each section that
  cannot have changed and draws the rest (`trace.SampledEach`).
- A section is kept when nothing in the world changed, or when all its
  rays can meet is the same sky and bodies that show only their own
  light, have not moved and are not painted by a texture that moves. A
  moved camera, a lens rig or a world whose rays bend, and every section
  is drawn again.
- On the CPU the frame made this way is the frame drawn whole in every
  bit, by test. On Metal a frame is kept whole or drawn whole: Metal
  draws no part of a frame yet.
- A set's film says `sections: {over, size, keep}`; `keep: false` draws
  every section of every frame, to check the kept ones against. Both
  schemas and `doc/sets.md` have it.
- Added the `section` package: it splits a frame, says from a body's
  bounds which sections the body can show in with no ray traced, and
  says which sections a change between two frames keeps.
- A film's `sections` may say `drift`. With a drift, a section with a
  steady volume in sight is kept when the lamps that changed bring the
  volume no more than that share of what the steady lamps bring, and
  nothing that changed could shadow it. Tested against whole frames: no
  kept section is further off than the drift times its brightest pixel.
- Things and volumes are matched between frames by identity, so sparks
  added each frame do not stop the rest being kept.
- A tester's tests of sections found four defects, now fixed. A
  section's sight is found from every pixel's ray, not nine: it missed
  bodies through a wide aperture and near a half turn. A changed lamp's
  light on a volume is bounded by what the lamp says it sends at most
  (`Stands`, `AtMost` on the point, ball and spot lamps), not by asking
  it at ten points.
- A changed lamp that does not say where it stands, or that stands in
  the volume's box, keeps nothing under any drift. Worlds that differ in
  their pixel's width or how volumes are lit keep nothing.
- On a set with terrain no section is kept yet: the terrain is one lit
  body whose bounds cover the whole frame. The bounds test is too coarse
  for it; a first-hit pass is needed.
- Not done for sections: a single frame is not drawn in sections; no
  section is kept on disk between runs; a lit surface in a section's
  sight (the ground by a fire) always redraws it; Metal draws no part of
  a frame.
- A hole built with a retrograde spin is drawn: celestial's hole of that
  spin's size, turned over, as celestial's own comment says to. A field
  celestial refuses is now refused by `trace` by name; it used to vanish.
  The Metal path has not been read for the same fault.
- A world-only set that gives no size draws at 320 by 200 with 2 rays
  (it was 1280 by 800).
- `slayer render` takes `--width`, `--height` and `--rays`, in
  puzzlemouth's form, and refuses `-w`, `-h` and `-n`. `cmd/hillside`
  keeps its short flags.
- A set's terrain and its moon face are read from the shelf and never
  downloaded unasked. A staging that finds one absent fails with one
  error naming the dataset, the path looked at and `--fetch-terrain`.
  Every shelf read in `hillside` goes through `pinnedAssetAt`.
- `slayer render` and `hillside` take `--fetch-terrain` (fetch what the
  shelf lacks, check it against `sources.yaml`, then draw),
  `--refresh-terrain` (fetch again, replace a file only with a good one,
  say what changed) and `--check-terrain` (download nothing, compare the
  shelf with `sources.yaml` and the server's size, draw nothing).
- The Kilauea dem's one member, `kil_2019dem/kil_2019dem.tif`, is pinned
  in `sources.yaml` under `unpack`, and unpacked to `unpacked/` by
  `sources fetch` and `--fetch-terrain`. Staging holds it to that pin.
- celestial-data has no terrain or Moon adapter yet, so these datasets
  still come from `sources.yaml`. `sources.Origin` is the seam an adapter
  fits. 
- Smokes are judged by group and can be judged small: `slayer smokes
  check` and `slayer smokes checksmall`, each taking group names or
  smoke numbers, with `smokecheck` taking the same. The groups are light,
  worlds, lens, energy, gas, holes and earth. The judging is in
  `render/smokejudge`; the old `smoke` verb is gone.
- `-k` defaults to each smoke's own fineness. Small draws the terminal at
  180 by 75 with at most 3 rays a side, and skips smoke 6 by name. The
  test's guard on how much was compared is a quarter at small size; the
  test says why.
- The tests judge the four heavy smokes (29, 35, 36, 37) small. At full
  size they pushed the package past its ten minutes in the full sweep,
  so full size is judged when `SLAYER_SMOKES_HEAVY` is set or by
  `slayer smokes check 29 35 36 37`. OPERATION.md says to do so before a
  release.
- hillside refuses an argument that is no flag, by name. A set's path
  given without `-set` used to be ignored, with every flag after it, and
  the default hillside drawn.
- Smokes 40 to 47 draw capabilities nothing drew: four atmospheres (40),
  a laser in haze (41), a hill beside a closed solid (42), a glass fizzing
  (43), the earth by night from a picture of its lights (44), three planets
  on a track of the caller's (45), a baked puff beside the exact one (46)
  and a stage lit by ninjafilm's lamps (47). None is heavy.
- Melancholia's fire is from the fire support cookbook. The bonfire is
  the night wood fire of `doc/fire-night.yaml` sized to the pyre: 24
  flames with hot tongues at 1900 K, sodium's lines, sparks and smoke.
  The burning trees are the tree fire. The fire's heart shows white at
  the giant's exposure. The first recipes, made on 11 november from the
  old kind's numbers, drew one soft orange flame and are gone.
- `sets/melancholia.yaml` says `renderer: gpu-native`. As written it
  draws at 2048 by 1501 with 16 rays in 81 s (build 13 s, render 68 s),
  7.4 GB at its peak, on a machine at load 2.6; on 10 november it took
  about 112 s on the kernel's own traversal.
- `sets/kilauea-iki-forest.yaml` and `sets/moonlake.yaml` say
  `renderer: gpu-native`, each within 0.08% of mean light of `-gpu`. Not
  so for `kilauea-iki` (0.3% off, brighter in its fire),
  `kilauea-iki-moonrise` (0.2% off) and `planetary-turbidity` (no
  meshes). A test draws each set that says it, small.
- `cmd/lightbox` is removed.
- `hexes.Tile.I` and `J` are `Column` and `Row`; `hexes.Sphere.N` is
  `Splits`.
- Fixed a hang in `renderer: gpu-native`: one shadow ray from Melancholia's
  far planet, 2.4e8 m off, never came back from the hardware query. The
  kernel now clips each native query to the sphere round the standings,
  a header field. At 1024 and 2048 wide with 4 rays a side it draws in
  44 s and 82 s, in 5 to 7 GB; the 1024 picture is within 0.01% of mean
  light of the plain `-gpu` one.
- A wait on the GPU gives up after 60 s (`metal.Kernel.SetLimit`; the
  longest command measured was 1.2 s) with an error naming the kernel and
  rows. The device may stay busy, so that kernel is not used again. A
  band drawn ahead that fails is now an error. An empty input is bound as
  zeros as long as the kernel declares.
- Known and open: the full suite needs more than the default ten minutes
  in `cmd/smokecheck`; ring brightness depends on `-n` on both renderers;
  a set path given without `-set` is ignored.
- The set reader takes schema version 2: one reader, which checks a file
  against the schema it names. Version 2 now keeps every kind version 1
  has, and a test compares the two schemas' word lists as well as keys.
- Read from version 2: `setting`, `date`, `frame`, `anchor`, `globe`,
  `sky`, `film.fps`; the kinds `point`, `star`, `lantern`,
  `culture-orbital` and `nebula` with their keys; a thing's `place`,
  `around`, `orbit`, `attitude` and `eye`; a camera's `moves`, `duration`,
  instrument `eye` and `location.relative`; an atmosphere over the world.
- The four sets `corona`, `orbital-and-lantern`, `webb-looking-out` and
  `keyhole-to-ground` read. `hillside` refuses each by name before it
  stages, with the file, the key, its place and that it is read and not
  yet drawn. Still to be drawn: all of the above; a space scene, camera
  moves and the star's disc, limb and corona come first.

## v0.1.1 09 november

- Separated grounded specimen screen extent from projected displacement error
  when choosing island foliage detail. Visibility keeps conservative source
  bounds; thresholds and instance limits remain unchanged. Independent pinhole
  fixtures check the new extent query. Larger-scene and temporal acceptance
  remain separate from those geometry controls.

- Added optional bounded native preparation of incident sky light. Current-frame
  grids share the source among media, interpolate inside their fixed domain and
  blend to direct integration at its boundary. Density, opacity and explicit
  lamps remain direct. Native controls cover source updates, fallback, float
  coordinate refusals and a small interpolation study. Full-scene accuracy and
  preparation-plus-trace performance remain under review.

- Added opt-in normalized isotropic sky scattering for painted media on CPU
  and Metal, including geometry shadows and medium transmission. Island YAML
  selects the model and bounded angular sample count. The lamp normalization
  changes only in the selected mode; emission and legacy inputs retain their
  earlier response. Independent small native controls pass. Full-scene quality
  and the cost of direct per-step sky queries remain under investigation.

This is the consolidated change inventory since `2a4d86d`, on the working
branch `dist/2026-11-09`. It includes work also summarized
in the dated release notes below. Drafts and missing integration are called
out where they belong; this inventory is not a fresh test or release verdict.

### Camera travel, sequences and demos

- Added optional bounded terrain transitions for the island sequence. A common
  refinement blends source-grounded endpoint meshes over scene time; unchanged
  selections reuse geometry without repeating normal samples. Native moving
  and held-view controls support the local improvement; general temporal,
  normal/shadow-lift and high-resolution acceptance remain open.
- Added optional continuous coordinate interpolation to island tracks, with
  shared waypoint velocities and a fixed-target 24 fps example. Legacy segment
  easing remains the default. A native 120-frame comparison crosses the old
  stop waypoint; terrain LOD flicker remains a separate unresolved defect.
- Added an island-sequence draft with geographic camera/target keyframes,
  angular zoom and separate scene/playback clocks. Source rasters, native
  height indices and bounded prototype geometry remain open across frames;
  view meshes and GPU resources are rebuilt. Each frame records its exact
  effective scene, hashes and costs. This is authored geographic travel,
  not an orbital solution or certified obstacle-avoidance path.
- Verified a first native 60-frame, 320 by 180 ascent through a one-hour
  scene clock to 300 km viewing height, encoded as ten seconds at six fps.
  Frame/source hashes and repeated tree identities were checked. Visible
  terrain faceting, hard authored colour bands, wave water and instrument
  lookdown remain open; this is a choreography study, not the final shot.
- Added the `camera` package: checked constant-speed travel, timed moves,
  linear or smooth easing, holds, continuous joins and frame-time sampling.
  Paths refuse invalid coordinates, timing and crossings of the look target.
- Added a look target per move through `Move.Looking`, including moving
  targets and pans during holds. Position and look joins are both checked;
  these targets are scene coordinates, not object-relative flight planning.
- Added optional angular zoom, independent of travel, with linear or smooth
  easing and exact held endpoints. Existing plans keep their fixed lens.
- Added hyperlapse `scene-duration`, separate from playback `duration`.
  Camera speeds, fire and prescribed weather use scene time; frame records
  retain their actual scene timestamps. This does not animate fixed Sun or
  Moon directions from an ephemeris. See [camera motion](doc/camera-motion.md).
- Added Hillside's Pzm `sequence` command and bundled JSON Schema. It retains
  scene construction between frames, accepts terrain scenes or numbered
  smokes, and supports camera plans, dry runs and resumable numbered PNGs.
- Sequence manifests identify scene, plan, executable and referenced input
  bytes, including terrain and smoke assets. Resume verifies real files,
  frame hashes and timestamps; changed or missing inputs cannot silently
  reuse an earlier frame. Failed preparation does not publish completion.
- Added fast lossless `SequencePNG` and `SequencePNGHash` output. Frames are
  encoded before atomic replacement; the digest describes the bytes written.
  This trades larger files for cheaper compression without changing pixels.
- Added `game run demos` and `game run demo N`, with stable smoke selectors
  and orbital, swarm, ring, hillside, moonrise, house and camera previews.
  Defaults and sample budgets live in a checked menu. Optional terminal
  output keeps the PNG and uses the existing sextant renderer.
- Demo commands build their actual scene executable and report outputs under
  `out/demos`. Missing data is a refusal, not a successful blank picture.
  Argument forwarding needs a suitable Game build; private review dependency
  pins still limit the fresh-checkout experience. A broader preview/data/cost
  guide remains open. See [demos](doc/demos.md).

### The manufactory and its specimen book

- Added `hull`, `clumps`, `quick` and `demo` complexity controls, named YAML
  construction recipes and shared geometry. Detail changes representation;
  instrument apertures and declared physical envelopes stay fixed.
- Added a native-Metal specimen catalogue with local search, family/detail
  filters, comparison views, observatory cutaways and source notes. Each
  view records its binary identity, inputs, bounds, stored faces, GPU timings
  and native query counts. Pending and failed views stay visible in a partial
  book. See [the specimen book](doc/browsable-catalogue.md).
- Catalogue runs refuse unavailable GPUs, unsupported details, excessive
  sample/geometry budgets and existing output destinations. A native image
  records that view's execution; it does not certify every kind or establish
  CPU agreement. The book covers named kinds, not all scene recipes.
- Corrected loose-shoot catalogue orientation and improved specimen sampling
  and the uniform backdrop. Added viewing headings/elevations for useful
  instrument views without changing the manufactured object.
- Embedded the supplied light and dark Miami artwork. Grissom selects its
  native application icon by system appearance; the catalogue includes both
  favicons. Miami's scenery, typesetting and HUD remain design references,
  with their unimplemented work tracked separately.
- Added opaque `manufacture.Kind` and `AttachedLight` aliases, owned local
  light descriptions and `PlaceLights`. Placement caches can retain lights
  without keeping a specimen's construction geometry alive.
- **Go API change:** specimen `Lights(placement)` now returns a light list
  and an error. Callers must handle invalid placements. `Things` and assembly
  paths also propagate placement/construction failures without partial goods.
- Hillside's old count flags retain their original kinds. New kinds enter
  through recipes and YAML; this does not expand the legacy flag catalogue.

### Trees, brush and ecosystems

- Added optional spherical cloud layers with direct CPU/Metal density
  evaluation and separate camera/shadow intervals for both shell legs. They
  continue offshore without the local mist bank's oval boundary. Authored
  weather is not a forecast or a planetary multiple-scattering atmosphere.
- Regional decks can use broader footprints and separate weather patch size
  from vertical depth. Existing omitted-field appearance remains available;
  the broad planar studies exposed an oval boundary and remain diagnostic.
- Added an optional bounded cache for immutable mist floor grids, keyed by
  source projection parameters and the fixed world pose. Weather density still
  advances and rebuilds per frame. Records expose builds, reuse, evictions,
  payload bytes and source queries; zero keeps uncached construction.
- Added optional per-material overhead-area fitting for distant island crowns,
  using the original clump geometry and an explicit sampling grid. Records
  retain the source/before/after areas, scales and unresolved cases; matching
  resolution enters the prototype cache key. This display approximation keeps
  height and visibility bounds and does not certify directional transport.
- Added an optional distant crown representation derived from each seeded clump
  specimen's material and occupied height/quadrant bounds. The woodland example
  keeps geometry farther away. Optional overhead-area quadrature and a
  documented overlap approximation replace the assumption of full canopy cover;
  both the sample work and estimated coverage enter render records. Candidate
  bounds reuse region height envelopes before individual height reads.

  Moving appearance and directional transport remain under review.
- Added optional hierarchical region assessment before root enumeration in
  island forests. Distant supports use authored canopy appearance; measured
  prototype envelopes, source-height bounds and shared work limits govern
  nearer cells. Added stable density/colour thinning at region edges and a
  wider woodland example. Moving-view and resource inspection remain open.
- Added an island-site draft with source-grounded equipment and seeded trees,
  projected-size detail selection, authored aggregate landcover and regional
  prescribed mist. A bounded native height index tightens refinement priority.
  Camera-relative placement shares the island frame; terrain datum conversion,
  temporal residency and inspected moving transitions remain open. See
  [the sourced site study](doc/island-scene.md).
- Indexed selected terrain edges by lattice line instead of scanning every
  leaf at every vertex. Explicit island command ceilings allow denser studies;
  their cell-span targets still report when quality is limited by the budget.
- Added optional authored elliptical mist-bank edge fades after an overview
  exposed rectangular clipping. Zero fade retains the original deck support.
- Added an optional checked secondary-ray reference length. Its zero value
  preserves the geometry-derived default; explicit planetary scenes can pick
  a local base without changing the shared CPU/GPU offset multiplier or the
  point-magnitude contribution. This is a heuristic, not an error certificate.
- Added coast redwoods, giant sequoias and their separate shoot specimens.
  Recursive foliage uses physical needles or scales and bounded shared shoot
  prototypes on CPU and GPU. Construction notes retain botanical dimensions,
  algorithm references and authored choices. See [conifer foliage](doc/model/vegetation/conifer-foliage.md).
- Drafted physical recursive shoots for the named spruce and Norway spruce
  entries while retaining their legacy scaffold/reference constructors.
  Foliage carriers are identified by role, including spruce without hanging
  branchlets; physical leaf size is independent of tree scale.
- Drafted `valley-oak`, `alder`, `poplar`, `manzanita`, `chaparral-brush`
  and `joshua-tree`, with distinct forking/leader/multistem/rosette habits
  and closed leaf meshes. Saguaro has separate pleated columns, curved arms,
  rounded caps and shared spine geometry. These are authored family recipes.
- Added named summer, autumn and winter recipes through `WithSeason` and
  YAML. Deciduous winter removes blades while retaining wood and the leaf-on
  reserved envelope; evergreen foliage remains. These are discrete authored
  states, not simulated phenology. See [vegetation families](doc/model/vegetation/vegetation-families.md).
- Added bounded spatial populations in `scene/biome`, separate from the
  older top-level `biome`. Region/seed/cell/ordinal identities and independent
  draws keep candidate positions, recipe, geometry seed and heading stable
  across overlapping queries. Query boundaries use half-open ownership.
- Added local `scene.ecosystems` mixtures, density and elevation filters,
  exclusions, prototype variety, detail and optional shared atmosphere.
  Regions share one preparation work allowance; exhaustion returns an error
  rather than dropping later regions. See [regional ecosystems](doc/model/vegetation/regional-ecosystems.md).
- Hillside mixed populations still use the cropped planar terrain stage. Final ground
  placement and filtering can change with the crop. Whole-world residency,
  aggregate distant canopy, projected-size vegetation detail and inspected
  mixed-biome scenes remain open; the new plant drafts are not all GPU-accepted.

### Observatory instruments and working sites

- Added a configurable optical observatory: slit dome, mount, truss and
  segmented or monolithic primary. Added Palomar, Keck I/II and Subaru
  scenery families with separate source dimensions and authored supports.
- Added Rubin's survey optical arrangement, shared primary/tertiary backing,
  annular secondary and camera housing. Its facility now has a faceted
  enclosure, base and tiered service building, doors and a separation joint.
- Added ELT scenery with a nominal 39 m primary, 798 installed panels and
  five mirror roles. The thin-support CPU/Metal cutaway discrepancy was
  resolved by the ordinary triangle-intersection repair below. Added draft
  OWL open-frame scenery and an independently placed roll-away shelter, with
  shared component instances and connected structural attachments.
- Added Griffith's rotunda, wings, rear planetarium and east refractor with
  a source-sized 12-inch objective. The west solar instrument is a closed
  roof proxy; none of these buildings is an engineering replica.
- Added Spitzer, Hubble and Webb spacecraft templates and checked custom
  apertures. Webb has 18 primary panels and five shield layers. These are
  ordinary scenery meshes, not compound optical prescriptions or orbits.
  See [space observatories](doc/model/spacecraft/space-observatories.md).
- Added Maunakea families `cfht`, `gemini-north`, `irtf`, `uh-88`, `ukirt`,
  `jcmt`, `sma-antenna`, `sma-array` and `vlba-maunakea`, alongside Keck and
  Subaru. Shared dish/array components preserve prototypes without expansion.
- Added Haleakala families `panstarrs-1`, `panstarrs-2`, `faulkes-north`,
  `dkist`, `atlas-haleakala`, `tlrs-4`, `solarc`, `mees-solar`, `aeos`,
  `mssc-1-6m`, `mssc-twin-1-2m`, `geodss` and `geodss-site`. Source notes
  distinguish current, ended and removed facilities, nominal apertures and
  picked instrument proxies. See [Hawaiian observatories](doc/model/observatory/hawaiian-observatories.md).
- Added the personal telescopes `dobsonian-36`, `apo-refractor-5` and `sct-24`, with their
  mounts, bases and characteristic structure at the requested apertures.
  Their opaque objectives remain display proxies.
- Added fifteen reusable yard kinds: mobile crane, mirror gantry, scaffold
  tower, service truck, utility pickup, equipment trailer, shipping crate,
  equipment cabinet, generator, cooling unit, access stairs, work platform,
  handrail, cable tray and weather mast. Their dimensions and parked poses
  are authored. See [yard equipment](doc/model/observatory/yard-equipment.md).
- Added optional height above terrain and explicit placement headings,
  retained by relative camera and named launch placements. Added golden-hour
  working-site YAML and summit/yard/Moon study inputs. These include access
  lanes, equipment, personal telescopes, stones and vegetation; a study input
  alone is not a completed render.
- Broader optical/OWL acceptance, general ALMA/SKA recipes, radomes,
  CORONA reconnaissance scenery, gravitational-wave instruments and the flyby
  remain open.

### Guide-star light, mist and the night sky

- Added finite Gaussian outgoing beams to CPU and Metal: launch radius,
  geometric divergence, axial reach, wavelength and display strength.
  Spectral coordinates survive observer conversion. Beams appear through
  scattering, without an emissive skin in vacuum.
- Added named common boresights and gnomonic sky-tangent offsets in arcseconds.
  Existing explicit pointing still works. The four-beam examples replace
  degree-scale splay with a cited GALACSI pattern; launcher positions remain
  distinct while their axes share the same pointing frame.
- Added visible guide-star launch tubes aligned with resolved beam axes and
  exits. Sodium-layer focus, finite-distance parallax, fluorescence and an
  adaptive-optics loop are not supplied by these outgoing beams.
- Added bounded beam-aware volume sampling on CPU and GPU. Samples refine
  near conservative beam intervals while Gaussian tails retain ordinary
  integration; the bounds do not cut the light off. See [guide stars](doc/model/observatory/guide-stars.md).
- Added prescribed grove mist over canopy footprints and regional mist over
  clearings. Overlapping atmosphere layers can combine terrain-following
  weather, level cloud decks and thinner upper air, clipped by the ground.
  Extinction, scattering, wind, depth and coverage remain explicit controls.
- Retained redwood transpiration and fog research beside the atmosphere
  recipes, with model limits. Tree count does not produce a measured water
  flux; these fields do not simulate condensation or transported moisture.
- Fixed the visible Moon blocking its own light. Distant nonreflecting
  emitters no longer enlarge local secondary-ray offsets, and pure GPU
  emission skips diffuse lighting queries.
- Corrected three Moon-only night inputs that also supplied warm solar
  twilight. Added independent surface and occluded-mist direction references
  plus scene-intent guards. **Light-1 remains open:** surfaces sample sky
  illumination, while painted mist scatters explicit lamps.

### Fire, smoke, sparks and fuel

- Added composite `flame.Field` sources with independent burn windows,
  fades and additive transport. A checked `manufacture.Burn` recipe creates
  single sources, seeded clusters or lines independently of fuel geometry.
- Added unit-bearing YAML fire controls for layout, temperature, composition,
  smoke, sparks and finite light cells. Spectral emission combines continuum
  and lines; sodium references and authored powers remain distinct. Hot
  tongues and soot detail are authored appearance controls.
- Added repeatable `embers` firebrands with seeded birth IDs, prescribed
  wind/loft, linear drag, gravity and cooling. Living-particle and aggregate
  spark budgets bound work, including distant-time release queries.
- Added `firefront` stand recipes for prescribed ignition ages in bounded
  spatial groups, smooth burnout and shared smoke. These schedule effects;
  they do not predict spread or consume tree geometry.
- Added the CPU/Metal `fuelbed` surface heat/fuel model after Mandel et al.,
  with explicit timestep/stability checks, retained state, rewind and owned
  snapshots. Woodland/Moon and overhead study scenes distinguish this model
  from the earlier prescribed-front film.
- Added optional `NewAdvected`/`NewMetalAdvected` heat transport and matching
  `heat-transport` YAML. Joint diffusion/cooling/advection bounds and encoded
  weight checks refuse invalid steps. Ambient inflow and fuel staying put
  are explicit; the supplied velocity is not coupled atmospheric wind.
  Reacting CPU/Metal acceptance and spread studies remain open. See
  [heat transport](doc/model/fire/fire-heat-transport.md).
- Added finite isotropic volume lights in `emit`, with ball-averaged falloff
  held to independent ray quadrature. Composite flame fields and their
  finite lights prepare through Metal; shared thermal palettes avoid
  rebuilding identical source tables.
- Added explicit cached GPU smoke lighting, recomputed for changing frame
  lights. Custom paint/emission retain direct evaluation; unsupported cached
  rig use is refused. This is an approximation with recorded image budgets,
  not exact transmission reuse or a persistent scene cache.
- Crown ignition, moisture, slope feedback, firebrand spotting, transported
  burn history and coupled smoke remain open. See [fire recipes](doc/model/fire/fire-recipes.md)
  and the separate [surface-fuel model](doc/model/fire/fire-fuel-design.md).

### GPU traversal, preparation and readback

- Track the originating analytic sphere through outgoing shadow, skylight
  and mirror queries. A convex sphere cannot intersect its own outward ray;
  excluding that primitive avoids false planetary self-hits without raising
  every object's offset. Inward rays and other occluders retain their tests.
  Matched native ocean and negative-sun-altitude controls support the repair;
  general planet-scale intersection accuracy remains unproved.
- Checked pinhole pointers now use the GPU-generated camera-ray path, like
  pinhole values. The `film.PinholeOf` constructor no longer accidentally
  selects full CPU ray generation and upload through its pointer result.
- Added explicit `gpu-native-shadows` and `gpu-native` modes alongside
  software traversal. Nested Metal acceleration structures retain shared
  meshes/groups, instance/material identities and clear/opaque masks.
  Native ray tracing requires supported macOS/Metal hardware; unavailable
  backends and unsupported scenes are reported rather than relabelled.
- Native primary candidates are refined with Slayer's predicate; refused
  candidates use software traversal and counted fallbacks. Native shadow
  candidates now receive the ordinary-mesh check too, with a full software
  shadow query after rejection rather than assuming the ray is clear.
- Stabilized thin-triangle intersections by translating/shearing into the
  ray frame and using compensated edge determinants. This fixes the ELT
  cutaway and scaffold self-shadow witnesses without a larger ray bias or
  looser image tolerance. It does not claim the paper's full double-fallback
  watertight guarantee. See [triangle precision](doc/triangle-precision.md).
- Added CPU/GPU shared mesh-group hierarchies and direct hit normals, avoiding
  expanded foliage and discarded normal searches. Scaled/group intersections
  retain world ray windows. Degenerate triangles and coincident dome-pole
  corners are rejected before their edges or rounded area can create faces.
- Added `gpu.Profile` stage timings, logical sample/input bytes, peak host
  readback-band bytes and native query/fallback counts. Failed bake/query
  paths preserve spent work and distinguish failure from a successful miss.
- Added `Kernel.GridBands` and incremental pixel finishing to the tracer.
  One reusable host sample band replaces the full raw-sample result array;
  global row order, per-pixel summation, coverage, nearest depth and counters
  survive band boundaries. Finishing respects the Go CPU allowance. The
  full-array `Grid` API remains available.
- Streamed flame density/emission, wispy density and smoke-light bands now
  write into reserved packed scene ranges. Writers check lengths, ordering
  and reservations; incomplete output is not a completed field.
- Replaced per-record named-field packing with ABI-aware row plans and final
  capacity reservations. Dropped duplicate construction arrays after their
  consumers finish and avoided whole-input temporary C copies at synchronous
  Metal copying calls. Kernel function switches retain existing resources.
- Added host-only `render/emptyspace` occupancy masks, fingerprints, packet
  bounds and certified sample prefixes. Interpolation halos and independent
  emission count; exterior queries and exhausted proof budgets are unknown.
  **No renderer uses these skips yet.** A pilot ray's miss proves nothing
  about its neighbours.
- Partial stream cleanup, native size narrowing and preallocation limits are
  explicit. Host finishing has focused evidence; matched device fields,
  lifetimes, moving views and whole-process memory/timing still need checks.
  These preparation changes do not establish lower RSS or an animation speedup.

### Terrain sources, projected detail and world coordinates

- Added optional source-height shading-normal stencils with explicit angular
  steps, bounded normal records, source-halo refusals and query counts. Added
  authored smooth transitions between landcover height colours. Defaults keep
  flat shading and stepped colours; these are appearance approximations, not
  terrain geometry or ecological accuracy guarantees.
- Added a geographic bilinear sampler, stripped float32 TIFF reading and
  separate angular row/column scales for the delivered NOAA coastal raster.
  Registration and source no-data remain explicit; legacy projected rasters
  still require square sampling. Source errors cannot become flat ocean.
- Added `scene/island` view-dependent spherical terrain preparation, bounded
  source queries, world-space matching of unequal-detail patch edges and
  camera-relative meshes. Added a Pzm/Game `island render` study command with a
  checked YAML schema, source hashes and render provenance. Its cell-span metric
  is not a certified relief-error bound.

  The first scene uses NOAA topobathymetry, an explicit radial-height
  approximation and smooth ocean proxy. Regional trees/mist and a first ascent
  sequence are now connected; wave water, richer appearance and CORONA/Keyhole
  instrument views remain open. See [the island scene](doc/island-scene.md).
- Added explicit raster budgets for decoded tile bytes/count, individual
  tiles, TIFF tags and returned grids. Bounded decoding avoids retaining the
  compressed payload and a second decoded array. LRU eviction, cache discard
  and close behavior are explicit; oversized dimensions fail before allocation.
- Added source coverage, availability-returning elevation/grid reads and
  bounded legacy windows. No-data and out-of-coverage samples remain absent;
  corrupt data and exhausted decode budgets remain errors, not sea-level ground.
- Added native source-patch IDs, deterministic subdivision, bounded sampled
  grids and meshes with an explicit source-to-world mapper. Missing sampled
  corners suppress triangles. Sampling fewer points does not bound unseen peaks.
- Added byte/entry-bounded sampled-patch LRU caching, independent of camera
  or render crop. Equivalent resolved grids share entries; stricter caller
  budgets still apply on hits. Consumer-held grids outlive cache eviction
  and count separately from retained cache payloads.
- Added budgeted `SelectPatches` refinement and `SelectProjectedPatches` for
  the actual pinhole pose, lens and raster. Caller-supplied complete bounds
  and representation displacement determine projected pixel error. Budget
  exhaustion keeps coarse coverage and reports `Limited`.
- Added bounded `PatchGrid.StitchTo` source-space edge matching for affine
  mappings. Fine heights follow coarse edge segments, missing samples remain
  missing, source caches stay immutable and added displacement is reported.
  Curved-world seams and resident patch-set management remain open.
- Added tiled float32 TIFF Predictor 3 support, with scanline scratch counted
  in the decode allowance. Unknown predictors and unsupported compressed bit
  order are refused. Fixtures include independent libtiff little/big-endian
  files and hand-derived byte planes.
- Added `SourceReference` GeoTIFF codes and strict GeoKey validation, plus
  `SampleLocation` and native-patch registration for PixelIsArea/PixelIsPoint.
  Point postings avoid an incorrect half-cell shift. Legacy metre APIs refuse
  geographic/geocentric and declared non-metre sources; untagged legacy inputs
  retain their prior assumed-metre contract. No EPSG/datum conversion is added.
- Added float64 spherical anchors, radial/tangent coordinates and render-origin
  helpers in `scene/frame`, including antimeridian normalization. Added
  conservative off-axis pinhole/frustum assessments in `scene/footprint` and
  checked view/lens construction, plus `maths.Local` and `NewSubspace`
  construction helpers. See [world frames](doc/world-frame.md) and
  [terrain patches](doc/terrain-patches.md).
- These are source and geometry foundations. Hillside still stages its static
  terrain crop; global source/datum adapters, camera-relative staging of every
  scene component, fallback coverage, overviews and moving residency are open.
  Ground-to-orbit rendering is not delivered by this merge.

### Phone terrain and ocean references

- Checked the phone JONSWAP/TMA references against retained original pages.
  Labelled the rounded peak fit as model glue while preserving numeric values.
  Donelan/Banner and the complete TMA piecewise-cap attribution remain pending.
- Imported `titan` and `oceantex` as CPU references, preserving original file
  hashes. Titan provides a geographic
  height-provider boundary, seeded finer detail and measured/generated
  reporting; it is not a resident terrain renderer.
- Oceantex provides spectra, Fourier wave fields, sea states, optics, colour,
  shore/tide sampling and a standalone CPU camera/render reference. It reads
  its source ledger through Pzm, clones exposed value slices, bounds wave,
  image and shore allocation products and respects GOMAXPROCS.
- Standalone phone commands were omitted because they bypassed Pzm. Neither
  package is connected to Hillside or Metal. Whole-cascade wave filtering,
  unresolved slope variance, wind-height conventions, ray-march exhaustion,
  planetary curvature and source verification need work before runtime use.
  Passing package tests does not establish physical or GPU acceptance.

### Scene schemas, Grissom and development

- Added bundled opt-in ecosystem v1 validation through Pzm's YAML reader,
  recipes, stands, exclusions, fire/fuel/weather, lasers, spacecraft and
  renderer choices. Expanded schema key parity to the existing film, rig,
  camera eye, bounds, assets, text, HUD, world and planet reader vocabulary.
  Legacy documents keep their independent reader checks.
- Added ecosystem v2 as a **specification without a reader**: date, anchors,
  globe/space scenes, orbit/attitude, instrument eyes, relative cameras,
  extended sky/weather and edited shots/music timelines. Example YAMLs are
  written ahead of implementation, including Keyhole, solar corona, Webb,
  orbital and lantern scenes. The backlog records gaps in regional ecosystems,
  factory enums and hyperlapse/zoom parity; v2 is not enabled rendering.
- Added Grissom's Cocoa/Metal viewer under `cmd/grissom`: survey mosaics on
  sky triangles, Earth hexes and a standing view. It is a separate graphics
  viewer, not a Slayer ray-traced scene. Added data/setup and compatibility
  layout instructions using Celestial-data's Grissom fetch set.
- Moved build/run documentation to Game, added named command/demo/catalogue
  runs and small check scopes, and documented source-shelf/review dependency
  setup. Added feature, model, source, validation and dated render records;
  prose revisions retain source and model limitations.
- Updated Puzzlemouth to v0.1.4 and Go to 1.27.3; pinned Celestial and
  Celestial-data review candidates and added JSON Schema support. YAML uses
  `gopkg.in/yaml.v3` consistently with Pzm. Dependency releases remain needed
  before a standalone Slayer release; no phone import module upgrade was needed.

### Azazel foundations

- Added the design and private primitives for a future frame/film/check queue.
  **There is no runnable queue, shared admission transaction or supervisor.**
  See [Azazel](https://github.com/slayer-engine/azazel).
- Added overflow-safe memory assessment, identified reservation proposals,
  supplied host-condition checks and their ordinary admission composition.
  Low disk takes precedence, unavailable observations hold work and a
  favorable sample cannot clear a latched stop.
- Added generation-checked stop transitions with explicit eligible resume,
  stale-resume refusal and generation exhaustion that cannot wrap clear.
  These are value proposals, not persistence or permission to launch a child.
- Added ordered snapshot replacement, owned temporary cleanup, immutable
  exclusive result installation and prepared intent/state/completion steps.
  Publication failures preserve original causes and uncertain effects for
  reconciliation; cleanup touches only its owned name.
- Added Darwin temporary-file and nonblocking lock acquisition/release
  primitives, filesystem exclusion/storage capability witnesses, and native
  process start/exit timestamp observations through the public SDK. These
  do not prove child-tree ownership, crash durability or safe recovery.
- Retained paired examples, Rapid properties/counterexamples, native witnesses
  and scoped fault evidence beside the designs. Final independent acceptance,
  root protection, recovery, supervision and engine integration remain open.

### Repairs and checks across the range

- Merged `fix/unit-tests-2026-11-09`: grouped-foliage contracts and geometry
  fixtures now follow the manufactured instances, ecosystem v2 retains the
  v1 keys, and Hillside accepts `-alight` on the GPU. Legacy window infinity
  refusal is attributed to mesh construction; geographic reads and height
  indices retain their own finite-value checks. Game configuration declares
  v0.5.0 and the branch's updated prose/lint conventions.
- Source-export cache tests now accept unavailable Git history and compare
  available provenance with the fixture's actual HEAD. Downloaded source
  metadata is nonexecutable; source commands report shelf and output failures.
- Weather refuses invalid/non-finite durations and intervals; wind summaries
  advance on grids below 32 rows. Ring hull faces wind outward, and planetary
  cooking refuses an empty atmospheric column instead of indexing it.
- Stabilized disc-span fused arithmetic under coverage instrumentation.
  Refused zero-length spherical medium spans, unrepresentable grove bucket
  coordinates and non-finite geometry before native packing.
- Added early host/device byte, smooth-index, group-member, fire/front,
  particle and prototype-budget checks. Replaced a multi-gigabyte GPU test
  allocation with bounded boundary witnesses. Actual fallback lamp reporting
  now counts the scene lamps it submits.
- Expanded real-command coverage using child binaries with matching coverage
  mode/package scope; tests decode PNG/raw output and capture terminal/viewer
  paths without opening a window. Coverage notes distinguish ordinary package
  measurement, per-file gates, generated helpers and unmeasured shader branches.
- Expanded independent mesh/group harness comparisons, committed 4K producer
  identity/input checks, source and numeric fixtures, refusal/cleanup tests,
  native ABI/layout checks and function-scoped mutation evidence. Authored
  appearance records retain their producer and provenance; non-finite output
  cannot pass a closeness check. History-rule changes remain separately listed.
- Dated results include the 2,880-frame, two-minute 4K prescribed-fire film
  and a 180-frame, thirty-second 120x camera hyperlapse. They have different
  workloads and quality settings. Neither proves the dense sixteen-sample
  forest's eight-hour target, a whole-world shot or the current tip's gates.
- Full current-branch tests, coverage, lint/sweep/Shuriken, wider mutations
  and visual/performance acceptance remain separate work. This changelog
  update runs no new unit tests.

## v0.1.0 - v0.1.1 06 november

added:

- YAML camera paths with speeds, timed easing and holds for repeatable
  sequences; numbered smoke scenes can use the same frame and resume writer
- a checked demo catalogue for numbered smokes and named scenes, with PNG
  output and optional terminal previews; selectors need Game forwarding

- fire: a flame field of many seeded patches in one medium, each with
  its own burn window and fade (flame.Field); emission from a sourced
  continuum and lines (flame.Composition); hot tongues as an authored
  temperature profile
- fire recipes in a set's yaml, every quantity with its unit: flame,
  layout (a cluster or a line), smoke, sparks and light cells, checked
  by manufacture.Burn before a scene is built
- embers: firebrands born by a seeded id, carried by wind under linear
  drag and gravity, cooling over their life; budgets bound the living
- firefront: prescribed ignition fronts over a stand's trees, in bounded
  spatial groups, their smoke following what burns. it schedules; it
  does not predict spread
- fuelbed: a surface fire from heat transfer and remaining fuel, after
  Mandel et al. (2007), explicit, on the cpu or on Metal, its stability
  bound refused when broken
- emit: finite isotropic volume lights, their falloff the mean over a
  ball, held to independent ray quadrature
- manufacture: coast redwoods and giant sequoias, their foliage grown
  recursively from shared shoot prototypes, the numbers in
  needled-shoot.yml and the research ledger with their sources
- manufacture: an optical observatory, a dome with a real slit, a mount,
  a truss and a segmented or monolithic mirror; and complexity levels
  for every kind: hull, clumps, quick and demo
- scene/shape: mesh groups, one prototype placed many times with its
  own hierarchy, drawn by the cpu tracer and the gpu without expanding
- scene/medium: grove mist over a stand's canopies, prescribed in yaml,
  drifting with the wind
- gpu: native Metal ray tracing, for shadows (renderer:
  gpu-native-shadows) or for mesh queries too (gpu-native); a cached
  smoke lighting grid (volume-lighting: cached); each stage's cost
  (gpu.Profile)
- metal: a kernel switches entry points and keeps its resources;
  acceleration structures, built from a checked plan, macOS 14 and on
- hillside sequence: timed png frames from a checked yaml plan, the
  scenery kept between frames, each frame written whole, and a manifest
  that refuses a resume when scene, plan, renderer or terrain changed
- set: an opt-in schema for ecosystem documents (ecosystem-v1); recipes,
  stands that exclude around an object and share an atmosphere, fire
  fronts, fuel beds, wind, seed and renderer
- cmd/grissom: survey mosaics laid on the sky's triangles, the earth as
  hexes, and a place to stand under the sky; a work in progress
- the harness compares mesh groups through independent reference
  meshes; committed 4k comparisons are recorded in it

changed:

- hillside's count flags are frozen at the kinds they had; new kinds
  come through recipes and the yaml
- the visible moon no longer blocks its own light; distant emitters
  stay out of local shadow offsets; pure gpu emission skips diffuse
  light queries
- sequence frames are written at fast png compression
- yaml is read through gopkg.in/yaml.v3, as puzzlemouth's yamlfile reads
  it
- the harness rule keeps a second list, read whole, for commits that
  changed the harness and what it judges and are not mechanical; every
  refusal of the rule says why

fixed:

- render/smokecache's provenance tests accept unavailable checkout history
  in source exports and check available revisions against Git's exact HEAD
- a buffer or grid larger than the device or host holds is refused
  before anything is allocated
- degenerate triangles are checked before their edges are assigned
- cmd/sources reports its output and shelf failures
- cmd/weather refuses a time that is not a number, and no longer loops
  on a grid under 32 rows (in 51931c8, with tests)
- cmd/ring's faces wind with the strip's outward direction, and planet's
  Cooked refuses an empty column where it panicked (both in 51931c8)

## v0.1.0 01 november

- the first release
