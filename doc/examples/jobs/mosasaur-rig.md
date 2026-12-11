# Mosasaur sculpt, skeleton and paint

The existing skin is the dimensional starting point. The voxel field
replaces the outer contour from the upper skull through the trunk.
The mandible, teeth, tongue and eyes have separate geometry. The
studio job `mosasaur-rig` takes `view: bones | skin | jaw | head |
head-front | shoulder | paddle | overhead`, `voxel-sculpt`,
`skin-finish`, `paint-seed` and a `gape` in radians.

The new rig starts with a skull and mandible joint, a regional axial
column with a downturned caudal axis, paired ribs and four girdles
with limb and digit bones. Joint spacing and bone thickness are
authored for this skin.

The vertebral frames follow the established swim-angle law. Axial skin
binds to the two adjacent frames from rest-space X. Jaw, teeth and
paddles have explicit owners so nearby surfaces cannot be picked up by
the wrong limb.

The paint seed varies the tint, flank markings and mottling in rest
space so a pose carries its coat. The seed leaves teeth, eye and mouth
lining separate. A zero seed selects the plain reference coat.

Hānauma daylight in `mosasaur-reef` uses the pinned TSIS-1 spectrum
and the existing Earth air solver. We picked 5 September 2006 at
11:36 HST from the site's EPA water survey. The direction is
computed at that station. The wind speed is the survey's 10 knots.
Direction and fetch are authored wave inputs. Preview skylight
solves one million photons per band.

The water uses a representative 35.17 practical salinity, 24 °C and
0.12 µg/L chlorophyll from Smith et al.'s separate Hānauma transect.
The salinity is capped at 35 only in the Quan–Fry refractive-index
fit. The measured properties inform a uniform water model. Absorption
uses Pope and Fry, and reduced first-order particle scattering uses
the same Case 1 approximation as the existing kelp control.

Sunlight uses the modeled surface intersection. In `mosasaur-reef`,
`wave-sun: true` uses a local normal for direct solar refraction and
the Fresnel split. `caustics: true` also projects direct sunlight into
a local grid of shallow receiver planes. The sky and Sun supply the
first-order scattered light.

- [Mosasaur skeletal regions and fossil completeness](https://onlinelibrary.wiley.com/doi/10.1111/pala.12381)
- [Mosasaur tail fin and soft-tissue evidence](https://www.nature.com/articles/ncomms3423)
- [EPA Hanauma Bay station](https://waterqualitydata-wjc-vip.epa.gov/provider/STORET/NARS_WQX/NARS_WQX-HI06-0042/)
- [Smith et al., Hānauma water observations, figures 10–12](https://repository.library.noaa.gov/view/noaa/33094)

## Swimming comparison

The rig scene exposes `stroke: tail` and `stroke: pectoral` under the
same camera and neutral lighting. The reef uses the pectoral trial by
default. `steer` applies a signed rear-paddle trim, with small
corrections to fore stroke and trailing tail. The pectoral recovery
folds at the elbow and feathers at the wrist.

Skin across the stalk and blade binds to the same span-driven weights,
and the body skin around the socket shares part of the limb rotation.
The reef path has a timed forward surge and bank. The jaws hold at
0.63 radians through the turn and close over both tooth rows. Both modes
are authored kinematic studies. Fossil evidence favors the tail-led
control for sustained swimming in derived mosasaurines.

The `skin-finish` switch adds shallow overlapping relief and wet
sheen around the reference coat. The finish is projected through
the posed rest-point mesh and fades as the pixel footprint grows.

The broad smoother flank and restrained leathery details use
cetacean and crocodilian cues. Fossil scale measurements from
other mosasaurs inform the scale size, while the colors and
fold shapes are authored.

- [Lindgren et al., mosasaur tail-fin anatomy and propulsion](https://www.nature.com/articles/ncomms3423)
- [Lindgren et al., three-dimensional Ectenosaurus skin](https://pmc.ncbi.nlm.nih.gov/articles/PMC3217950/)
