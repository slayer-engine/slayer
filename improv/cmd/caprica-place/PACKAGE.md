# improv/cmd/caprica-place

rg search terms: caprica place, seeded population, cities, habitat, findplace, platform, relief, basin-world, shoals-world, city footprint, school of fish, site trial

**What it is.** A command that prints seeded set-file YAML for a local Caprica population. Three verbs: `place` prints a set of cities, `habitat` builds a 20 by 20 tile trial habitat with three schools and authored bathymetry, and `findplace` searches terrain for a city site and can cut and fill a platform and sampled relief for it. The two world files (`basin-world.yaml`, `shoals-world.yaml`) are embedded.

**Where it sits.** A main package; nothing imports it. It leans on `manufactory/manufacture/cities`, `terrain`, `scene/generate`, `scene/world`, `session/placement`, `set` and `stage`. Not to be confused with `manufactory/manufacture/cities`, which makes the cities; this command arranges them into a set.

**Start reading at.** `main.go` for the three verbs; `findplace.go` for site search; `platform_set.go` and `relief_set.go` for the generated platform and relief.

**Notes.** The trial names ("site-trial-artificial-platform", "site-trial-sampled-relief") and the file names `habitat.go`, `relief_trial.go` mark this as trial code.
