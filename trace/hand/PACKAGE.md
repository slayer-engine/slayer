# World hands

`New(kind, palette string, profile map[string]float64) (trace.Hand, error)` binds a job hand. An empty palette selects the medium's chart. Ray scope and stack order belong to `trace.HandSpec`, not to the brush.

Two kinds are built: `grid` (keys `cell`, `bevel`, `cover`) and `watercolor` (keys `hardness`, `splay`, `density`, `intensity`, `rim`, `tooth`, `wobble`, `cover`; all from 0 to 1 but `intensity`, from 0 to 2). Watercolor captures the visible reference at most 640 pixels on its long side, plans strokes from it, indexes them by surface and lays them at each hit. Its strokes are keyed by `SurfaceID`, so `trace` refuses a moment portal beside it. The other media (`oil`, `acrylic`, `gouache`, `aerosol`, `ink`) are named and refused until built.

The sampler reads the captured reference in preparation, never `PaintQuery.Traced` in a pre-light query. For rotated or scaled instances the engine must also supply the local-to-world rotation and scale with the object-point anchor. The paint engine can call `pigment.Layer(absorption, scatter maths.Light, thickness float64, background maths.Light) maths.Light`.
