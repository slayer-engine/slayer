# improv/cmd/searching

rg search terms: searching, Something answers shoot, SHOOT.yaml, music verb, progress verb, explain verb, plan verb, still verb, render verb, behind companion, making-of view, barkeep progress, memory guard

**What it is.** The command for the "Something answers" shoot: a film made from an authored score and a set of scenes. Verbs: `music` (render the score to a WAV with its beat clock), `progress` (watch completed frames, write `progress.json`, report to Barkeep), `explain` (publish the synchronized making-of companion for a finished take), `plan` (print the checked story timing), `still` (one frame at given audio seconds) and `render` (PNG frames plus an MP4 with the original audio). No existing output is replaced. A memory guard (`guard.go`) samples the process once a second.

**Where it sits.** A main package; nothing imports it. It leans on `improv/searching` (the shoot's data), `beats`, `cheeptune` and `interfaces/movie`. Not to be confused with `improv/searching`, the library, or `beatsanalysis`, which is the beat analyser (`slayer beats`).

**Start reading at.** `main.go` for the verbs; `pipeline.go` for the render; `behind.go` and `behind.html` for the companion.

**Notes.** Named for one shoot, not for a general capability.
