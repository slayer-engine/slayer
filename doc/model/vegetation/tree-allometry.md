# Tree allometry profiles

The embedded books have 617 additional seeded tree constructors. The
seasonal book holds 580 broadleaf species in 86 botanical families.
The conifer book holds 37 evergreen needleleaf species in Pinaceae.
In Slash, use **taxa → seasonal** or **taxa → conifers** and look up
the lower-case, hyphenated binomial.

```yaml
recipes:
  beech:
    plant: {family: seasonal, species: fagus-sylvatica}
    season: autumn
  pine:
    plant: {family: conifer, species: pinus-sylvestris}
```

## Source records

- **Dimensions and scientific names.** Tallo v1.0.0, Jucker et al. (2022),
  CC BY 4.0. The profile's source records the sample size, three medians,
  and the reference numbers in the dataset's `Tallo_references.csv`.
  [Dataset](https://doi.org/10.5281/zenodo.6637599) ·
  [Paper](https://doi.org/10.1111/gcb.16302)
- **Leaf form and habit.** The GlobalGeoTree taxonomic catalogue, Mu
  et al. (2026), CC BY 4.0. We used the catalogue's leaf class after an
  exact scientific-name join. Its classifications carry through to the
  profiles. [Paper](https://doi.org/10.5194/essd-18-1379-2026) ·
  [Taxonomic catalogue](https://huggingface.co/datasets/yann111/GlobalGeoTree/blob/main/files/Tree_species_catalog.csv)

SHA-256 of the source files used:

```text
bcd908a65634a07f1a5cac79affc91e10c80ac832d0243efc2b83c8c4c1668cd  Tallo.csv
b7f9d0f65e73b0bcffba32a6a89b67a6c5fd084104dc8f77954236a44da988f3  Tree_species_catalog.csv
```

The join keeps unambiguous binomials with at least 30 records reporting all three
dimensions. Records need a height of at least 3 m, stem diameter of at least 7.5 cm and
positive crown radius. Both Tallo outlier flags must be clear. The medians describe the
paired sample, which can include both planted and wild trees. Existing authored species
take precedence. Palms, tree ferns, screw pines, bananas and related forms need other
branch architectures. Deciduous needleleaf trees need a seasonal needle constructor.

## Construction

The seeded height or scaffold scale spans 88–112% of median height.
The basal radius share starts at 0.6 times median stem diameter divided
by median height in the same units, bounded to the model's working
range. Median crown radius divided by median height sets branch reach.
Tall narrow crowns get a longer clear trunk in the broadleaf book.

Broadleaf branches fork from staggered positions and distribute their
radii with the scaffold's pipe rule. Conifer limbs carry branchlets.

Those statistics drive Manufacture's branching, taper and crown parameters. The final
canopy varies with the seed and with the shared branch and foliage generators. Branch
angles, bark, leaf dimensions, needle arrangement and colours are scenery choices.
Several genera have their own starting shape, such as shorter, narrower birch leaves or
lance-shaped willow leaves. Others share a family or broadleaf default. The conifers use
whorls and physical needle cells, with a picked needle profile per genus.

The seasonal constructors carry the binomial to Gophernology when the
recipe says `season: by-date`. They draw immediately with an explicit
season. The observed dimensions and leaf class supply no calendar fits.
By-date rendering requires Gophernology coverage for the species,
location and date. Evergreen conifers currently draw with needles
throughout the year.
