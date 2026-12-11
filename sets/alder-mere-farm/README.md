# Alder Mere Farm

A fictional late-summer farm on a 336 by 256 metre authored terrain
window. Titan refines its pinned elevation raster for each camera. The
lake is an Arid finite sheet, using an OceanTex short-fetch wave spectrum.
Its level is 10 metres on the terrain datum. The sheet extends into dry
ground so the basin draws the shore.

The red barn and furnishings are voxel carve recipes. The oak, alder,
willow, birch, beech, hazel, Scots pine and maize are parametric. The gravel drive,
verge grass and rushes are mesh inserts placed from the terrain samples.
The scene uses the
computed earth sky and sun for its authored date and hour.

The YAZ supplies three cameras.

- `overview` takes in the farm, maize and the wooded basin.
- `yard` is the view from the gate at the red barn.
- `shore` looks across the water from the west bank.

Slayer's terrain reader resolves pinned elevation data through
`SLAYER_SHELF`. The farm's original raster is included at
`assets/alder-mere-dem.tif`. On a fresh shelf, place it at
`$SLAYER_SHELF/alder-mere-dem.tif`; the bundled `sources.yaml` pins
its bytes. The sun uses the standard pinned Slayer solar spectrum.
