# scene/frame

rg search terms: anchored world, render-relative, float64 positions,
Location, Relative, NewRelative, Sphere, NewSphere, tangent frame,
geographic location, origin shift, large world precision

**What it is.** Defines an anchored float64 world and render-relative
positions: a `Location` on a `Sphere`, and a `Relative` frame that shifts
positions to an origin so they stay precise in a large world. It supplies
geometry, not a projection, ephemeris or GPU transport adapter.

**Where it sits.** Used by `scene/island`, `improv/searching` and
`improv/cmd/island`. Leans only on `maths`. Not to be confused with
`scrith/render/frame`, the rendered pixel grid.

**Start reading at.** `sphere.go`; `relative.go`; `geographic.go`;
`tangent.go`.
