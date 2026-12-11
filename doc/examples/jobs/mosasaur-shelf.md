# Hānauma shelf

The two jobs in this directory use the mosasaur reef's wide camera.
Set `shelf: true` to use the same habitat with the pass, jaw, or
sunward cameras. The jobs use Slayer's CPU renderer and the existing
TSIS-1 solar spectrum on the source shelf.

The survey grid and mapped hardbottom still supply the broad contours and
substrate. The local frame uses metres, with X east, Y up, Z south and
mean sea level at Y=0. The scene adds small, authored rocky outcrops and
fine sand ripples around the camera path. Rubble and kelp land on the
same seabed triangles the camera sees.

The lower school has 55 chromis and the upper school has 47 sardines.
Each school uses three subgroups with separate phases and headings.
Each subgroup retains its seeded placements and animates its shared
fish skeletons at scene time. The yellowtail retains the original track. The fish and kelp are modern
stand-ins. The scene clock changes kelp geometry around fixed holdfasts
and samples the wind-wave surface with the same seed at each frame.

The CPU tracer uses wave normals for sight rays at the air-water
interface. Direct solar transport still uses mean-normal refraction,
and in-scattering is first order. The tagged solar and diffuse-sky
routes reject additional transparent dielectric boundaries, including
air bubbles. The set has no wave-caustic focusing or diffraction model.

- [Survey grid and substrate provenance](../../../scene/hanauma/README.md)
- [Hānauma water observations](https://repository.library.noaa.gov/view/noaa/33094)

### Direct Sun under a moving wave

The optional Earth-light study uses the same wide camera, exposure and
animal pose in both [phase zero](mosasaur-wave-sun-0.yaml) and
[phase one](mosasaur-wave-sun-1.yaml). The animal clock reads 1.15 s.
Only the surface clock advances one second. For the matched reference
run each recipe with `wave-sun: false`. The reference also varies with
wave phase because the visible interface and underwater path length change.

With `wave-sun: true`, the tracer finds a first crossing from the
mean-normal solar path. The wave's shading normal there supplies the
Snell direction and the incidence angles for Fresnel transmission. The
tracer intersects the corrected ray with the actual water surface for
the attenuation distance and visibility checks.

This single correction approximates a locally planar wave. It does not
solve all paths, compute caustic focusing, or admit extra transparent
boundaries. The default Earth job retains the original mean-normal route.

## Wave focusing

`caustics: true` uses the same staged wave surface and sun direction.
Equal-area incident samples refract at the wave surface and deposit
their relative density on horizontal layers a metre apart. The
renderer interpolates that density into the direct solar term before
water absorption and applies the original shadow tests.

The preview grid resolves a quarter metre across a local 48 m patch,
blends back to the unfocused term at the edges, and limits extreme
multipliers. It models geometric convergence with one reference index.
The diffuse sky route remains unchanged, and the grid omits diffraction
and spectral dispersion.

- [Hieronymi and Macke, wind, waves and irradiance fluctuations](https://os.copernicus.org/articles/8/455/2012/)

`surface: fine-waves` keeps the moving wave recipe and places its
height samples every 25 cm across the 128 m reef patch. The modeled
patch continues to the far-field mean plane.

`camera: underside` looks through the disturbed Snell window.
`particle-phase: true` uses all the Case 1 particle scattering
instead of the transport-reduced coefficient and assigns a
single Henyey–Greenstein phase with the Petzold average-particle
asymmetry, 0.924.

This optical control approximates the directional scattering of marine
particles. It uses the site's representative chlorophyll and a
published phase approximation.

- [Mobley, *Oceanic Optics*, section 6.6](https://ioccg.org/wp-content/uploads/2022/01/mobley-oceanicopticsbook.pdf#page=240)

The encounter job enables the planted shoulder and its vent, the
finer wave patch, and caustic redistribution. The vent uses the
manufactured rise law and opaque bubble highlights so it can share
the validated Earth direct-Sun route.
