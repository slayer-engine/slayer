# The Tidal Basin

![Four views of the Jefferson Memorial across the basin, with pink blossom, green summer leaves, autumn colour, and bare winter trees.](../media/basin-four-seasons.jpg)

Keep the camera across the water from the Jefferson Memorial. Take the
picture 32 minutes after sunset on April 9, July 16, October 16 and
December 25. The shoreline and columns hold their places. Blossom gives
way to leaf, and the leaf gives way to wood. Matching time *relative to
sunset* lets the changing date govern the lighting while keeping the
comparison at the same part of the evening.

[See the four seasons and the other cameras](https://slayer-site-cyan.vercel.app/basin)

## A place, a calendar and a camera

Three kinds of information come together in the frame.

- **Terrain.** The source manifest pins a 2024 DC GIS lidar terrain clip
  on a one-metre grid in UTM zone 18N. The 1,820 by 1,750 samples give
  heights for siting the modeled memorial, seawall and planting.
  [Terrain source](../../sources.yaml) · [Landmark catalogue](../../door/catalogue/menu.yaml)
- **Light.** The scene date, local clock time, location and UTC offset
  select the sun position. A Vaults shot can supply those date and time
  fields over its chosen terrestrial set. The authored clock times for
  the four published frames are relative to their respective sunsets.
  The sky, snow and composition express the seasonal look.
  [Vaults shot dates](../../vaults/authoring/README.md#shots) · [Gallery notes](https://slayer-site-cyan.vercel.app/basin)
- **Plant stage.** Yoshino cherry, American elm and London plane have
  explicit stages from dormancy through autumn. With `season: by-date`,
  Gophernology uses the species, date, location and a nearby station's
  NOAA daily climate normals for 1991–2020 to estimate a likely stage.
  The scene authors set the seasonal palettes, crown fullness and litter.
  [Plant stages](../plant-profile-recipes.md#a-plant-by-date) · [NOAA daily normals](https://www.ncei.noaa.gov/access/search/datasets/normals-daily-1991-2020/)

## A shore of cherries starts with a flower

![A cluster of five-petalled cherry flowers with yellow stamens on green stalks.](../media/basin-yoshino-umbel.jpg)

At close range, a Yoshino’s sprays carry clusters of five-petalled
flowers with stamens. The trees are generated from recipes and seeds,
so the same tree can keep its place as its leaves and bloom change.
Farther away the renderer uses simpler geometry.

The gallery includes
the isolated flower cluster, the morning seawall at peak bloom, and
the same bower bare in winter. The current close views still show the
limits of the model in the flatter leaf silhouettes and a thinner
blossom canopy near the lens.

[Flower study](https://slayer-site-cyan.vercel.app/basin#umbel) ·
[Seasonal plant recipes](../plant-profile-recipes.md#a-tree-drawn-by-stage)

The public gallery carries the frame series. The authoring guide
describes its YAZ shot structure, including scene selection and the
pinned terrain dependency. The full Basin bundle was absent from the
public sets revision checked for this write-up. Use the gallery to
inspect the result and the plant guide to try the smaller recipes.
[Terrestrial YAZ views](../../vaults/authoring/README.md#drawing-a-still)

[All scene studies](README.md)
