# Preview a Slayer scene

After [the first draw](getting-started.md), list the demo menu and choose
a numbered test scene. The menu lists each scene's data requirements.
Preview files go under `out/demos/` by default.

```sh
./bin/slayer demo list
./bin/slayer demo show 1 --dry-run
./bin/slayer demo show 1 --width 320 --height 180
```

For a terminal preview alongside the PNG, add `--terminal --cells 80x24`.
Use `--out` with a directory to keep previews together. To compare a scene
against a reference, see [smoke scenes](../EXAMPLES.md#smoke-scenes).

The menu also lists named demos. Their launcher expects standalone
`cmd/` programs at the repository root. For a named scene in this
checkout, use a [draw job](examples/jobs/README.md) such as
[Orbital](examples/jobs/orbital-portrait.yaml), which uses Metal.

[Demo catalogue](../door/demo/catalogue.yaml) · [Camera motion](camera-motion.md) · [Shared render queue](azazel.md)
