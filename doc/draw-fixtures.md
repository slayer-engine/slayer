# Slayer draw fixtures

These tests compare small rendered frames with approved reference images,
called goldens. Set `SLAYER_SETS` to the absolute path of
[Assets' sets directory](https://github.com/slayer-engine/assets/tree/main/sets).
With the two repositories side by side, run from the Slayer checkout root.

```sh
export SLAYER_SETS="$(cd ../assets/sets && pwd)"
ls "$SLAYER_SETS/.goldens/session-draw"
game run test-draw-quick
```

An unset `SLAYER_SETS` skips the comparisons. A configured directory
missing the collection fails the tests. Check the output for the names
of the cases that ran. On a Mac with native Metal traversal, run
`game run test-draw-quick-metal` separately. Both targets also appear
in the [pre-build checks](../.game5/targets/01-pre-build.game).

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

## What a passing comparison covers

The [fixture tests](../session/draw_fixtures_test.go) cover twelve CPU
images. Six also have a native Metal reference. The comparison covers the
developed pixels for these scenes. For checks on linear light, depth,
sampling, refusal conditions or larger scenes, see [testing](testing.md).

## Update a reference

Use the update flag with a narrowly chosen subtest after an intended visual
change. Review the resulting PNG against the previous image before accepting
it. The update flag writes into `$SLAYER_SETS/.goldens/session-draw/` in Assets. Normal runs
read the references there.

```sh
game test -- -tags draw -count=1 ./session -run '^TestDrawFixtures$/^needles$' -args -update-draw-fixtures
game lane gpu -- go test -tags draw -count=1 ./session -run '^TestDrawFixturesMetal$/^conifers$' -args -update-draw-fixtures
```
