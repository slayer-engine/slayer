# Slayer

Slayer is a Go ray tracer I built for computational astronomy. It follows
light from emitters to sensors, and uses the same engine to render
procedural worlds. It runs on the CPU and has a Metal backend for
supported scenes on macOS.

**[See the gallery](https://slayer-site-cyan.vercel.app/caprica)** · **[Try Ferruccio on Apple silicon](https://github.com/janearc/slayer/releases/tag/v0.1.9)** · **[Run a first render from source](doc/getting-started.md)**

![Glowing orange Fresno hangs above the curved, blue-grey cloud edge of Caprica.](doc/media/caprica-fresno.jpg)

_Fresno, a molten world, rises above Caprica's clouds in this Slayer render from the fictional Caprica system._

## Try it

**On an Apple silicon Mac**, the v0.1.9 release includes
`Ferruccio.dmg`, Slayer's native scene editor. Open a bundled example,
move an object and render a preview. [Ferruccio quick start for v0.1.9](https://github.com/janearc/slayer/blob/v0.1.9/doc/applications/ferruccio/quick-start.md)

**From source**, the [build guide](doc/building.md) covers Go, Game and
the source shelf used by the build. The [first-picture job](doc/examples/jobs/first-picture.yaml)
runs on the CPU and needs no additional scene data after the build.
It writes a PNG and a raw-light PFM.

## One trace, two exposures

![Two prints of the same view of Caprica and Fresno. The left retains cloud detail. On the right the day side is brighter and more stars are visible.](doc/media/caprica-exposures.jpg)

_Left, −2 stops. Right, +2 stops. The camera and raw light are identical._

One exposure preserves the sunlit clouds. The other brings out fainter
stars and clips the bright limb. I traced this second view of the Caprica
system once on [v0.1.10](https://github.com/janearc/slayer/releases/tag/v0.1.10)
and changed only the print exposure. [The render job](doc/examples/system-book/caprica-fresno-pair-v1-job.yaml) ·
[Reproduce both prints](EXAMPLES.md#develop-one-frame-twice) · [How the darkroom works](door/README.md#develop)

## Scene studies

- [Caprica](doc/case-studies/caprica.md) follows the light from an authored
  binary system through the planet's atmospheric limb.
- [The Tidal Basin](doc/case-studies/tidal-basin.md) keeps one view across four
  seasons and grows the Yoshino trees from the flower up.
- [Futian](doc/case-studies/futian.md) makes the full city available to haze,
  shadows and reflections. The staging numbers explain what that costs.
- [Bajor and Vaults](doc/case-studies/bajor.md) use one world catalogue to name
  a galaxy, two telescope targets and a dinosaur in Golden Gate Park.

## Where to start in the code

- **Build a world.** The manufactory turns parameters and seeds into
  geometry. [Making models](doc/making-models.md) follows a spacecraft
  and a tree from their recipes into a scene.
- **Follow the light.** A job supplies the camera, time and output.
  The CPU and Metal backends share a linear-frame representation.
  [Renderer architecture](doc/renderer.md#from-world-to-picture) ·
  [Package boundaries](PACKAGES.md)
- **Check the result.** Small scenes isolate shading, optics and volumes.
  Run the same kinds of checks from the terminal or connect a local
  tool client to Slash. [Smoke scenes](EXAMPLES.md#smoke-scenes) ·
  [Slash MCP guide](doc/slash-mcp.md)

## Direct a scene in words

To direct a picture in words, open `slash rash` with a local Qwen server.
Try “Create a scene with a blue gas giant orbiting very close to a star.”
Rash saves a Slayer set you can inspect, renders a preview, and accepts
revisions before the final draw. On Apple silicon, two downloadable Slayer
models also propose checked edits to camera film and human dimensions.
[Render with Rash](doc/slash-render-workflow.md) · [Camera film weights](https://huggingface.co/janemf/slayer-camera-film-qwen3-0.6b) · [Human dimension weights](https://huggingface.co/janemf/slayer-human-patch-qwen3.5-4b)

## Learn more

- [Terminal tutorials](doc/slash-tutorials/README.md) for Slash, Rash, Code, and Taxa.
- [How Slayer works](OPERATION.md): scenes, tracing, development and output.
- [Examples](EXAMPLES.md) and the [visual guide](doc/visualguide/README.md):
  scenes and commands to try.
- [Renderer](doc/renderer.md), [light](doc/light.md), [modes](doc/modes.md)
  and [film](ninjafilm/README.md): how pictures are made.
- [Manufactory catalogue](doc/catalogue.md) and [making models](doc/making-models.md):
  procedural objects and how to contribute one.
- [Azazel](doc/azazel.md): the shared render queue and its worker.
- [Contributing](CONTRIBUTING.md), [testing](doc/testing.md) and the
  [package guide](PACKAGES.md): working on Slayer.

`doc/` also contains design notes and historical studies. Those documents
may describe proposals or earlier results; the current guides, source and
command help describe what is implemented.
