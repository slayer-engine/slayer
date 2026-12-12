# Vehicle profiles

A vehicle is a host with an authored body, fixed installation frames and moving parts. Slayer uses the same scene-time motion for its wheels, duct fans, propellers and rotors as for the engine assemblies. A vehicle can be staged at any scene pose. The stage pose composes with the individual parts' motions.

Use the same constructor for an aircraft, a car chassis or a ground-effect craft. The Tern utility twin, `tern-utility-twin.yaml` in [Assets](https://github.com/slayer-engine/assets/blob/main/models/vehicles/tern-utility-twin.yaml), is a new design defined completely in a sidecar. The showcase set, [`showcase.yaml`](https://github.com/slayer-engine/assets/blob/main/models/vehicles/showcase.yaml), also places the built-in vehicle profiles.

```yaml
recipes:
  utility-aircraft:
    vehicle: {file: tern-utility-twin.yaml}
  race-chassis:
    vehicle: {kind: ariel-atom-4-chassis}
```

A new YAML sidecar uses the same [profile schema](https://github.com/slayer-engine/manufactory/blob/main/manufacture/vehicles/vehicle.schema.json) as the built-ins. Names under `parts` are unique paths. Positions and dimensions are in metres, with +X right and +Y up. Aircraft and car profiles face −Z. Truck profiles based on the original truck chassis face +Z. Turn angles are in degrees about local X, then Y, then Z. Finish names select the common display palette, and `paint` and `trim` specify linear RGB.

| Shape | Profile coordinates |
| --- | --- |
| `body` | Each section is `[z, half-width, lower-y, upper-y]`. Optional `count` sets the number of facets around the cross-section. |
| `tub` | Each open section is `[z, outer-half-width, floor-y, lip-y, inner-half-width, interior-floor-y]`. This makes a cockpit with a real opening. |
| `foil` | Each section is `[span-x, centre-y, leading-z, chord, thickness]`. Turn the resulting panel to make a fin. A drop or rise in centre height can form a tip or dihedral. |
| `box` | `size: [width, height, length]`, centred on its attachment. |
| `beam` | An ordered set of 3D `points` and a tube `radius`. |
| `wheel` | `size: [radius, tyre-width, 0]` with a spoke `count`. Its local +X is the axle. |
| `duct` | `size: [outer-radius, inlet-radius, length]` with a shaft along local +Z. Optional `count` adds a visible rotating fan. |
| `duct-loft` | Each station is `[z, x-centre, y-centre, half-width, half-height, corner-radius, wall, rake-deg]`. Open rims join the inner and outer surfaces into one closed shell. |
| `rotor` | `size: [radius, root-chord, thickness]` with a blade `count` and shaft along local +Z. |
| `stock` | A built-in manufactured component named by `stock`. It keeps its own looks and time-sampled motion at the specified local placement. |

Sections are ordered by their longitudinal or span station. Use `mirror: true` for a left-right pair, or `repeat` with `step: [dx, dy, dz]` for a row. Give a moving part a signed `rate-hz` to set its scene-time rotation or zero to hold it. Each moving part uses its own authored drive, so opposite signs on the same axis give coaxial counter-rotation.

On a `body` or `foil`, `panels: {along: 2, around: 12}` places two bands between each pair of stations, with twelve plates around each band and a continuous inner backing. Each plate is a closed solid and counts as one component irrespective of tessellation. In an installed view, `fit-opening: [4, 7]` opens the top of a panelled body between those zero-based stations. A part marked `fit-cover: true` is removed in that view.

Declare named frames in `mounts` with `at` and optional `turn-deg`. A part can place itself relative to one with `mount`. The same frame is available to Go callers through `manufacture.VehicleMount`. A stock part placed by `mount` uses its own origin. Use a bay to mate a named gadget export and check the available space.

```yaml
mounts:
  installation/engine: {at: [0, 0.39, 1.074]}
power-units:
  - {kind: honda-k20c1-atom-display, count: 1}
bays:
  - name: engine
    host-mount: installation/engine
    guest: honda-k20c1-atom-display
    guest-mount: case-datum
    min: [-0.311, -0.25, -0.403]
    max: [0.311, 0.56, 0.403]
    wall: 0.035
    clearance: 0.012
```

The bay mates two stationary named datums and checks six face margins around the guest's conservative full-motion envelope. It also rejects overlap between installed guest envelopes. `display-scale` is an optional uniform scale for a display study. `omit` names guest subassemblies outside the bay, such as a stand or a propeller the host already carries. The checked cavity corresponds to the floor and side walls drawn in `vehicle: {kind: ariel-atom-4-chassis, view: installed}`. The same view works with a vehicle sidecar. The catalogue inventory exposes the mate and the measured margins in `vehicle-installations`. Its scope is the authored display bay and its guests. Whole-vehicle collision, service clearances, and couplings between rotating shafts still need their own checks.

A lofted duct can start with a squared lip and round off toward the rear. Negative rake puts the top of the opening forward. The reader rejects crossed station planes and requires the wall to fit inside the corner radius.

Use `power-units` to identify standalone gadget recipes by `kind` and `count`. The catalogue inventory reports those associations. The power-unit set, `power-gallery.yaml` in [Assets](https://github.com/slayer-engine/assets/blob/main/models/vehicles/power-gallery.yaml), poses each gadget for inspection in its own frame. New display units declare their sources and authored geometry in YAML.

The detailed trucks build on the original chassis dimensions. Their six diesel assemblies use the published cylinder layouts, with authored visible geometry and sampled crank, piston and turbocharger motion. [Oshkosh M977A4](https://oshkoshdefense.com/wp-content/uploads/2018/12/17311_HEMTT-A4-Cargo_LowRes_4.29.2015.pdf) · [KAMAZ export catalogue](https://www.kamazexport.com/download/kamaz-trucks-catalog.pdf) · [Mercedes-Benz U 5023](https://special.mercedes-benz-trucks.com/en/the-extreme-off-road-unimog/technical-data/equipment/engine.html) · [Tatra T 815-7](https://www.tatratrucks.com/underwood/download/files/tatra-force-t815-7t3rc1-8x8-chassis-double-cab_en.pdf) · [Scania R](https://www.scania.com/uk/en/home/products/trucks/r-series/r-series-specifications.html) · [DAF XF](https://www.daf.global/en-us/trucks/daf-xf/daf-xf-driveline)

The intake study, `intake-study.yaml` in [Assets](https://github.com/slayer-engine/assets/blob/main/models/vehicles/intake-study.yaml), compares the F-14A, MiG-29, F-15A, MiG-25 and MiG-31. The Tomahawk profile depicts its exterior at authored display scale. The Williams F107-family casing has its own catalogue entry. [Naval Aviation Museum Tomcat view](https://navalaviationmuseum.org/new-look-for-museums-iconic-f-14-tomcat/nggallery/image/f-14front04/) · [Air Force F-15 photograph](https://www.aftc.af.mil/News/Photos/igphoto/2003053551/) · [USAF Museum MiG-25](https://www.nationalmuseum.af.mil/Visit/Museum-Exhibits/Fact-Sheets/Display/Article/196331/mikoyan-gurevich-mig-25/) · [Smithsonian MiG-25 and MiG-31 archive](https://www.si.edu/object/archives/components/sova-nasm-2006-0034-ref1409)

## Reference subjects

These profiles are exterior and chassis studies. Their smaller shapes, paint, wheel speeds, rotor speeds and propulsion housings are authored for display. Dimensions and views are guideposts for the overall silhouettes. The Atom and F312 expose the chassis and mounting envelopes. The historic cars represent the bodywork and visible fittings.

- Ariel Atom 4 tubular chassis and wheelbase. [Ariel](https://www.arielna.com/arielatom-4-specs)
- Dallara F312 Formula 3 chassis and suspension layout. [FIA homologation list](https://www.fia.com/sites/default/files/tl_11-f3-09.2018.pdf), [Dallara owner’s manual](https://manualzz.com/doc/25547383/dallara-f312-formula-3-car-owners-manual)
- Shadow Mk I Lowline, Auto Union Type C V16, Fiat S76 and Packard-Bentley Mavis 42-litre V12. [Goodwood’s Shadow exhibit](https://www.goodwood.com/grr/event-coverage/members-meeting/5-unmissable-sportscars-at-81mm/), [Audi’s Type C record](https://www.audi-mediacenter.com/en/publications/more/audi-anniversary-dates-2021-1016/download#page=28), [Goodwood’s S76 footage](https://www.goodwood.com/grr/event-coverage/festival-of-speed/video-the-beasts-best-view/), [Mavis photographed at the Pageant of Power](https://www.flickr.com/photos/richard_crawford/4888877654)
- F-104, XB-70 with lowered outer panels, X-1, X-15 and X-31. [USAF museum F-104](https://www.nationalmuseum.af.mil/Visit/Museum-Exhibits/Fact-Sheets/Display/Article/198067/AFmuseum/lockheed-f-104c-starfighter/), [USAF museum XB-70](https://www.nationalmuseum.af.mil/Visit/Museum-Exhibits/Fact-Sheets/Display/Article/195767/north-american-xb-70-valkyrie/), [Smithsonian X-1](https://airandspace.si.edu/collection-objects/bell-x-1-glamorous-glennis/nasm_A19510007000), [NASA X-15](https://www.nasa.gov/reference/x-15/), [NASA X-31](https://www.nasa.gov/aeronautics/nasa-aircraft/x-31-demonstrator/)
- Su-57, Su-34, YF-23, F-22, F-15, F-14 with wings spread and MiG-29. [UAC Su-57](https://uacrussia.ru/en/aircraft/lineup/military/su-57/), [UAC Su-34](https://uacrussia.ru/en/aircraft/lineup/military/su-34/), [USAF museum YF-23](https://www.nationalmuseum.af.mil/Visit/Museum-Exhibits/Fact-Sheets/Display/Article/195766/northrop-mcdonnell-douglas-yf-23a-black-widow-ii/), [USAF F-22](https://www.af.mil/About-Us/Fact-Sheets/Display/Article/104506/f-22-raptor/), [USAF F-15](https://www.af.mil/About-Us/Fact-Sheets/Display/Article/104501/f-15-eagle/), [Naval Aviation Museum F-14](https://www.history.navy.mil/content/history/museums/nnam/explore/collections/aircraft/f/f-14a-tomcat.html), [Polish Air Force Museum MiG-29](https://muzeumsp.pl/eksponaty/mig-29-nr-boczny-4109-kod-nato-fulcrum/)
- Ka-50, AH-1Z and MH-53E Sea Dragon. [Kamov history](https://www.rostec.ru/media/news/vertolety-kamova-ot-kuritsy-ka-15-do-groznogo-alligatora/), [Naval Air Systems Command AH-1Z](https://www.navair.navy.mil/product/AH-1Z-Viper), [Naval Air Systems Command MH-53E](https://www.navair.navy.mil/product/MH-53E-Sea-Dragon)
- A380-800 and 747-8 passenger airframes. [Airbus A380](https://www.airbus.com/en/products-services/commercial-aircraft/passenger-aircraft/a380), [Boeing 747-8](https://www.boeing.com/commercial/747-8)
- Alexeyev KM Caspian Sea Monster with eight forward pods and two on the tail. [Photographs in MIT’s aircraft systems course](https://ocw.mit.edu/courses/16-886-air-transportation-systems-architecting-spring-2004/f1f74907f3c14108bbc6c121d95679c5_11_daebc.pdf#page=12)

The power gallery names the gadget assemblies manufactory's registry
holds, as `gadget-assembly: {name: ge-lm2500}`. Slayer asks the registry
for the assembly and its libraries and includes their digests in the job
identity.
A set can still use a regular file path for a local profile.
