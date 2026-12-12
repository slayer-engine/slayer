# Caprica

![A bright, molten globe above the curved cloud limb of Caprica.](../media/caprica-fresno.jpg)

Fresno is the bright body. Caprica is the world beneath the camera. This
shot asks what it would look like to stand above the clouds of a rocky
planet whose nearby source of light is a fictional molten body.
[Caprica look book](../caprica-lookbook.md)

## From a binary to a point of view

The set starts with a main-sequence star and a white dwarf. The primary's
birth mass and age go into a stellar model that supplies its radius,
temperature and luminosity. The white dwarf's mass, temperature and radius
are inputs. Slayer derives its luminosity from the Stefan–Boltzmann law,
using the surface area times σT⁴. The remnant uses
an authored state at the chosen epoch.

[Binary generator](../../scene/generate/binary.go)

The star pair follows a Kepler ellipse about its centre of mass. The
separation is partitioned by the masses, and the set's epoch selects a
position on that ellipse. The released pair uses a 9.2 AU semi-major
axis and masses of 2.45 and 0.62 times the Sun's mass. Kepler's relation
`P² = 4π²a³ / G(M₁ + M₂)` gives a period of about 15.9 years for the
pair.

Caprica orbits the molten body in a separate circular, locked
orbit. A locked rotation means a turn
takes one orbital period, keeping the same face toward the illuminant.
The code uses the resolved orbital radius and both masses to compute
that period. The model uses specified orbits and an epoch.

Long-term stability, tidal evolution and perturbations would need a
dynamics model of their own.

[Released scene](../examples/system-book/caprica-fresno-pair-v1.yaml) ·
[Caprica orbit code](../../set/drop_orbit.go) ·
[NASA on Kepler’s laws](https://science.nasa.gov/solar-system/orbits-and-keplers-laws/) ·
[NASA on tidal locking](https://science.nasa.gov/moon/tidal-locking/)

## Why the limb glows

A ray grazing the planet passes through a longer path in the air than
one looking straight through the shell. Slayer's air model makes
density fall exponentially above the surface and truncates the shell
at six scale heights. In this set the 17 km scale height, RGB tint and
loss per kilometre are explicit choices. At 17 km the density is
about 37% of its surface value. The air shell ends at 102 km.

Clouds span 3 to 18 km, with coverage and texture supplied by a seeded
pattern. The tracer evaluates the light through those fields. The rim
and cloud deck depend on the camera and illumination as well as on
those choices.

[Air density code](https://github.com/slayer-engine/scrith/blob/main/scene/medium/air.go) ·
[Cloud shell staging](../../scene/bodies/bodies.go) ·
[Surface and volume passes](../renderer.md#separate-surface-and-volume-passes)

The generator can derive a radius, surface gravity and equilibrium
temperature from a planet's inputs. That equilibrium temperature is
a whole-planet estimate. It leaves day-to-night circulation, chemistry
and weather evolution outside the model.

The rendered wisps and Fresno's surface markings are authored
depictions of wind and molten crust. The released scene reports that
its assumed radioactive heat source would have decayed too far to
account for the molten state at the chosen age.

[Planet generator](../../scene/generate/planet.go) ·
[Atmospheric scattering reference](https://ebruneton.github.io/precomputed_atmospheric_scattering/index.html)

## The quarter-phase banner

The [Slayer banner](../../README.md) crops a 1080 × 960 portrait.
The camera looks across the boundary between day and night, where
low sunlight picks out the tops of the clouds.

The original study used the `02-quarter` camera in a separate look book
scene. These are its camera and film settings. For a complete job in
this checkout, try the [Caprica and Fresno pair](../examples/system-book/caprica-fresno-pair-v1-job.yaml).

```yaml
renderer: gpu-native
shortcuts: {restir: off}
film: {preset: half-portrait, rays: 3, wide: 40, exposure: 0.0013}
camera: {name: 02-quarter}
```

## One trace and two prints

![The same camera on Caprica and Fresno at low and high exposure. The left keeps cloud texture. The right reveals more stars and clips the day side.](../media/caprica-exposures.jpg)

In this second view of the system, the −2 stop print keeps cloud detail.
The +2 stop print brings up the starfield and clips the bright limb.
Both come from one 800 × 800 native Metal trace on v0.1.10. Only the
print exposure changes between the two developments.
The opening gallery image is a separate shot.
[Reproduce the comparison](../../EXAMPLES.md#develop-one-frame-twice)

[All scene studies](README.md)
