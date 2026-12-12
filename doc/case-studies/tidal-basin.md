# The Tidal Basin

![Four views of the Jefferson Memorial across the basin, with pink blossom, green summer leaves, autumn colour, and bare winter trees.](../media/basin-four-seasons.jpg)

Keep the camera across the water from the Jefferson Memorial. Take the
picture 32 minutes after sunset on April 9, July 16, October 16 and
December 25. The shoreline and columns hold their places. Blossom gives
way to leaf, and the leaf gives way to wood. Matching time *relative to
sunset* lets the changing date govern the lighting while keeping the
comparison at the same part of the evening.

[Tidal Basin scenes and camera names in Assets](https://github.com/slayer-engine/assets/tree/main/sets/tidal-basin)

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
  [Vaults shot dates](../../vaults/authoring/README.md#shots)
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

[Seasonal plant recipes](../plant-profile-recipes.md#a-tree-drawn-by-stage)

## Change the season

The [Assets scene](https://github.com/slayer-engine/assets/blob/main/sets/tidal-basin/tidal-basin.yaz)
offers a different comparison from the four frames above. Its spring,
fall and winter views share camera positions and use their own dates
and lighting. After [setting up the shelf](../building.md) and
[render cache](../getting-started.md), run from the Slayer checkout
with an adjacent `assets` directory.

```sh
./bin/slayer sources fetch dcgis-tidal-basin-dtm-2024
bundle=../assets/sets/tidal-basin/tidal-basin.yaz
for season in spring fall winter; do
    ./bin/slayer draw "$bundle" --camera "$season-seawall" --renderer cpu \
        --width 480 --height 270 --rays 1 --out "out/$season-seawall.png"
done
```

Compare the crowns against the sky and the shadows on the path.
The small frame reduces pixel work. Slayer still stages the trees,
buildings and terrain for each draw.

[Terrestrial YAZ views](../../vaults/authoring/README.md#drawing-a-still) ·
[All scene studies](README.md)
