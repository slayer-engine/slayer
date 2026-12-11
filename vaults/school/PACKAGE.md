# vaults/school

rg search terms: school of fish, fish proxies, absorbing water, Layer, Fish, FishKey, School, transport bounds, ErrBudget, ErrUnproven, staging bounds, optical depth

**What it is.** Staging-time bounds and deterministic fish proxies for a school in layered absorbing water. The school is a box with horizontal water layers of set absorption; each fish is a pure-absorption cuboid seeded by world, school path, fish key and recipe version. `transport.go` checks the caller's certified path lengths and gives lower and upper optical depth; it refuses with `ErrBudget` or `ErrUnproven`. `ask.go` makes the school a scrooge node and an `Asker`: `Refine` cuts it, opening its fish only where the transmittance is short of the tolerance and the picture is fine enough to show them.

**Where it sits.** Imported by `scene/named` (`scene/named/ocean_school.go`). It leans on `vaults` and `scrooge`. Not to be confused with `vaults`, the base it builds scopes on.

**Start reading at.** `README.md` for the model; `school.go` for `School` and `Fish`; `transport.go` for the bounds.
