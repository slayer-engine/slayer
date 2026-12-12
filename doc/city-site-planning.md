# Planning city sites from planetary relief

The `caprica-binary/` plans, sets and jobs in the commands below are in the
[Assets](https://github.com/slayer-engine/assets/tree/main/sets); `SLAYER_SETS` names its folder.

`caprica-place findplace` samples the named generated rocky body's existing
procedural relief in a bounded tangent window, then proposes city centres.

A caller with surveyed or differently generated heights can reuse
`terrain.FindCitySites` directly on a `terrain.Window`. Both routes retain
the explicit author assignments, including any elevation the author
supplied. Assignments reserve space and receive warnings, even when the
sampled constraints would reject a generated candidate at the same site.

## Research and choices

Kummu, de Moel, Ward and Varis measured proximity to mapped surface
freshwater for a contemporary global population grid. About half lived
within 3 km in that analysis. The data excluded small streams, temporary
water and groundwater, and proximity conveyed neither water quality nor
reliable access. This makes water proximity worth measuring independently
of the coast in an Earth-inspired scenario. [Kummu et al. (2011)](https://doi.org/10.1371/journal.pone.0020578)

Henderson, Squires, Storeygard and Weil used nighttime lights as a proxy for economic
activity. They found associations with coasts, navigable waterways and agricultural
conditions, with different relative roles in the groups of countries they studied.

Bleakley and Lin found evidence of persistent settlement near historical U.S. portage
sites, illustrating how a transport bottleneck and history can matter. The scores here
represent separately authored preferences for water and access.
[Henderson et al. (2018)](https://doi.org/10.1093/qje/qjx030) ·
[Bleakley and Lin (2012)](https://doi.org/10.1093/qje/qjs011)

Fang and colleagues found downstream clustering in 70% of the 3,136
basins analyzed, with upstream clustering in the remaining basins.
River-network history, travel cost, and settlement institutions are
outside the current model. These studies concern human activity in
specific Earth settings. Slayer's constraints, weights and reach
distances are artistic scenario inputs. [Fang et al. (2018)](https://doi.org/10.1029/2017EF000746)

The source manifest pins Kummu et al.'s published PDF and the Henderson et
al. working paper as `kummu-et-al-2011-freshwater-settlement` and
`henderson-et-al-2016-geography-trade`. Fetch just those sources via
`game run sources-fetch -- KEY KEY`. The PDF bytes stay on the local shelf.

## Running the Caprica example

```sh
game run caprica-place -- findplace $SLAYER_SETS/caprica-binary/caprica-city-site-plan.json > /tmp/caprica-city-sites.json
```

The example samples a fictional 50 km square around latitude 0° and
longitude 34.75° in the body model's unrotated axes. It requests four
generated sites in addition to one explicit reservation. The seed is
381726. Its chosen shore, freshwater and trade weights are 4, 3 and 2.
The two freshwater and two access markers are invented points. In the
checked run four of 200 candidates were selected. The authored reservation
at easting −7,369 m and northing 69 m retained its exact 38.5 m elevation
and carries a wet-footprint warning.

The search draws cells without replacement and records the original draw order, model
seed, sampled observations, component scores, status and rejection reasons. Each
preference awards `weight / (1 + distance / reach)` where a feature exists.

Shore proximity is the distance to the nearest linearly interpolated sea-threshold
crossing along a grid edge. This includes inland depressions and does not identify
oceans, rivers, navigability, or ports. Freshwater and access use straight-line distance
to the independent supplied markers. A missing feature has no distance measurement and
contributes zero score.

For generated sites the square footprint must fit in the grid and its sampled heights
must clear the selected water level by more than the specified freeboard. A conservative
diagonal gradient bound rejects steep cells. The CLI derives its footprint radius from
the nominal `city-clustered-10000` constructor grid, enclosing its rectangle at any
heading.

With `footprint_radius_cells: 0` it rounds that radius up to the nearest grid step.
Other city kinds and undersized requested footprints are refused. Separation is a greedy
centre-to-centre rule in tangent metres. It provides neither surveyed lot boundaries nor
full polygon intersection checks. A coarse grid can miss small terrain features.

New JSON reports write full-width search, terrain, scene and effective constructor seeds
as unsigned decimal strings. Plans accept decimal strings or legacy integer literals for
the search seed. An older receipt may have numeric values in these fields. Use an
exact-integer JSON reader on the original bytes to recover such values. JavaScript
clients can convert the new strings with `BigInt`. The bounded object seeds and
candidate identifiers remain JSON numbers.

The report carries the set and full sampled-window hashes, complete
height grid, terrain seed and detail, available executable revision,
and effective search settings. `sites.assigned` carries the reservations.
`generated_terrain_anchors` contains the generated subset only, with
each anchor's unrotated body-space XYZ, radial up and constructor seed.

Keep both sections when consuming the report. A partial result still
records every candidate and warning.

This command plans sites. The current Caprica render uses an opaque sphere and
an explicit flat city pad. The planner's relief is a derived height field and
its anchors are not attachment YAML positions. Rendering one of these sites
requires conversion through the planet's epoch orientation, a local city pose,
and a displaced terrain surface matching the planning field. Existing author
assignments and render jobs remain unchanged.

## Explicit artificial-platform trial

A plan can opt into `platform_trial` and request `--format platform-set`.

This supports at most four trial cities and refuses a partial generated
selection. To include an assigned site explicitly, name it once in
`include_assigned` and give the assignment an elevation. The example
explicitly includes the wet-warning reservation. The generated camera
title repeats that warning and the JSON preserves all original assignment
coordinates and warnings.

```sh
game run caprica-place -- findplace $SLAYER_SETS/caprica-binary/caprica-city-platform-plan.json --format platform-set > $SLAYER_SETS/caprica-binary/working-system-city-platforms.yaml
game run caprica-place -- findplace $SLAYER_SETS/caprica-binary/caprica-city-platform-plan.json > /tmp/caprica-city-platforms.json
game run slayer -- assess $SLAYER_SETS/caprica-binary/working-system-city-platforms-job.yaml
```

Write a derived set beside its original so that existing relative profile
paths resolve. The producer appends names to the original scene and refuses
collisions. The example retains the populated system, original Caprica city
and tank, Azure flock, binary, and every existing camera and its optics.

It adds one generated city and one explicitly selected city, their platforms
and named cameras. The optional `preview_keys` setting adds named,
invented local lights for inspecting the platforms. It leaves the actual
stars and all original light parameters in place.

Each site uses the rocky body's authored orientation at
scene time zero. Its city and pad share a checked tangent basis.
Pad dimensions enclose the actual seeded constructor's bounds, and
their tops meet the bottom of the city models. The bases extend beneath
the reference sphere. Contacts are with the artificial pads. The
sampled relief continued to govern site selection and was not rendered.

The finish remains a fixed-epoch CPU trial. Motion, shutter sampling,
and GPU rendering of these attachments are refused.

The JSON contains both the planning and source-set hashes along with the
emitted set SHA-256, exact generated and assigned site coordinates,
epoch offsets and basis vectors, and both object and effective constructor seeds for each
trial. The fitting calculation uses the same seed mix as staging. Original rejected assignments still appear in the receipt even
when they are excluded from the derived set.

Azazel #960 rendered the generated site's CPU camera at 180 × 112 with
one sample per pixel. The clustered city is visible over the platform.

The horizon remains noisy at this resolution. The contact regression
checks the staged city bases and the pad footprints. Rerunning the
generator with the exact staging seed mix left the rendered set
byte-identical. The gallery retains the image, raw, census, plan, source
and both the initial and checked site receipts.

The initial fit used the object seed directly. Independent bounds
checks found identical horizontal extents and lowest heights for
these two objects, while the highest vertices differed by about
1.4 cm and 0.8 cm. That difference did not affect the authored pads.
The verified receipt uses the seed mix that stages the actual geometry.

## Rendered local relief and cut/fill

The two Caprica relief plans use the same 21 × 21 procedural height
window, 2.5 km spacing, and candidate draw as the city planner.
`caprica-city-relief-plan.json` exports the ungraded land triangles.

`caprica-city-graded-relief-plan.json` explicitly requests a single rigid
city on a cut-and-fill grade. Both derive from the original populated
set, retaining its older platform city, fish, Azure flock, binary and
cameras. Each appends a camera and a separately named artistic preview
key. The exact wet-warning reservation remains in both JSON reports.

```sh
game run caprica-place -- findplace $SLAYER_SETS/caprica-binary/caprica-city-graded-relief-plan.json --format relief-set
game run caprica-place -- findplace $SLAYER_SETS/caprica-binary/caprica-city-graded-relief-plan.json
game run slayer -- assess $SLAYER_SETS/caprica-binary/working-system-city-graded-relief-job.yaml
```

The patch builds one open triangulated land surface above the original opaque sphere. A
radial gnomonic grid projects tangent-plane coordinates onto the sampled radius.
Triangles with insufficient sphere clearance are omitted, leaving open sides and holes.

The sphere supplies the background in those gaps. Water geometry, terrain below the
reference sphere, and a continuous planetary surface are outside this local constructor.
Fixed scene time zero and CPU staging are required. Legacy world display, selection,
house and judge routes refuse these sets.

Cut/fill fits the actual staged city seed's entire horizontal bounds plus 20 m. It
projects the rectangle to the grid, then includes all intersecting cells and both
triangles of each. Every covered node's radial position is solved on the same tangent
plane at the selected site elevation.

The constructor raises the city's origin by its measured depth below its origin. The fit
refuses holes, sphere intersections, changes to the outermost sample rows and columns,
and individual sample changes over 100 m. The patch's triangle and epoch-coordinate
tests cover untouched samples, the assembled grid, and the complete grade.

The report contains the original and staged height grids, their separate hashes, the
source set and executable identity, original terrain and scene seeds, epoch body centre
and basis, every changed sample before and after, and the maximum cut and fill. The
rendered grid's hash treats signed zeros as equivalent across YAML. The pose comparison
is separate from the grid hash. Stage checks the actual sphere centre, the patch anchor,
and each metre vertex in the native frame to millimetre tolerance.
