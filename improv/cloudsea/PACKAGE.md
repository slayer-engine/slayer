# improv/cloudsea

rg search terms: cloud sea, observatory above the clouds, guide stars,
laser beams, GALACSI, sodium line, cloudsea.yaml, walkthrough.yaml,
places.csv, scene test, corrected study

**What it is.** A test that holds one set to its own numbers. The data
moved to `goldens/cloudsea/` in the assets repository: `cloudsea.yaml`
(the corrected cloud-sea scene), `places.csv` (named places for the walk)
and `walkthrough.yaml` (the script for the short films). The test finds
them through SLAYER_ASSETS. No Go code outside `scene_test.go`.

**Where it sits.** It is read by hand and by `shorts`, the command in the
directory below it, through `improv/walk`. The test imports only `set`.
Not to be confused with `improv/moonlake`, which is a different scene made
the same way.

**Start reading at.** `README.md` for what each file corrects;
`scene_test.go` for the guide-star and camera numbers it keeps.

**Notes.** Test-only: the directory has no non-test Go file, so
`go doc` crashes on it (measured). Nothing imports it.
