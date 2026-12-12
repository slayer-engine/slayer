# placing things in space

use the [v2 schema](ecosystem-v2.schema.json) and set `scene.setting` to
`space`. a manufactured thing can use `east` and `north` from minus one
billion to plus one billion metres. set both. `height` is an optional
nonnegative metre quantity. use `position` with metre quantities for
`east`, `north` and `up` when you need all three axes to be signed.

```yaml
position:
  east: {value: -15, unit: m}
  north: {value: 20, unit: m}
  up: {value: -3, unit: m}
heading: {value: 90, unit: deg}
```

use one position form per thing. `heading` turns clockwise from north.
the fixed camera’s `location.at` and `orientation.look_at` triples are
`[east, north, up]`. the corresponding axes in Go are x east, y up and z
south.

legacy scenes, v1 scenes and v2 ground scenes keep nonnegative `east` and
`north` in the older placement form. their `position` coordinates stay
signed. see [sets](../doc/sets.md#places) for terrain rebasing and
Webb at L2 (webb-at-l2.yaml, in [Assets](https://github.com/slayer-engine/assets/tree/main/sets)) for a complete space scene.

## Fixed cameras positioned from a body

A v2 space set drawn through Slayer's world-only session can name a fixed
world body under a camera's `location.body`. The `location.at` and
`orientation.look_at` triples become **metre offsets from the body's
centre** in east, north and up, independently of `world.unit`. These axes
stay parallel to the system's axes. They do not follow axial spin or
define latitude and longitude.

For example, an alternate authoring of the `azure-orbit` camera in
`caprica-binary/working-system.yaml` is:

```yaml
azure-orbit:
  location: {body: azure, at: [149613070, 0, 60000000]}
  orientation: {look_at: [0, 0, 0]}
  wide: 40
```

The selected eye becomes the origin. World staging translates bodies and
their volumes, binary discs and point lights, boxes, spheres, lamps, spots,
cloud decks and wisps in float64 before backend encoding. Sky,
directional sources, and spotlight aims keep their directions. The camera
uses its named lens and the job can override it. Ordinary cameras in the
same definition continue to use their authored coordinate system.

The anchor must have a fixed centre and no flowing atmosphere. The
session refuses unhandled world features and moving job cameras. Local eye
offsets are accepted only if the float64 translation preserves them to
within a millimetre. Heading uses the difference of the authored local
offsets, which avoids adding them to the system position. This does not
change remote geometry precision or the renderer's ray-offset heuristic.
## Finite cloud decks attached to a body

In a v2 world-only space set, a `world.cloud-decks` entry can name a fixed
body with `body: azure` and express `base` as a metre offset from that
body's centre. The other fields retain their metre units, including size,
noise scale and feather width. Extinction remains per metre. Both ordinary
and body-local cameras stage the same volume. Existing bodyless decks
still require `world.unit: 1`.

The attached-deck session route currently requires CPU. A GPU request
refuses the set rather than losing cloud bounds in a remote view. This
route attaches a prescribed finite cloud field. It does not attach
manufactured actors or model planetary weather.

## Static animals attached to a body

In a v2 space world, every `scene.set.things` entry may name a supported body
with `body: azure` and use a static animal recipe. The existing metre
coordinates and clockwise heading describe the pose in the system's axes
from that body's centre. The ordinary and local cameras stage the same
actors. This CPU route requires every placed thing to declare an attachment
and refuses stands, moving job cameras and deforming clips.

### Secondary-ray origin offsets

When static body-attached animals are viewed through a body-local camera,
the CPU session sets a 1 km reference for the secondary-ray origin offset.

The tracer works in native world coordinates. The session divides 1,000 m
by `world.unit` before passing the value to `RayOriginReference`. The
current `measure.Length` wrapper and `Metres()` accessor carry that native
number through the interface. At `world.unit: 1000000` the value supplied to
the tracer is 0.001 native units.

The tracer multiplies the larger of the reference and the hit's distance
from the frame origin by 10⁻⁶. This gives a 1 mm base offset near the eye.
Marched surfaces can require more clearance, and some secondary rays also
account for their incident travel. Remote hits retain their own
distance-dependent offset. Ordinary cameras keep the scene-derived reference.

A CPU fixture at this world scale compares two matte receivers and their
occluders. The reference restores a metre-scale shadow near the eye while
retaining a separate shadow at system distances. This covers the sampled
fixture and establishes the intended unit conversion. It supplies no
general intersection-error bound for other meshes, close separations,
grazing rays, or GPU coordinates.
## Epoch attachments to a body circling a drop

A v2 world-only space set can put `body: caprica` on a fixed
camera, a static animal, a direct `city-clustered-10000` at quick
detail, or a `world.boxes` entry. When an attached box names a
body, both its middle and its size are in metres. The same stage
resolver that positions the body supplies its centre at scene
time zero. Offsets and headings remain in world-aligned axes.

An orbiting attachment requires CPU and a fixed still at scene time
zero. Films, moving cameras and shutters are refused. The existing
fixed-centre cloud-deck route is unchanged. These attachments do not
define a rotating surface frame, a terrain height or an ocean medium.
