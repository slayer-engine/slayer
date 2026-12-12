# Native adult human controls

Use a named construction recipe and refer to it from a placed thing. The
same recipe drives planning, posing, rendering and the working display.
See the [studio set](https://github.com/slayer-engine/assets/blob/main/models/animals/vertebrates/mammals/primates/human/adult-human-controls.yaml)
for a complete example.

The `human` block edits the selected adult study. It accepts stature
in metres and a leg length ratio. The `torso` block controls breadth,
depth, age, compliance and gravity. The `proportions` block controls
shoulder, hip and cranial breadth, arm drop and girth, leg girth, nasal
breadth and projection, and mandibular breadth.

The `skin` block
controls melanin, vascular tone and red, gold and olive undertones.
The `ears` block selects the connected external ear model and can
edit its dimensions, tilt and asymmetry. The female `pelvis` block
adjusts outer and inner fullness and asymmetry.

In `chest`, edits under `common` apply to both sides. Edits in `left`
or `right` then override individual values. Omitted values inherit
the selected study. Chest and ear lengths use canonical metres
before stature and frame scaling. Angles use radians. Chest width,
projection and height address the authored surface field.

Fullness
and pole length sliders change the contour relative to the reference.
Areola radius describes the material chart. It is a radius, and the
rendered surface diameter also depends on curvature and scaling.

Wallner et al. show controlled variations in projection, pole ratio,
spacing, size and areola diameter. Lee and Ock also distinguish
footprint proportions from anterior proportions, and relate chest
landmarks to the shoulders, hips and trunk.

Arian et al. review variation
in facial, chest and gluteal preferences. We use these papers to define
and cite possible briefs. Each brief can specify its own ranges,
measurement views and tolerances. [Wallner et al., 2022](https://doi.org/10.1007/s00266-021-02753-y),
[Lee and Ock, 2019](https://doi.org/10.1097/GOX.0000000000002377),
[Arian et al., 2023](https://doi.org/10.2147/CCID.S410621).

The first model fixture uses the areola diameter series from Wallner
et al. to choose reference chart targets. More advanced briefs need
landmarks and measurements on the generated mesh. Cup size needs a
bust and underbust circumference convention, spacing needs posed
landmarks, and pole ratios need specified boundaries and view.

Run the candidate generator with a local Ollama server.

```sh
printf '%s\n' '{"stature_m":1.70,"reference_chart_diameter_mm":40}' |
  ruby contrib/local-model/human-controls/predict.rb > /tmp/human-qwen.yaml
```

The generator reports requested and predicted values on stderr and emits
a complete scene on success. Supply only a `brief` string to generate
a scene without an expected answer, or include the expected fields to
score a phrased brief. The model interprets the brief and the resolver
converts diameter in millimetres to radius in metres. Acceptance of
rendered form needs separate measurements and visual comparisons.
