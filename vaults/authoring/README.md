# Vaults authoring

A version 1 authoring document gives one world a scene asset, named camera
selectors, authored entities, pins, and generator specifications. See the
[Caprica example](../../testdata/caprica-binary/vaults-authoring.yaml) for
system transfer, underwater, city, flock and crown views of the same
existing populated set.

Its [companion .yaz](../../testdata/caprica-binary/vaults-authoring.yaz)
holds the same authoring values as its `yaz.yaml` and no files.

- `world` identifies the authored world and provides the implicit root.
  A camera's `name` selects a camera in the scene asset. Its optional
  `anchor` gives the ordered entity keys from root to its query scope.
  An omitted or empty path addresses the root. Optional `dependencies`
  name additional authored entities, such as the footing under the city.
- Each entity has a unique authored key and kind. An optional `parent`
  selects another authored entity, giving a hierarchy beneath the root.
  An optional `scale` labels the entity's tier in the scale ladder.
  An optional `selector` identifies a corresponding record in the scene.
- An entity's optional `asset` points to source data for the entity.
  Caprica's city asset documents its placement provenance. The populated
  set uses the first placement from the six-city basin trial.
- Each pin names one key in the entity map. The pin records the authored
  reference. Its runtime meaning belongs to the adapter.
- Each generator records a kind and implementation version. Its optional
  `parent` selects an authored entity. `seed` and `count` are optional
  unsigned 64-bit and 32-bit integers respectively. An explicit zero is
  retained. An optional `spec` points to configuration or source data.
- Caprica's three school specs declare 200 generated fish each. The
  scene asset supplies the existing bounded viewing tank used in the example.

## Scale ladder

The ladder orders scopes from broadest to finest. The figures are
approximate resolution reference points. An entity's tier label supplies
no scene dimensions or rendering precision guarantee. A hierarchy can skip
tiers or nest entities at the same tier, as with a moon orbiting a moon.

| Tier | Reference resolution |
| --- | --- |
| Universe | 10⁹ ly |
| Supercluster | 100 Mpc–1 Gpc |
| LocalCluster | 10 Mpc |
| Galaxy | 100 kpc–1 Mpc |
| StellarNeighborhood | 1 kpc |
| LocallyBoundSystem | 1 AU unresolved or 1,000 km resolved |
| PlanetaryBody | 1 km |
| Terrestrial | 10 m |
| Locale | 1 m |
| Parque | 10 cm |
| Sitcom | 1 cm |
| Ronin | 1 mm |

## The .yaz container

A .yaz is a zip archive. At its root, `yaz.yaml` is the version 1
authoring document. Beside it, the bundle's files sit at their virtual
paths: scenes, `sources.yaml`, binary glTF, profiles and, in time, voxel
files.

The document's `files` mapping lists every file in the archive by
virtual path with the lowercase `sha256` of its bytes. Every listed file
is in the archive and every file in the archive is listed. Scene, entity
asset and generator spec paths name listed files. A bundled file has no
disk fallback. `ResolveAsset` interprets nested references relative to
the referring virtual file and rejects paths that escape the root.

```text
$ unzip -l vaults-authoring-inline.yaz
  Length      Date    Time    Name
---------  ---------- -----   ----
     4586  01-01-1980 00:00   yaz.yaml
    53733  01-01-1980 00:00   manufacture/animals/vertebrates/fishes/fish.yaml
     4769  01-01-1980 00:00   testdata/caprica-binary/hatz-glide.yaml
      ...
    32781  01-01-1980 00:00   testdata/caprica-binary/working-system-populated-epoch.yaml
---------                     -------
   112917                     8 files
```

```yaml
version: 1
world: caprica
scene: testdata/caprica-binary/working-system-populated-epoch.yaml
cameras:
    transfer:
        name: transfer
files:
    manufacture/animals/vertebrates/fishes/fish.yaml:
        sha256: bd0805797851613a08eacd4a44cd370fb5d5b7365efa4b8d476eb101dda42b76
```

`DecodeYAZ` takes an `io.ReaderAt` and its size. It reads the central
directory and `yaz.yaml` only. A file is inflated when `OpenAsset` opens
it, and its digest is checked as the read reaches its end, so the source
must stay readable while the document is in use. `OpenYAZ` opens a path
and returns the file to close after. `Verify` reads every file through.

Decoding refuses a path that escapes, an absolute or unclean name, a name
given twice, a directory entry no file lies under, a link or any mode
that is not a regular file or directory, an encrypted entry, compression
other than store or deflate, a file `files` does not list, a listed file
the archive does not hold, and bytes after the directory record or an
archive comment.

Reading refuses a digest mismatch and bytes beyond an entry's declared
size. A file may declare up to 256 MiB, all files up to 1 GiB and
`yaz.yaml` up to 8 MiB. A record map can contain up to 1,024 entries and
a virtual path up to 4,096 bytes.

The YAML reader rejects multiple YAML documents, duplicate and unknown
keys, explicit tags, anchors and aliases. The [JSON Schema](schema.json)
describes document shape. The Go reader also checks cross-references
and the container.

`EncodeYAZ` writes `yaz.yaml` first and then the listed files in name
order, read from an `fs.FS` and held to their digests. Every entry is
deflated at the best compression level and carries the date 1 January
1980, mode 0644 and no extra fields, and the archive has no comment. The
same document and files give the same bytes with the same Go and YAML
library versions.

A document with no `files` names its assets beside the authoring file,
as the YAML example does. Supply an `os.Root` for that directory to
`Document.OpenAsset`. Such a .yaz holds `yaz.yaml` alone.

## Packing a folder

```sh
slayer vaults pack FOLDER --out FILE.yaz
slayer vaults unpack FILE.yaz FOLDER
```

`pack` reads `FOLDER/yaz.yaml`, written without `files`, lists every
regular file under the folder beside it, validates the document as
decoding would, writes the archive and reads it back before it takes
the name. A link or other special file is refused. Dotfiles, dot-folders
and the archive itself are left out, and each is said on standard error.

Names that differ only in case, as `A.vox` and `a.vox` or `YAZ.YAML`
beside `yaz.yaml`, are refused at packing and decoding: a filesystem that
folds case holds them as one. An archive file over `MaxArchiveBytes`, the
limits above and 64 MiB for headers, is refused before it is read.

`unpack` writes the archive's `yaz.yaml`, without `files`, and its files
into a new folder beside the target, gathers it again, and renames it
into place; a failure leaves nothing. The target must be absent or
empty. `Gather`, `EncodeYAZ`, `Unpack` and `UnpackFolder` do the work.

The [inline Caprica example](../../testdata/caprica-binary/vaults-authoring-inline.yaz)
holds the exact populated set, its four neighboring Hatzegopteryx pose
profiles, the sardine profile at its existing virtual repository path,
and the city provenance file. The test that keeps both Caprica
companions packs them from the tracked sources and compares the bytes.

To regenerate them, run:

```sh
SLAYER_REBUILD_CAPRICA_YAZ=1 game test -- ./vaults/authoring -run '^TestCapricaFixturesArePacked$'
```

## Shots

A view's optional `when` gives the moment it is drawn at:

```yaml
cameras:
  spring-noon:
    name: washington-across
    scene: spring.yaml
    when: {date: "2026-03-20", timeofday: 1200, utc-offset: {value: -4, unit: h}}
```

`date`, `timeofday` and `utc-offset` mean what the scene keys of those
names mean. Drawing the view writes them over the scene it names before
staging, so one scene file serves many dates. The sun is worked as it
would be from the same keys written in the file, to the bit.

A `when` needs a view with a `scene`: the document's own scene is drawn
as a space world, where no sun is worked. The scene must be one YAML
document and say a `location`. A `when` over a scene that says its sun's
`azimuth` or `altitude` is refused. `timeofday` is a plain integer, with
no leading zero, no fraction and no base.

The authoring reader checks those forms. `CheckShots`, in vaults/caprica,
writes every `when` over its scene and has the set reader read it, so a
date, clock time or offset the scene keys refuse is refused by name.
Packing runs it, and so do a draw and the catalogue before they read.

## Drawing a still

```sh
game run slayer -- draw $SLAYER_SETS/caprica-binary/vaults-authoring-inline.yaz \
  --camera underwater --width 96 --height 60 --rays 1 --out /tmp/caprica.png
```

Pass the Vaults view key to `--camera`. Slayer resolves it to the set
camera and stages the bundled world, at the view's `when` if it gives
one. The set provides geometry, animation state and camera media. The
Vaults hierarchy, anchors, dependencies, pins and generators serve the
catalogue inspector. The draw reads the scene and its profiles from the
bundle.

A view with no `scene` draws the document's scene, which must be a space
world with explicit `light: none`. That route refuses terrain, mesh
imports, file-based compositions, separately authored planets,
groundless air, HUD themes, set text, scripted recipes and stands. Space
scenes may use local actors or body-attached actors, but may not mix
them.

Local gadget assemblies can be catalogued as `gadget` entities; `group`
entities with no selector provide hierarchy without geometry. This
catalogue does not apply its overlays to the scene being rendered. The
catalogue's `OpenGadget` opens an available local gadget entity as a
locket over its recipe revision and provider. A tombstone hides the entity.

The Tidal Basin package, `tidal-basin/tidal-basin.yaz` in slayer-sets,
picks a bundled terrestrial set and its named camera with the optional
`cameras.<view>.scene` field. These views use a terrain-backed daylight
world and read binary glTF assets from the bundle. Slayer checks
the GeoTIFF in its source shelf against the bundled `sources.yaml` pin.

The set notes, `tidal-basin/README.md` in slayer-sets, list the spring
and autumn views and the NinjaFilm fisheye camera.

## Scoped construction documents

[Version 2](construction.schema.json) records a world catalogue through
the `Construction` type and its `EncodeConstructionYAML`,
`DecodeConstructionYAML`, `EncodeConstructionYAZ` and
`DecodeConstructionYAZ` functions. Its .yaz is the same container with
the construction document as `yaz.yaml` and no other entry. Use the
version 1 codec for the Caprica scene documents above.

Each entity key is its full path beneath the implicit world root. Declare
each parent path and keep child scales equal to or finer than their
parents. Different scopes can reuse a member key. `EntityID` resolves a
path to the same world, parent and member identity Vaults uses. Pins and
other references use these paths.

A compact recipe can record a scope, implementation version, optional
seed, count and string parameters. `RecipeSeed` derives a missing seed
using the recipe name, scope and version. Updating the recipe version
changes that derived seed and preserves entity identity.

Wormhole edges and reference distances live outside the containment
tree. Distances are in light-years and may carry evidence. Placement and
asset notes can record information still needed to build an entity. A
view names its anchor and signed observation tick relative to the
document's epoch.

A pointing intent can also name its target and choose a direct or
wormhole light path. The format records that request without deciding
the emission event, calculating travel time, orienting a camera or
staging a render.
