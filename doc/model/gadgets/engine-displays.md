# Engine displays

`wide-v12` is the Manufactory specimen of a 120° V12. The
[recipe](https://github.com/slayer-engine/manufactory/blob/main/manufacture/wide-v12.yaml) gives 12 cylinders, 125 mm bore,
45 mm stroke, five valves and three plugs per cylinder. Swept displacement
is 6.627 L. The head fittings show 60 hydraulic actuators, 36 plug caps and
12 direct-injector caps.

The studio assembly puts the centrifugal supercharger on the front drive. Its common
charge duct forks to the two valley turbos. Each turbo leads to one structural air–water
exchanger and then to the intake runners on its bank.

The position, scale and strength suggested by the exchanger mounts are visual choices.
The circuit also depicts a crank generator serving the electrohydraulic module and
electric dry-sump pump. The reservoir, return lines and the air and propane manifold
with pre- and post-turbine bosses are static geometry.

## Assemble the whole Wide V12

The assembled set (wide-v12.yaml, in [Assets](https://github.com/slayer-engine/assets/blob/main/models/gadgets/wide-v12.yaml)) places the
complete engine on its display feet. Its six split-pin throws and twelve crank-slider
linkages share one scene-time drive. The short block slips seven main bearing bores and
twelve staggered cylinder liners around the cranktrain. The long block mates the two
revised heads to the deck datums. The outside uses the same authored front drive, turbo,
exchanger, intake and service builders as the kit.

The assembly stages set (gadgets/wide-v12-assembly.yaml) has cameras for the rotating
assembly, short block, long block and cutaway. The cutaway opens the right-bank liners
and crankcase and shows the long block with the right head and external accessories
removed. In an engine recipe, select `rotating-assembly`, `short-block`, `long-block`,
`assembled-engine` or `assembly-cutaway` as the component.

The linkage moves at one turn per second for inspection. Valve faces,
turbo wheels and the service hardware are display geometry. The
assembly fit report checks crankpin and wrist-pin seats, main
bearings, piston guide engagement and both head decks.

### Firing order

The Wide V12 uses the Mercedes-Benz M120 order
**1–12–5–8–3–10–6–7–2–11–4–9**. Number 1–6 on the right bank
and 7–12 on the left, front to rear on both. Each event marks
compression top dead centre, at 60° intervals over a 720° cycle.
[Mercedes-Benz engine diagnostic manual, C 47/16](https://mercedes-bulgaria.com/Download/repairs/Diagnostic/Engines/Diagnostic%20Equipment/All%20Engines%20104%2C%20119%2C%20120.pdf)

In this 120° engine, the corresponding left and right cylinder
axes are 120° apart. The left journal leads the right by 60° at
each throw, so their top-dead-centre positions are 60° apart.

`crank-phases-deg` provides the right-bank angles from front to
rear, and `left-crankpin-lead-deg` gives the offset. The recipe
reader checks the full `firing-order` against both banks' journal
angles. The single-throw bench still illustrates a common pin.

## Draw the rotating throw

Open the rotating throw set (gadgets/wide-v12-throw.yaml)
through a normal Slayer still job. Select the `bench` camera for the
whole fixture or `axial` to see the rod seats from the side. Set the
job's scene time with `at: {value: 0.25, unit: s}`. The display turns
once per second and the fixture stays on its mount.

The recipe's `rotating-throw` block gives 68 mm between the inner faces of
the crank cheeks, 18 mm per rod seat and 32.5 mm between the banks'
cylinder centre planes. The crank radius is half the recipe stroke.
The shared pin carries the two rod bearings on separate axial seats.
Each piston has a hollow pair of wrist-pin bosses and a separate pin.
These are authored display dimensions.

`VEngineThrow.PoseAt` returns local poses and fit comparisons, and
`MountsAndBounds` returns the mount and a conservative bound for the
full rotation. A [gadget Locket](../../../vaults/gadget/gadget.go) can
serve both queries for a particular recipe revision. The renderer
places immutable local meshes through `thing.Motion` on its normal
scene clock.

## Edit a V display

Copy the recipe, change its dimensions, counts or accessory switches and
point a set recipe to the copy. Paths are relative to the set file.
The set includes the exact sidecar bytes in its recipe digest.

```yaml
recipes:
  my engine:
    engine: {file: my-engine.yaml}
set:
  things:
    engine on display: {recipe: my engine, seed: 5, complexity: demo, east: 0, north: 0}
```

Set `exploded-cylinder-bank: true` to lift one head and reveal six 125 mm
open liners in the Wide V12, with alternating piston witnesses parked
45 mm apart. Changing the recipe changes those two dimensions directly.

The studio set (gadgets/wide-v12.yaml) is ready to draw.
Go callers can use `manufacture.ReadVEngineDisplay`, followed by
`manufacture.VEngineDisplay`, or pass a typed
`manufacture.VEngineDisplaySpec` directly.

## J58 bypass ducts

The catalogue’s J58 and test stand use 130 mm display ducts where the
earlier model used 75 mm. The authored display envelope is 1.58 m. The
published research and the historical dimensions remain recorded in
[the original J58 book](https://github.com/slayer-engine/manufactory/blob/main/manufacture/j58.yaml).

A set can choose both dimensions. The constructor refuses a case, mount
or stand intersection. The kind selects the loose engine or its stand.

```yaml
recipes:
  engine on the stand:
    j58-display:
      kind: j58-test-stand
      bypass-diameter-m: 0.13
      envelope-m: 1.58
```

## Inspect the J58 components

The J58 component study (gadgets/j58-components.yaml) has
cameras for the complete engine, exposed and exploded cores, and seven
isolated sections. The combustor view shows the modeled fuel manifold and
bosses. The afterburner view shows the cone, spray rings and flame holders.

Set `component` on a `j58-display` recipe with `kind: j58` to select
`case`, `bypass-ducts`, `compressor`, `combustor-manifold`, `turbine`,
`afterburner`, or `nozzle`. Put those recipes at the same scene pose
with the same duct and envelope settings to reassemble the model. Use
`exposed` to show the core at its installed positions and `exploded` to
separate its sections along the engine axis.

Use `lit-nozzle` to place the J58 outlet and the same display flame used
by the A-12. The two volumes follow the engine's authored position and
heading with the nozzle.

## Align the Wide V12 kit

The [kit recipe](https://github.com/slayer-engine/manufactory/blob/main/manufacture/wide-v12.yaml) sets the turbo wheel
diameters to 128 mm compressor and 78 mm turbine. The separate centrifugal
supercharger has a 12 in volute (304.8 mm), a 6 in outlet opening (152.4 mm),
and an authored reference flow of 4,400 cfm.

**Gadgets → Engine components** contains the eleven part models. The
fixture preview uses the right bank and the first cylinder of repeated
parts. The assembled model uses the same builders. A set can select the
other bank or any cylinder from the same profile file.

```yaml
recipes:
  left third piston:
    engine:
      file: my-engine.yaml
      component: piston
      bank: left
      cylinder: 3
  crankshaft:
    engine: {file: my-engine.yaml, component: crankshaft}
```

Catalogue inventory emits the component’s named local frames and its
installed frame in engine space, in metres. The entries include both
banks and every repeated cylinder. Each frame gives an origin, three
right-handed axes and unit scale. Go callers can get the same frames
from `manufacture.VEngineComponent` and
`manufacture.EngineComponentReferences`.

To meet a mate, transform the target anchor by its part’s placement,
then pass the child anchor and that target to
`manufacture.SnapEngineAnchor`. It returns the child pose which makes
the two origins and all three axes coincide. These are equal-orientation
mating frames. The drive and service frames can also be used as endpoints
of visible connection pieces.

| Child anchor | Target |
| --- | --- |
| Connecting rod `big-end` | Crankshaft `crankpin-N` |
| Connecting rod `small-end` | Piston `wrist-pin` |
| Intake manifold `runner-N` | Cylinder head `intake-N` |
| Fuel manifold `branch-N` | Cylinder head `injector-N` |
| Hydraulic manifold `branch-N` | Cylinder head `hydraulic-N` |

The turbo, intercooler, and plenum frames mark the ends of the charge
ducts between those parts. The propane/air manifold frames locate the
inert display fittings.

### Cylinder-head layout

The standalone head has a casting with recessed chamber faces on its deck,
two low hydraulic covers above it, and outboard intake and inboard exhaust
references. The five-valve display uses three intake faces and two exhaust
faces per chamber. Valve faces, actuator bodies, plug noses and injector
tips have separate geometry. The positions illustrate the package and its
attachments. They carry no combustion, cooling or valve-clearance result.

## Jet engine assemblies

The jet engine studio (gadgets/jet-engines.yaml) shows
the F110, YJ93, F119, XA102 and F135 in complete, exposed and exploded
views. Each complete model also appears under **Gadgets → Engines**.

A `jet-display` recipe takes a `kind` of `f110`, `yj93`, `f119`, `xa102` or `f135`.
Leave out `component` for the complete assembly, or select `case`, `fan`, `compressor`,
`combustor`, `turbine`, `exhaust` or `nozzle`. The YJ93 turbojet starts at the
compressor. Put each component at the same world pose to show them in their installed
positions. The `exposed` view omits the case and `exploded` spaces the same modules
apart along the engine axis.

```yaml
recipes:
  f119 turbine on display:
    jet-display: {kind: f119, component: turbine}
```

These are static visual studies with authored dimensions, detail and
finishes. The F135 depicts the conventional-takeoff configuration. The
XA102 depicts a concept with an illustrative interior. Manufacturer and
museum references are recorded on the corresponding catalogue cards.

## Afterburner display plumes

Set `afterburner: true` on a complete `jet-display` recipe to attach a
one-sided volume to its exhaust outlet. The narrow luminous cells pulse
with scene time inside a softer, fading halo. Stock placement carries
both fields with the same transform as the model.

The afterburner studio (gadgets/afterburner-study.yaml)
shows the effect on the F110 turbofan, YJ93 turbojet and the early WS-110A
exterior study. The aircraft carries four outlets and retains its
floating wingtip panels. Its proportions are interpreted from
[Exhibit 2 in North American Rockwell report SD72-SH-0003](https://ntrs.nasa.gov/api/citations/19950002359/downloads/19950002359.pdf).

The plume is a visual effect inspired by
[NASA's X-59 photography](https://www.nasa.gov/image-article/diamonds-from-nasas-x-59/).

## A-12 Oxcart flight study

The A-12 studio (gadgets/a12-oxcart.yaml) uses
`jet-display: {kind: a12-oxcart}` for the complete aircraft. The
`afterburner: true` option places plume effects at both J58 exhaust
frames. The `component: cutaway` view opens the aft starboard nacelle
to show the existing J58 display at the same installed pose.

The skin, canopy, nacelles and tails are authored for visual inspection
using [CIA museum photographs](https://www.cia.gov/legacy/museum/exhibit/a-12-oxcart/)
and [the Intrepid Museum exterior](https://intrepidmuseum.org/12-preservation).
The visible supports in the cutaway connect to the Slayer J58 model's
mount pins. The geometry represents display proportions.

## Mechanical engine assemblies

The mechanical engine studio (gadgets/mechanical-engine-assemblies.yaml)
has installed and exploded views of the five engines below. A
`gadget-engine` recipe takes a kind and an optional component. Omit
`component` for the installed engine or use `exploded` for the display
with the modules separated.

| Kind | Selectable modules |
| --- | --- |
| `merlin-v12` | `stand`, `crankcase`, `reduction-drive`, `rear-drive`, `induction`, left and right `-bank`, `-cover` and `-exhaust` |
| `shvetsov-ash-73tk` | `stand`, `crankcase`, `front-drive`, `front-row`, `rear-row`, `front-cylinder-1` through `front-cylinder-9`, and the corresponding rear cylinders |
| `kuznetsov-nk-12` | `stand`, `power-section`, `front-casing-band`, `exhaust`, `left-accessories`, `right-accessories`, `spinner`, `forward-propeller` and `aft-propeller` |
| `desmosedici-stradale` | `stand`, `crankcase`, front and rear `-bank`, `-cover` and `-outlets`, `left-side-cover` and `right-side-cover` |
| `detroit-diesel-8v-71` | `stand`, `oil-pan`, `crankcase`, `blower`, `blower-cover`, `bellhousing`, `accessory-drive`, left and right `-bank`, `-cover` and `-exhaust` |

```yaml
recipes:
  rear cylinder row:
    gadget-engine: {kind: shvetsov-ash-73tk, component: rear-row}
```

A named module uses the installed engine's origin and orientation.
Selecting a bank or row also includes its descendants. Scene authors
can use the same placement for complementary modules to assemble them.
`manufacture.EngineGadgetModules` returns the module hierarchy and
installed mount frames for Go callers. These static assemblies use the
geometry already authored for the Manufactory specimens.

### Nissan and Mazda assemblies

The road-engine studio (`japanese-engine-assemblies.yaml`, in [Assets](https://github.com/slayer-engine/assets/blob/main/models/gadgets/japanese-engine-assemblies.yaml))
uses the same `gadget-engine` recipe for `rb26dett`, `sr20det`,
`mazda-13b` and `mazda-20b`. The Nissan engines have a selectable
`rotating-assembly`, individual `piston-N` and `rod-N` modules,
`camshafts`, `cam-cover`, intake, exhaust and one or two turbo modules.
The Mazda displays depict the 13B-REW and 20B three-rotor configurations.

Their `rotor-stack` contains individual `chamber-N`, `housing-N`,
`rotor-N` and intermediate plates. The `eccentric-shaft` is separate.

These are static display geometries with parked internals. The gallery
uses the same mounted modules in its assembled and exploded views.
The catalogue cards link the manufacturer references.
