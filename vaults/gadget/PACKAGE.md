# vaults/gadget

rg search terms: gadget vault, mechanism key, Locket, gadget geometry reference, MountsAndBounds, PoseAt, assembly provider, mechanism scope

**What it is.** Exposes the geometry references of a gadget (mounts and bounds, pose over time) through a vault scope, under the key `mechanism`. `Open` returns a `Locket` over a `vaults.Store` and an `assembly.Provider`.

**Where it sits.** Nothing imports it (rg found only its own test). It leans on `vaults` and `manufactory/gadgets/assembly`. Not to be confused with `manufactory/gadgets/`, the mechanisms themselves.

**Start reading at.** `gadget.go`, which is the whole package.

**Notes.** Imported by nothing, so possibly dead or not yet wired in.
