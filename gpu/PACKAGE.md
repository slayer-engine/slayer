# gpu

rg search terms: Metal, native tracing, software kernel, Frames, retained
frames, Sampled, scene packing, field baking, lighting budget, ReSTIR,
volume grid, trees.bolt, CacheTrees, Renderer, .metal kernel

**What it is.** The GPU side of the renderer. It packs a `thing.World` into the buffers
the kernel reads (`scene.go`, `structure.go`), bakes fields and lighting, and traces on
Metal (the `.metal` files) or in a software mode, returning frames. `Frames` keeps the
compiled kernel and the scene's inputs on the device between the pictures of a film or a
live view. `Renderer` sets a per-instance volume-grid policy. Features it cannot draw
return named errors; CPU results stay the reference.

**Where it sits.** Used by `session`, `door`, `scene/named`,
`improv/cmd/island`, `improv/cmd/orbital`, `catalogue` and others. It
leans on about 35 slayer packages, among them `trace`, `film`, `emit`,
`arid`, `flame`, `plume`, `metal`, `treebolt` and `diskcache`. Not to be
confused with `metal` (the Metal binding it calls) or `trace` (the CPU
tracer).

**Start reading at.** `doc/renderer.md` for what is supported;
`scene.go` for the packing; `frames.go` for `Frames`; `tree.go` and
`treecache.go` for the mesh trees and their cache.

**Notes.** No package doc comment. Much of the code is `//go:build
darwin`, with `*_other.go` files beside it for other systems.
