# Futian

![Towers and laser beams across Shenzhen Bay at night, with the illuminated underside of the bridge entering from the left.](../media/futian-night-bay.jpg)

From below the bridge, the city is mostly a set of reflections, lit
windows and shafts of light through the haze. Above the roofs, the
same district reads as a grid of lots cut into the slope behind the
bay. Both views come from an authored Futian scene built on a real
terrain window. [See all eight views](https://slayer-site-cyan.vercel.app/futian)

## What fills the scene

The set places 144 towers on nine rows of sixteen lots, then extends
the skyline south with another 24. The central lots are 36 m wide with
12 m streets, and the grid is rotated so the long alleys point toward
the sunset. The same 4 × 3 km terrain window holds an urban village,
a cable-supported bridge, mangrove stands and boats across the bay.

Seeds and building recipes produce the repeated geometry. The
terrain window keeps the ground and camera positions in the same
coordinate system. The roofs, glazing, signs and lamps remain
available when a shot moves from across the bay to a canal or
up to roof level.

[Shore set and design notes](../../sets/futian-shore.yaml) ·
[Night set](../../sets/futian-night.yaml)

The land starts with a pinned Copernicus GLO-30 tile. A digital surface
model measures roofs and canopy as well as open ground. The scene uses
a 60 m Gaussian smoothing scale to reduce those local height changes
under the authored lots. It places the mangrove bands by height on
that surface and uses a chosen mean water level.

The measured surface supplies topography. Tower placement, the
smoothing scale, planting bands, wind, fetch and water settings
belong to the scene design.

[Source manifest](../../sources.yaml) ·
[Copernicus DEM product description](https://dataspace.copernicus.eu/explore-data/data-collections/copernicus-contributing-missions/collections-description/COP-DEM)

![Canal between towers, with lamps glowing through the fog and reflected on the water.](../media/futian-canal-alley.jpg)

The canal shot asks the renderer to resolve the buildings and bridge,
put their lights into a participating medium, and carry that light
through reflections. The visible beams are their scatter in haze.
The night-bay image uses 25 samples per pixel and the canal alley uses
16. The published frames retain visible sampling noise in the haze
and specular water.
[Gallery render notes](https://slayer-site-cyan.vercel.app/futian) ·
[Marine interface model](../model/ocean/water-ocean-design.md)

## The cost of keeping the whole city in play

| Recorded shore workload | Count |
| --- | ---: |
| Staged things | 108,083 |
| Instances | 703,667 |
| Referenced faces | 4.3 billion |
| Lamps | 5,161 |

These are counts from one recorded Futian study. The face count includes
the repeated use of instanced geometry. That run reached about 14 GB
of process memory and spent about two and a half minutes staging. Its
16 × 9 preview took 2 minutes 48 seconds overall. The tiny output still
needed the city it could see, reflect and receive light from.
[Original workload record](../plan-before-staging.md#recorded-workload)

The planning tool reports estimated bounds, projected size and a
verdict for each entry it can resolve. Its report is advisory.
Dropping an object from the primary view can still change shadows,
reflections or secondary illumination. Any renderer that prunes this
world has to test those paths against a reference that kept them.
[Planning scope and limits](../plan-before-staging.md)

Set up the [source shelf](../building.md#configure-the-cache-and-source-shelf)
and render cache first. The scene reads the pinned Copernicus terrain
tile and the TSIS-1 reference solar spectrum. With those files on the
shelf, the 480 × 270 plan took about one second on the review machine.
It reports projected work before scene staging. A full assessment also
needs the two Noto CJK font files for tower signs and can take minutes.

```sh
./bin/slayer sources fetch copernicus-glo30-n22-e114 tsis1-hsrs-p1nm
./bin/slayer assess sets/futian-shore.yaml --plan --width 480 --height 270
./bin/slayer sources fetch noto-sans-sc-bold noto-serif-sc-bold
./bin/slayer assess sets/futian-shore.yaml
```

[All scene studies](README.md)
