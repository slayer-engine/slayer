# render/workload

rg search terms: measured workload, workload profile, Estimate,
EstimateInputs, EstimateReport, profile store, workload-profiles.bolt,
probe, admission, resource probe, scene cost, preflight

**What it is.** Keeps measured scene costs for later render jobs.
Observations inform scheduling; they never certify a memory bound. It
stores observations, not predictions or limits, starts no render and
reserves no resources. `Estimate` turns a stored profile and inputs into an
`EstimateReport`.

**Where it sits.** Used by `door`, whose `workload-preflight` verb calls
`Preflight` (`preflight.go`), and by `improv/searching`. It imports no
slayer package. Per its README, Azazel owns admission and live
pressure monitoring; this package does not.

**Start reading at.** `README.md`; `store.go` for the profile file;
`estimate.go`; `preflight.go` for the command's work; `source.go` for source dependencies.
