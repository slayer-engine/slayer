# Manufactory

[Manufactory](https://github.com/slayer-engine/manufactory) owns the
procedural constructors. Slayer reads the [set](sets.md) and stages the
result. Shared scene and model files live in [Assets](https://github.com/slayer-engine/assets).

For a tree, a spacecraft or a city, a kind identifies the object.
A seed selects repeatable variation and a detail level selects a
representation. The scene places the result
and its attached lights together.

- [sets](sets.md) shows how to place a catalogue kind or a checked recipe
  in YAML.
- [making models](making-models.md) shows how to make and place a specimen
  in Go, with worked spacecraft and tree examples.
- [object constructors](constructor-reference.md) lists the public
  factories and placement APIs.
- [model resources](model-resources.md) explains how to count the geometry
  in a specimen or a scene.

## How a tree becomes geometry

A conifer is grown as a mesh by
[the conifer package](https://github.com/slayer-engine/manufactory/blob/main/manufacture/plants/conifers/architecture.go), and
the GPU traces it with its own ray queries, as it does every mesh.
Tapered tubes model trunks and branches. Thin blades model leaves and
needles.

Materials group the resulting surfaces. The factory describes its attached
lights, and the scene adapter supplies them to the emitter package. A
spectrum, power and angular spread describe a light before the scene
applies exposure. See [emitters](emitters.md) for the light model.
