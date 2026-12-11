# Posed subject cameras

`manufactory/bioforms/framing` fits a perspective camera to posed geometry. The caller
supplies the local bounds of each part, its placement inside the subject,
and the subject's placement in the scene. Include every surface that
should fit in the picture, including hair, wings or other attachments.
`ThingsPose` samples the visible parts in existing `thing.Thing` values.
Pass parts whose placements are relative to the supplied root.

The subject's root rotation defines +z as front, +x as its profile side,
and +y as up. Use a root rotation that suits the model's authored axes.
`Suggestions` returns front, three-quarter and profile views in that
order. Three-quarter is 45 degrees around up toward +x. The camera stays
level with the subject's bounds centre, including when its root tilts.

`WorldAligned` instead uses the scene axes for the camera's heading and
up while still following the placed subject.

## Framing and time

`New` takes a time-indexed pose source, a view and camera settings. Set
`Aspect` to the width divided by the height of the picture, including
pixel aspect if pixels are rectangular. Defaults give a three-quarter
view, a horizontal angle of 0.60 radians, a fill of 1/1.13 of the
frame's width and height, and 0.01 scene units of clearance along the
camera axis. The caller can override each framing parameter.

`At` and `Suggestions` ask for the pose at the supplied scene time. The camera aims at
the centre of the world bounds of all transformed part corners. For each corner it works
out the camera distance that leaves both image axes inside the requested fill and the
corner in front of the camera.

It uses the largest such distance, keeping the horizontal field fixed as the subject
moves and changes shape. This generalizes the fit used in the removed `studies/portrait`
program. Bounds of a deformed part must come from the posed geometry for the sampled
time.

Sample with the same scene time used to pose the rendered subject. The
tracker has no playhead and does no smoothing. Changes in the pose,
provided bounds or root heading can produce abrupt camera moves. Use a
source that supports out-of-order sampling when rendering out of order.
The caller controls source concurrency.

`Path` optionally samples this tracker at two or more increasing scene
times and makes a checked `camera.Path` with linear travel and look targets.

The first sample marks elapsed time zero. All samples must share the
same preferred up, as required by the existing path. Bounds are fitted
at the sample times. Use `At` when intermediate poses must also fit or
when tracking a rolling subject. Supply the shot's horizontal angle to
the renderer separately from the path.

## Facial features

The native adult human's `HumanPose.FeaturePose` supplies head skin bounds
and real posed vertices for both lid margins, the nasal relief and the lip
contour. Pass the target's actual scene placement and sample the same pose
used to build the rendered skin. Camera heading follows the posed head's
axes. The fitted region uses the exterior head rings and crown, including the
scalp and chin. Internal lining and hair are outside that fit.

Set `Settings.Features` with the final raster width and height, a maximum angle in
radians from the feature pose's front, and a minimum projected span in pixels. Keep
`Aspect` consistent with the rendered image, including pixel aspect. A fit must keep
every feature sample in front of the eye and inside the frame.

`Shot.FeatureSpans` reports each feature's horizontal and vertical extents from the
perspective projection. A feature passes if the larger of the two extents meets the
caller's threshold. `At` reports why the requested view fails and `Suggestions` omits
views failing the feature checks.

Set `MinVisibleFraction` above zero to require a fraction of each feature's
samples to pass a scene surface test. Set `Pose.SurfaceSight` in the pose
source. For the CPU renderer, `trace.SurfaceSight(world, skin, at)` builds
the test from the rendered world and the exact posed skin object within it.
Use the same scene time and include the hair and other rendered surfaces.

Each ray must reach its sample on the skin before hitting another surface
or a closer part of the skin. A miss counts as unconfirmed. The confirmed
samples must also meet the minimum projected span. `Shot.FeatureVisibility`
reports the confirmed and total counts and the confirmed span for each
feature. With a zero fraction, only the projection and facing checks run.

These are point-sampled geometric measurements. The rays treat surfaces
as opaque, and the helper rejects worlds with ray fields or staged ocean
surfaces. The measurements exclude transmitted light, volumes, shading,
lens effects, pixel sampling and recognition in the rendered image.

## Limits

The tracker returns an error for absent geometry, invalid bounds and transforms, a
pose-source failure, or a camera that cannot be placed with representable coordinates.
Flat and point bounds can be framed with positive clearance. The named views keep the
view axis perpendicular to the chosen up; they avoid the vertical look-at singularity at
each fitted sample. Baked paths retain the native path's crossing checks and can still
roll near a vertical interpolated direction.

The fit encloses boxes, so a sparse or long-limbed figure can have extra
space around its silhouette. Beyond optional feature surface tests, the
tracker leaves background, camera collisions, composition beyond the bounds,
optical projection effects and shutter-time motion between samples to the caller.

Go callers can use the shot's `Eye` and `Wide` with the existing perspective
renderer, or use the baked camera path. Authored stills can opt into the
native human face camera below.

## Vault subjects

`vaults/human.Open` opens the face scope of an explicitly identified native
human. Use the human's stable Vault ID as the scope's parent. The generated
`face` child keeps its ID as the source version or sampled tick changes.
Its state is a native face recipe marker in the subject frame at the supplied
authored tick. The caller maps that tick to the renderer's scene time, then
supplies the native posed skin and its scene placement for that sample.

`Frame.Source` can supply this sample to `framing.New`.

The handle uses ordinary Vault overlay, commit and eviction semantics.
A tombstone suppresses the face before the native pose is requested. An
explicit stored face reference must match the recipe, subject frame and
sampled tick. Evict a clean handle between samples and open a new frame
with the next tick and time. Posed vertices and fitted cameras stay outside
the durable overlay. The adapter is a Go entry point for native subjects.

### Authored stills

A version 2 space set can resolve a named perspective camera from a static
native human placed in `scene.set.things`. Select `face-features` with
`camera: {name: face-features}` in a still job. The reaching study includes
this camera alongside its existing fixed camera.

```yaml
face-features:
  face:
    world: adult-human-reaching
    subject: adult
    view: front
    min_span: 12
    max_angle: 30
    min_visible_fraction: 0.5
```

`world` names the Vault namespace and `subject` is the authored thing key.
The session opens the procedural face child at the job's scene time in
nanosecond ticks and uses the same native pose and placed skin as the world.
Authored cameras use a read-only procedural overlay. A direct Go caller can
open a separately managed overlay with `vaults/human.Open`.

`min_span` is in pixels and `max_angle` is in degrees. The optional view defaults to
`front`. A nonzero `min_visible_fraction` requires straight-ray visibility of that
fraction of each of the four generated features, with the span measured on the visible
samples.

The job's film and named camera lens determine the pinhole projection. Use an
instantaneous still and its full raster, with no path, zoom, wire view or physical lens
model. Generic human proxies and animated clips do not supply a static native skin for
this camera. Geometry checks can reject a shot before rendering. The rendered image is
still needed to assess lighting and feature recognition.
