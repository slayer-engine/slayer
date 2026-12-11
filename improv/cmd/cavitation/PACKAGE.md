# improv/cmd/cavitation

rg search terms: cavitation, bubble cloud, propeller field, vapor cavity, vapor-cavities, spheres block, blades, rpm, slipstream, fragment scale, gas spheres

**What it is.** A command that writes blocks of YAML to paste into a set file. `cloud` writes a seeded block of authored gas spheres (bubbles); `field` writes a `vapor-cavities` block for a propeller: blade count, tip radius, rpm, slipstream, core radius and fragment settings, each with a default. It draws nothing.

**Where it sits.** A main package; nothing imports it. It leans on `manufacture`, `maths` and `scrith/scene/medium`. Not to be confused with `improv/cmd/cavitation-clip`, which turns a clip plan into renderer jobs for a moving subject; this one only writes the scene blocks.

**Start reading at.** `main.go`: `cloud`, `field`, and the `sphereRow` and `vaporCavityRow` types, which are the YAML keys it owns.
