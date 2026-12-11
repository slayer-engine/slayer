# Voxel furnishings

Two collections for dressing street, park, farm and roadside sets. Each prop
has an editable carve spec and its compiled MagicaVoxel asset in `assets/`.
The placement examples use metres, with the front of each prop facing south.
The YAZ includes overview and close-up cameras for both collections.

## Mission streets and parks

- `litter-bin` (2.5 cm cubes). Slatted iron litter basket with an inset liner.
- `fire-hydrant` (2.5 cm cubes). Painted hydrant with two hose outlets, foot flange and bonnet.
- `slat-bench` (2.5 cm cubes). Timber park bench with iron legs and looped armrests.
- `bicycle-rack` (2.5 cm cubes). Three inverted-U bicycle hoops on a shared floor rail.
- `picnic-table` (3 cm cubes). Park picnic table with A-frame legs and two slatted seats.
- `utility-cabinet` (2.5 cm cubes). Sidewalk utility cabinet with recessed vents and latch.
- `newsstand` (5 cm cubes). Corner newsstand with a striped awning and two racks of publications.
- `bus-shelter` (5 cm cubes). Open-front bus shelter with steel frames, a bench and a route panel.
- `park-pergola` (6 cm cubes). Park shade with bolted feet, crossed bracing and an open slatted roof.
- `streetlight` (5 cm cubes). Tapered pole and curved arm with a pale lamp lens.

## Farms and rural roads

- `orchard-crate` (2 cm cubes). Slatted wooden produce crate with skids and cutout end handles.
- `hand-pump` (2.5 cm cubes). Cast-iron hand pump with a curved handle, spout and mounting plate.
- `rural-mailbox` (3 cm cubes). Roadside postbox with a barrel roof, a door seam and a red flag.
- `round-bale` (4 cm cubes). Round hay bale with a spiral end and binding bands.
- `field-gate` (4 cm cubes). Farm gate with a diagonal brace, hinges and two weathered posts.
- `stock-trough` (4 cm cubes). Open stock trough with a rolled rim and water-coloured interior.
- `produce-stand` (5 cm cubes). Roadside stand with timber framing, awning and inset produce trays.
- `field-shelter` (5 cm cubes). Open-sided board shelter with corrugated roofing and a braced rear wall.
- `water-tank` (5 cm cubes). Galvanized tank with ribs, a capped lid and a low outlet.
- `feed-bin` (4 cm cubes). Raised feed hopper with four legs, a tapered outlet and a ladder.
- `windpump` (6 cm cubes). Lattice windpump with circular rotor, fan blades and a tail vane.

## Reuse

Copy the VOX file alongside your scene or into a subdirectory. Give its
placement the same `size` and third `at` coordinate as in the gallery for
the authored scale and floor level. Set `mesh: true` under `world.voxels`
to use its outer faces as meshes on Metal or the CPU. Use the normal
`turn` and `at` fields to rotate and place each copy.

Regenerate an edited object with `slayer voxels carve SPEC.yaml --out ASSET.vox`.
Pack the gallery with `slayer vaults pack sets/voxel-furnishings --out sets/voxel-furnishings/furnishings.yaz`.

The fixtures use opaque paint. The lamp has a pale lens, the bus shelter
has open frames, and the trough uses water-coloured geometry.

## Camera-dependent voxel resolution

The Mission hydrant and streetlight now use their carve specs directly.
The hydrant ranges from 5 cm preview cells to 5 mm near the eye. The
streetlight ranges from 10 cm to 1 cm. Camera span and output size select
the level when Slayer stages the view.

The YAZ's `resolution-comparison` camera shows the same hydrant design
at 5 cm, 1 cm and 5 mm from left to right. `hydrant-close` and
`streetlight-close` show the automatically selected fine geometry in the
Mission set. See [the carve guide](../../door/voxels-carve.md) for the
`spec` and `detail` fields.

## Mesh smoothing

Curved props such as the hydrant, streetlight, litter bin, hand pump,
water tank and hay bale use a fitted mesh. Set `mesh-smoothing` from
zero to one on a mesh-enabled placement. The `mesh-finish` YAZ view
shows the exact wrap on the left and the fully smoothed wrap on the
right, both from the same 1 cm hydrant sculpture.
