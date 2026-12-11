# Fast draw fixtures

Set `SLAYER_SETS` to the absolute path of a Slayer Sets checkout
containing `.goldens/session-draw/`. You can export it in your shell
or add `set SLAYER_SETS /path/to/slayer-sets` to your Slayer project
block in Game. Builds, checks and release preparation run the fixtures
through Game's pre-build target.

Use the named runs to check the draw path on its own.

```sh
game run test-draw-quick
game run test-draw-quick-metal
game run test-draw-quick -- -run '^TestDrawFixtures$/^(conifers|needles)$' -v
```

Both runs compare decoded RGBA pixels exactly and report the first
changed pixel and the total count. The Metal run uses the GPU lane on
macOS and requires recorded native traversal queries. It has its own
reference images because the backends use different math and traversal.

Each case uses a private cache. The terrain case has a source shelf in
the companion collection with a pinned 17 × 17 synthetic GeoTIFF. It
has one-metre spacing and its upper left corner is (0 east, 20 north).
With rows and columns counted from zero, height in metres is
`(16 - row)/8 + max(0, 4 - abs(column - 8))/2`, with another metre in
the first six rows.

## What the images exercise

| Fixture | Work exercised |
|---|---|
| Conifers (`cpu-conifers.png`) and needles (`cpu-needles.png`) | Seeded spruce at demo and Norway spruce at quick, whole-tree silhouette and lighting, redwood shoot loaded from the external profile book |
| Materials (`cpu-materials.png`), aperture (`cpu-aperture.png`) and fisheye (`cpu-fisheye.png`) | Diffuse and glossy dielectric transport, emitter, finite point lamp, sun, shadows, sky, filmic shoulder, finite aperture, equidistant named camera and cropped gate |
| Waterline (`cpu-waterline.png`) and submerged (`cpu-submerged.png`) | Finite height-field ocean, refraction and reflection, wavelength-dependent attenuation, camera starting inside a named medium |
| Volume (`cpu-volume.png`) | Seeded bounded density, off-axis spotlight, direct scattering and surface occlusion |
| Fire (`cpu-fire.png`) | One seeded flame and smoke column, volumetric emission and local illumination at a fixed scene time |
| Terrain mist (`cpu-terrain-mist.png`) | Pinned raster ingestion, height mesh, authored object and camera founded on ground, terrain-following atmospheric layer |
| Orbit before (`cpu-orbit-before.png`) and orbit after (`cpu-orbit-after.png`) | Fixed scene epochs, sky stars, emissive moving body and nebula |

The fixtures are 96 × 64. The standard frames use two rays per side; the
fisheye and aperture checks use three and four respectively. The fire uses
one ray per pixel. Each subtest
opens a fresh scene and uses a private cache. The references were measured
on macOS arm64. Other CPU architectures and Apple GPU families still need
an observed comparison before any architecture-specific tolerance is chosen.

Measured wall time on the development Mac with the Go build cache primed
was 12.2 seconds for all 12 CPU images, 6.0 seconds for the six native Metal
images and 3.7 seconds for the two conifer images. Two consecutive CPU runs
and two consecutive Metal runs matched their respective references. Changing
just the spruce seed from 3 to 4 failed the conifer check with 2,279 changed
pixels. Restoring seed 3 passed.

## How this fits the rest of the tests

The inventory at `665aa05ef` contains 3,499 tracked Go test files across 86
top-level directories and 15,421 declared `Test` functions. Of those, 576
files and 1,564 declarations carry the `draw` build tag. These counts are
a static inventory of declarations. Subtests and runtime skips are outside
the count.

| Layer | Existing checks that carry the deeper coverage |
|---|---|
| Scene ingestion and source pins | `set`, `job`, `door`, `vaults/authoring`, `session` staging and refusal suites, including `TestVersionOneStagesAsItAlwaysDid` with a real shelf |
| Manufactured geometry and placement | `manufacture`, `manufactory/manufacture/plants/conifers`, `terrain`, `mesh`, `scrith/scene/shape`; catalogue geometry records, full-profile budgets, wind and stand placement remain separate from image appearance |
| Transport and finishing | `trace/TestGoldenPictures` holds linear RGB, cover and depth numerically. `burning-trousers` has independent physics checks. `render`, `film` and `ninjafilm` check tone, alpha, depth, sampling, color and optics contracts |
| Backend and device modes | `gpu` and `metal` check native vs. software traversal, composite passes, cached illumination, ReSTIR and backend refusal contracts |
| Specialized scenes and output | `session`, `arid`, `improv`, `planet`, `weather` and `door` exercise full ocean and weather, fire fields and particles, orbital bodies, HUD, YAZ, temporal sampling, retained sections, resume/cancellation and output encoders |

The quick suite covers representative paths from authored scene to developed
image. Keep using targeted tests for linear radiance, depth, coverage,
physically valid optics, and specialized features, and use `test-draw`
for the broad draw tier. The fast run uses the pinned companion checkout and needs no installed
source shelf. Alfa and Futian have separate scene checks. Large-scene resource budgets,
caches under load and cross-feature interactions still need the full scenes.

## Update a reference

Use the update flag with a narrowly chosen subtest after an intended visual
change. Review the resulting PNG against the previous image before accepting
it. The update flag writes into the companion checkout. Normal runs
read the references there.

```sh
game test -- -tags draw -count=1 ./session -run '^TestDrawFixtures$/^needles$' -args -update-draw-fixtures
game lane gpu -- go test -tags draw -count=1 ./session -run '^TestDrawFixturesMetal$/^conifers$' -args -update-draw-fixtures
```
