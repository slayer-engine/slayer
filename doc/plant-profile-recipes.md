# A plant from a profile book

a plant recipe reads a species from a book relative to its set. the
[observatory set](observatory-ecosystem.yaml) uses one recipe for a stand
of redwoods. this recipe selects a valley oak in autumn:

```yaml
scene:
  recipes:
    oak:
      plant:
        family: seasonal
        file: ../models/plant-profiles.yaml
        species: valley-oak
      season: autumn
```

`species` is required, but for a tree drawn by stage (below).
`family` selects the construction policy; it may be `seasonal`,
`conifer`, `fern`, or `cactus`, and defaults to `seasonal` when omitted.

The species must exist in the selected family's book. `season` is optional
for seasonal plants and may be `summer`, `autumn`, `winter`, a leaf stage
(below), or `by-date` (below); the other families reject it.

A new species can be added as a profile without adding a Go kind. Each
profile says who authored it and when; `status: picked` records a
modelling choice, while `status: read` or `status: derived` also requires
a `source`.

The reader checks the whole book and refuses an invalid file, missing
species or unknown recipe key. It never falls back to a built-in species
when a requested file cannot be read.

## A tree drawn by stage

Three trees of the Tidal Basin are drawn at every stage of their year: the
Yoshino cherry, the American elm and the London plane. A recipe names the
tree by its binomial, with no file and no family, and says its stage:

```yaml
scene:
  recipes:
    yoshino:
      plant: {species: Prunus × yedoensis}
      season: leaf-out
      bloom: in-bloom
    elm:
      plant: {species: Ulmus americana}
      season: falling
    plane:
      plant: {species: Platanus × acerifolia}
      season: by-date
```

`season` is a leaf stage, or `by-date` (below). With none the tree is in
full leaf. A tree drawn by stage refuses `summer`, `autumn` and `winter`,
saying the stages it takes. It also refuses a `representation`, and a
species it does not draw, naming the three it does.

| leaf stage | drawn |
|------------|-------|
| dormant | bare wood |
| bud-break | bare twigs, a small sparse bud at each leaf's place |
| leaf-out | leaves at 70% of full length, 90% of them out; the Yoshino's in its `leaf-out` colours |
| full-leaf | the full crown in summer green |
| colouring | the full crown in the species' autumn colours |
| falling | 35% of the autumn crown, fallen leaves on the ground |

`bloom` is for the Yoshino, the one of the three that flowers: `none`,
`in-bloom` (flowers open on the wood, over whatever leaves the stage has)
or `petals-down` (the bloom over, petals on the ground under the crown).
The elm and the plane refuse it; their flowers are not drawn.

Bud-break is drawn as a leaf an eighth grown in a bud colour, at about a
third of the leaves' places. A bud tint on the bare tree was the other
way; it was not taken, since a tint on the bark colours the trunk, which
does not change, and the twig tips are where the colour shows.

The Yoshino's leaf colours at each stage that draws leaves, three to a
palette, are authored too:

| palette | stage | the Yoshino's leaf colours |
|---------|-------|----------------------------|
| bud | bud-break | swelling buds |
| leaf-out | leaf-out | bronze, reddish green, yellow-green |
| green | full-leaf | summer, light and dark |
| autumn | colouring, falling | amber, copper, late green |

The elm and the plane have no `leaf-out` palette; leafing out they wear their summer
greens. A full Yoshino crown lays a leaf up to .4 m past where its spray's twig ends;
thin, that leaves leaves floating clear. So a Yoshino in bud or leafing out hangs each
leaf at its twig's tip, with a twig to it.

So does a Yoshino in full leaf, colouring or falling, and its crown is fuller: 22 leaves
to a spray where the old row had nine, each 1.3 times as long, lying .4 of the usual
distance from its twig's end. A twigged Yoshino's finest twigs are three times as thick
as the old row's, so wood shows under the leaves.

Its leaves also glow, so seen from below they stay lit and soft: a
quarter of their colour leafing out, .3 in full leaf, .32 in autumn.
A Yoshino hull leafing out draws its leaves whole, so a distant crown
keeps its colour.

The shares, the colours, the glow, the fullness of the crown and the
litter are authored, by eye.
The litter is about 1,400 leaves
near, 450 as a hull, over a disc of eight tenths of the crown's reach; a
plane's lobed leaf on the ground is drawn with the elm's leaf outline.

The stages the old kinds drew are drawn by them, unchanged:
`yoshino-cherry` is the Yoshino dormant in bloom, and
`yoshino-cherry-bare` its dormant stage. The Yoshino colouring is no
longer the `yoshino-cherry-autumn` row but the staged crown above; that
row is still made as it was.

`american-elm`, `american-elm-autumn` and `american-elm-bare` are the elm
in full leaf, colouring and dormant. The plane at those three stages is
its profile at summer, autumn and winter.

Slayer uses a conservative box for each of its Yoshino and elm models
when planning or framing a catalogue picture. It stays the same across
seeds, seasons and detail levels. Measuring a specimen uses the surfaces
it actually grew. Gophernology supplies foliage and bloom timing by date.

The plane's profile is the Tidal Basin set's authored backdrop plane,
copied into the manufactory with its binomial
(`manufactory/manufacture/london-plane.yaml`). A seasonal plant from a book takes a
leaf stage too, drawn the same way, and refuses a bloom.

In Go, `manufacture.StagedTree(binomial)` gives a tree in full leaf,
`manufacture.WithStage(row, TreeStage{Leaves, Bloom})` draws a tree or a
seasonal plant at a stage, and `manufacture.StagedSpecies` lists the
three.

## A plant by date

`season: by-date` asks [gophernology](https://github.com/janearc/gophernology)
what the plant's leaves and flowers are doing on the scene's date at its
location, and draws the stage that answer gives:

```yaml
scene:
  location: {lat: 38.8483, lon: -77.0342}
  date: "2026-10-10"
  climate-normals: climate/normals-USW00013743.csv
  recipes:
    oak:
      plant: {family: seasonal, species: valley-oak}
      season: by-date
```

It needs four things, and refuses a set that lacks any of them, saying which:

- `species` in the plant's profile, or the tree drawn by stage: the
  binomial gophernology knows the plant by, such as `Quercus lobata` for
  `valley-oak`.
- the scene's `date`.
- the scene's `location`, `lat` and `lon`. The place is taken to be at sea
  level, since a scene on the ground says no height of its own.
- the scene's `climate-normals`: one station's file of NOAA's 1991-2020
  daily normals, from the normals-daily access directory, relative to the
  set. The station must be within 25 km of the location and 100 m of height.
  The file is read with the set, at most 1 MiB, and joins its sources as a
  profile book does.

One table, `drawnStages` in `set/by_date.go`, gives the stage drawn from
gophernology's leaf stage and, for a tree that flowers, its bloom status:

| gophernology's leaf stage | leaves drawn | pre-bloom | in-bloom | post-bloom |
|---------------------------|--------------|-----------|----------|------------|
| dormant | dormant | none | in-bloom | none |
| bud-break | bud-break | none | in-bloom | petals-down |
| leaf-out | leaf-out | none | in-bloom | petals-down |
| full-leaf | full-leaf | none | in-bloom | none |
| colouring | colouring | none | in-bloom | none |
| leaf-fall | falling | none | in-bloom | none |

Petals lie on the ground after the bloom only while the leaves break or
open. In full leaf they are gone, and a dormant tree after its bloom is
the tree past its leaf fall. This is authored: gophernology says when
the bloom ends, not how long its petals lie.

A plant that draws no flowers is drawn with none, and its bloom is not
asked. A profile with `deciduous: false` is in full leaf whatever the
stage. A dormant, full-leaf or colouring seasonal plant is drawn as it is
at winter, summer or autumn.

A stage gophernology does not know is refused, never guessed: the refusal
names the species, the date, the place, the stages it could be, and each
end of the stage with its day or gophernology's reason for having none
(`no_model`, `threshold_not_met`, `missing_climate`, `out_of_range`).

For a tree that flowers, a bloom status gophernology does not know is
refused the same way, naming both ends of it with their reasons. A
`bloom:` the recipe says beside `by-date` wins over the date's and asks
nothing of gophernology's bloom.

A species gophernology does not have, or a place with no station near
enough, is refused in gophernology's own words.

The stage worked joins the recipe's digest, so the same recipe on a day
of another stage is a different recipe. An explicit season or leaf stage
is drawn as it says and asks nothing of the date.

A scene that names `climate-normals` with no plant by date is refused,
since nothing reads them.

The [tree allometry profiles](model/vegetation/tree-allometry.md) add
hundreds of binomials to the geometry catalogue. The installed
Gophernology catalogue determines which of them can be drawn by date.
Use an explicit season for a species or place without the necessary fits.

`species` is optional in a seasonal profile, and nothing in the plant's
shape reads it. The built-in book names it where the row's kind is a
binomial, and for the valley oak; alder, poplar, manzanita, chaparral brush
and joshua tree name none, since each is a genus, a habit or a name two
species share.

Fern profiles include an `anatomy` block for crown span and radius, stalk and
leaflet taper, and leaflet reach, shortening, girth and minimum width. All
fields are required and checked. Frond lean and variation, paired leaflet
placement and the stem tessellation remain fixed family construction choices;
the embedded generic fern is authored scenery, not a measured species.

A checked conifer book can also select a loose shoot, using
`plant: {family: conifer, file: ../models/conifer-profiles.yaml, species:
coast-redwood, representation: shoot}`. Coast redwood and giant sequoia
support this representation; the other current conifers and plant families
refuse it. Omitting `representation` keeps the whole plant.

The book is read and validated with the set. Its bytes participate in the recipe and job
render keys, and the checked set is frozen for a draw and its resume. Editing a book
changes those keys; an already read job keeps its snapshot. Foliage cells are shared
only within a checked book and keyed by the geometry of the foliage, detail and variant.
Two versions with the same species name do not share the wrong leaves. Species names do
not control scene behavior: a profile named `fire` remains a plant, not a fire.

A tower or a tree-bearing clustered city can use the same seasonal book for
its planted trees:

```yaml
scene:
  recipes:
    planted tower:
      kind: tower
      pins: {skin: concrete, planted: true, storeys: 30}
      tree-profiles: {file: ../models/plant-profiles.yaml}
    green city:
      kind: city-clustered-green-10000
      tree-profiles: {file: ../models/plant-profiles.yaml}
```

The file path is relative to the set. `tree-profiles` is also supported by
`city-clustered-night-10000`; other city kinds and unrelated recipes refuse it. The book
must contain every species that the selected tower or city can choose.

An explicitly named missing, invalid, or incomplete book is refused; when the field is
omitted, the existing embedded profiles are used. Its exact bytes join the recipe and
job keys, and an opened job keeps the checked book for staging and resumption even if
the source file later changes or disappears.

Books are limited to 1 MiB and 256 profiles. A seasonal plant with more than
100,000 foliage attachments is refused rather than truncated. Authored
numerical figures are bounded; seasonal plant axes and roots are checked
before they are used. Seeds preserve the existing draw order for unchanged
profiles; changing the structure of a profile can change its seeded result.

Conifer needle lengths may name two measured `length-references`. The reader
checks their source, units, and values against the research catalog. Read or
derived profile values without verified named references remain valid; they
are authored provenance, not verified measured-number counts.

The registry-based maturity report does not list profile-backed species.
Catalogue inventory can measure its profile-backed cards: it includes the
selected profile descriptor and a source identity derived from the card and
the exact checked book bytes, along with geometry counts and limitations.
It does not turn authored profile provenance into measured-number counts.

Numeric profile values must be present and non-null, including every color channel; zero
is a value where the field's range permits it. Seasonal `roots` and conifer `shoots`
blocks may be omitted. If supplied, their numeric fields must be complete. A seasonal
profile may omit fields for its other foliage form, and a plant without a leader may
omit `leader-gain`. Books contain one YAML document and do not use null values or YAML
merge keys. Regular YAML aliases may be used.

In Go, `manufacture.ReadPlantProfiles(path, bytes)` gives a checked seasonal
book and `book.NewPlant(name)` constructs a species from it. The other
families expose `ReadConiferProfiles`, `ReadFernProfiles`, and
`ReadCactusProfiles`, with corresponding `NewConifer`, `NewFern`, and
`NewCactus` methods. Named methods such as `book.NewValleyOak()` select a
known species without embedding its data in the constructor.

`manufacture.WithSeason` applies a season where supported, and
`manufacture.FoliageOf` gives a seasonal plant's or a staged tree's
species, whether its leaves fall, and whether it draws flowers.
