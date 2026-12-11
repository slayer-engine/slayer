# Organic voxel face study

The stock and voxel-fitted portraits share the model seed, pose, camera,
lights, skin materials and renderer. The walrus starts from Slayer's
implicit hide, the harbor seal from its native loft, and the human from
the adult anatomy study. The two pinnipeds use the checked-in
`manufactory/manufacture/animals/vertebrates/mammals/pinnipeds/profiles.yaml`.

The voxel version samples closed surfaces into a three-dimensional grid and contours
them with the default fitted smoothing at 0.9. It samples walrus at 7 mm, harbor seal at
3.5 mm, and human at 2.35 mm. Fine whiskers, fur and the seal's open lip geometry use
the native surfaces. Rest-space paint coordinates transfer from the nearest source
surface. Cropping the grid to the portrait saves work and can remove some peripheral
geometry, including parts of the flippers.

Build with `game build voxel-face-study`. The `draw` verb's positional
arguments are subject, geometry mode, pinniped profile, output PNG, width,
height and renderer. The final gallery used the CPU at 660 × 720 per
portrait and two samples per axis. The GPU probe refused the harbor seal's
rest-space fur material.

## Direct sculpt

The sculpts are in `manufactory/bioforms/facesculpt`; this command calls it.

The `sculpt` mode evaluates hand-authored signed fields in three-dimensional
voxel lattices. It composes the skull, cheeks, neckline, brows and muzzle as
soft volumes, then carves apertures and creases. Eyes, nose leather, ivory and
vibrissae are separate assemblies where appropriate. Each strand has its own
oriented lattice at a pitch suited to its radius. The human study depicts an
original face with downcast eyelids and swept hair.

The direct mode uses its own geometry, material recipes, proportions and
camera placements. The `PROFILE` argument remains in the shared command
signature and is unused for this mode. Stock renders share the studio lighting
setup for visual comparison. Direct and stock rows use different anatomies
and framing, so the gallery compares visual outcomes across the two authoring
methods.

Visual references were used to judge the forms by eye.

- [Pacific walrus in the water](https://weather.com/news/news/10000-walrus-come-ashore-northwest-alaska-20131002)
- [Squeegee the harbor seal](https://www.si.edu/es/newsdesk/releases/elderly-male-harbor-seal-dies-smithsonian-s-national-zoo)
- [Head of a Young Woman in Three-Quarter View Facing Left](https://www.metmuseum.org/art/collection/search/338794)
