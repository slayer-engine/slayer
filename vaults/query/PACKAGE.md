# vaults/query

rg search terms: vault query, Select, Plan, Request, Footprint, Cone, Sphere, BoundsAt, Role, Primary, rejection policy, lazy vault directories, conservative traversal, off-camera lights

**What it is.** Selects scene payloads from lazily opened vault directories before a renderer assembles its world. `Select` walks `Node` roots against a `Request` and returns a `Plan` of what to build. It is conservative: a world can depend on off-camera lights, shadows, secondary paths and fields that bend primary rays, so leave a rejection policy empty when those cannot be bounded.

**Where it sits.** Imported by `vaults/caprica` only. It leans on `maths`. Not to be confused with `vaults`, which holds the entries, or `scrith/maths/strategies/scrooge`, which decides detail.

**Start reading at.** `query.go` for `Select`; `view.go` for the footprint and view types.
