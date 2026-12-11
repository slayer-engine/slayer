# slayer voxels carve

    slayer voxels carve SPEC.yaml --out FILE.vox [--dry-run]

Carves a .vox model from a spec and writes it to `--out`, replacing a file
that is there whole: it writes beside it and renames. `--out` may not be
the spec. The same spec writes identical bytes on the same architecture;
across architectures only where gradient noise agrees, whose last bit is
the machine's. With `--dry-run` it reads and carves the spec and says what
it would write, and writes nothing. The work is in `scrith/scene/voxel/carve`.

## The spec

All of it is in cubes, in the file's own axes: x east, y north, z up. A
cube x, y, z is the unit box from that corner, and a shape holds a cube
when it holds the cube's middle.

- `dims: [x, y, z]`, each from 1 to 256.
- `palette`: each paint used, from 1 to 255, as `[red, green, blue]` srgb
  bytes. Every paint a fill or a band lays needs one.
- `ops`, done in order, at most 256: each is `fill` or `carve`, with one
  shape, an optional `noise`, and for a fill its `paint`.
- the shapes: `box {min, max}`, `ellipsoid {centre, radii}`, `capsule
  {from, to, radius}`, and `tube {points: [...], radius}`, a capsule from
  each point to the next, through 2 to 1024 points. A `convex` solid
  clips a box with planes, described below.
- `noise {seed, scale, amount, octaves}` moves the shape's surface out and
  in by at most `amount` cubes: gradient noise `scale` cubes wide, and
  `octaves` of it, from 1 to 8, each twice as fine and half as strong.
  `scale` is from 0.01 to a million cubes.
- `keep: grounded`, optional, after the ops and before the bands, empties
  every filled cube that no path of filled cubes, face to face, joins to a
  filled cube on the floor (z 0): the islands noise leaves floating beside
  a shape. An overhang joined to the floor stays. Unsaid, every cube stays.
- `bands: [{below, paint}]`, lowest first, paint every filled cube by
  height: a cube takes the first band its middle is below, and a cube
  above them all keeps its fill's paint.

A key no spec has is refused, and so is anything that cannot be carved.

## A worked spec

A weathered boulder 48 by 40 cubes and 28 tall: a lumpy ellipsoid whose
centre is 9 cubes up and whose height is 12, so its bottom lies 3 below the
model's floor and the noise, at most 3, never lifts it above; the floor
cuts its underside flat. A cleft is carved through its top, moss is at its
foot, and a damp band is above the moss.

```yaml
dims: [48, 40, 28]
palette:
  1: [128, 124, 116]
  2: [92, 84, 74]
  3: [70, 96, 52]
ops:
  - fill:
      ellipsoid: {centre: [24, 20, 9], radii: [20, 16, 12]}
      noise: {seed: 11, scale: 9, amount: 3, octaves: 4}
      paint: 1
  - carve:
      tube: {points: [[4, 0, 30], [22, 20, 16], [44, 40, 28]], radius: 2.5}
      noise: {seed: 12, scale: 4, amount: 1, octaves: 2}
bands:
  - {below: 4, paint: 3}
  - {below: 7, paint: 2}
```

`slayer voxels carve boulder-spec.yaml --out boulder.vox` writes it. A set
beside the file places it with `world.voxels`, a tenth of a metre a cube,
its middle 1.4 metres up so its foot is on the ground, turned 30 degrees,
its grey paint shaded smooth. Draw it with the processor renderer: the
GPU refuses a voxel grid by name.

```yaml
scene:
  name: boulder
  renderer: cpu
  film: {width: 640, height: 480, rays: 4, wide: 50, exposure: 1}
  cameras:
    near:
      location: {at: [3, -5, 1.6]}
      orientation: {look_at: [0, 0, 1]}
  world:
    materials:
      stone: {colour: {srgb_linear: [0.5, 0.5, 0.5]}, source: eye}
    voxels:
      boulder:
        file: boulder.vox
        at: [0, 0, 1.4]
        size: {value: 0.1, unit: m}
        turn: {value: 30, unit: deg}
        material: stone
        smooth: [1]
        source: eye
    suns:
      noon: {toward: [1, -2, 3], colour: {srgb_linear: [1, 0.97, 0.9]}, source: eye}
    sky:
      horizon: {srgb_linear: [0.5, 0.6, 0.7]}
      zenith: {srgb_linear: [0.2, 0.3, 0.6]}
      ground: {srgb_linear: [0.12, 0.1, 0.08]}
      source: eye
```

A tenth of a metre a cube makes the boulder 4.8 metres east, 4 north and
2.8 tall. The tests in `door/voxels_test.go` carve this spec and read this
set, so the page stays true.

## Wrap a VOX file in meshes

For opaque objects with stepped surfaces, set `mesh: true` on a `world.voxels`
placement. Its exterior cube faces become flat triangles on either the CPU or Metal
renderer. The wrap joins coplanar faces of the same paint and omits faces between any
two filled cubes. It keeps openings, the palette, the model's centre, voxel size and
turn. Copies of the same model at the same voxel size share the surface geometry within
the staged scene.

Use the regular voxel placement without `mesh` for DDA rendering or
`smooth` paints. The mesh wrapper preserves the original voxel steps.
The street and farm props under `sets/voxel-furnishings` use this option.

## Sample a carve recipe at several resolutions

A placement can name the carve recipe directly. Its `size` maps one
authoring unit in the recipe to metres. Each entry in `detail` gives the
actual cell width in metres and the minimum span the prop must cover on
the film to use that width. For example, the Mission hydrant uses these
levels.

```yaml
world:
  voxels:
    fire-hydrant:
      spec: assets/fire-hydrant.yaml
      at: [0, 0, 0.4125]
      size: {value: 0.025, unit: m}
      material: paint
      mesh: true
      detail:
        - {pixels: 0, size: {value: 0.05, unit: m}}
        - {pixels: 65, size: {value: 0.025, unit: m}}
        - {pixels: 190, size: {value: 0.01, unit: m}}
        - {pixels: 420, size: {value: 0.005, unit: m}}
      source: eye
```

Slayer picks the last level whose screen span the model reaches when it
stages a rectilinear view. A placement outside that view, or staged
without a camera, uses the first level. A spec with no ladder samples
at its authored `size`. A one-level ladder gives a fixed sample at a
different pitch. The model keeps its horizontal centre, floor and turn.
Coarse cells approximate the silhouette and can lose small features.

The sampler evaluates the original operations, including noise, cuts and paint bands. It
can resolve features the recipe describes at finer scales. Packed YAZ bundles carry the
recipe as a sidecar, and repeated placements at the same scale and selected pitch share
mesh geometry within the staged scene. Recipe grids use Slayer's native cell storage and
can exceed the 256-cell limit per axis in a VOX file. The dense sample is bounded to 32
Mi cells, and the usual mesh budget still applies.

## Round the mesh wrap

Add `mesh-smoothing` beside `mesh: true` on either a VOX model or
a carve recipe. Zero gives the exact cube-face wrap. A positive value
up to one fits triangles across the occupied boundary and rounds the
surface. It uses shared corner normals across paint seams for even
shading. Use a stronger value on cast or rounded forms and a lower
value where you want crisp edges.

The fitted wrap keeps openings and cavity walls and holds the mesh at
the voxel floor. It makes more triangles than the exact wrap, which
merges flat faces. The available detail still depends on the selected
cell size and the source sculpture. The `mesh-finish` camera in the
furnishings YAZ compares both finishes at the same 1 cm cell size.

## Contour a recipe directly

Set `surface-tolerance` in the carve recipe to use the original fill and
carve geometry when staging a `spec` placement with `mesh: true`. The
number is in recipe units. Zero contours at the selected pitch. A
positive tolerance splits edges locally where their midpoint misses the
surface by more than that amount. A flat patch keeps its base triangles.

A rounded patch can gain up to three rounds of splits. A shared edge gets
one shared split, including across paint boundaries. The existing
`detail` ladder still selects the starting pitch for the entire prop.

Pick a base pitch fine enough to detect the smallest hole or part. Local
refinement starts from the sampled surface and can only refine features
that surface found. Both the sample count and the triangle count are
bounded. For direct contours, `mesh-smoothing` blends shading normals.
The field itself controls the silhouette. `keep: grounded` uses the
discrete cell path and is incompatible with `surface-tolerance`.

An `ellipsoid` with three equal radii is a sphere. A `convex` shape clips
its `min` and `max` box by planes given as `[a, b, c, d]`. Each plane
keeps the side where `a*x + b*y + c*z <= d`. Four sloping planes and a
flat base make a pyramid. Twenty face planes make an icosahedron. The
same ordered fills and carves work on these shapes and on tubes and boxes.
For example, this op fills a square pyramid with its point at [4, 4, 4].

```yaml
- fill:
    convex:
      min: [0, 0, 0]
      max: [8, 8, 4]
      planes: [[1, 0, 1, 8], [-1, 0, 1, 0], [0, 1, 1, 8], [0, -1, 1, 0]]
    paint: 1
```

In Go, `Grid.FieldSurfaceWith` accepts a custom signed field and optional
`FieldFinish.Smooth` callback. `Grid.FittedSurfaceWith` accepts the same
kind of smoothing callback for stored voxel sculpts. The callback sees
each vertex and its neighbour mean in grid-local world units. Slayer
builds and paints the mesh before either renderer sees it.

## Sculpt with cross-sections

A `loft` fill or carve places a series of cross-sections along a local
`axis`. For axis `x`, the other two coordinates are Y and Z. For `y`
they are X and Z, and for `z` they are X and Y. Each row gives the
station, the two centre coordinates, the half-width, the rise, the
fall and the shoulder.

```yaml
- fill:
    loft:
      axis: y
      sections:
        - [2, 8, 4, 0.4, 0.3, 0.25, 1]
        - [8, 8, 4, 3.2, 1.7, 1.25, 0.45]
        - [17, 8, 4, 4.5, 1.9, 1.50, 0.30]
        - [25, 8, 4, 1.5, 0.9, 0.60, 0.80]
    paint: 1
```

A shoulder of one gives elliptical sections. Lower values pull the
round shoulder toward the centre and leave a thin outer edge. The
centre and extents interpolate with continuous station tangents, so
moving a station changes the curve around it. The end sections cap the
shape. Use the recipe's `surface-tolerance` to contour the curve directly
and choose a base pitch that samples the thinnest part.
