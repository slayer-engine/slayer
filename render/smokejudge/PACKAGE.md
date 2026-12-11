# render/smokejudge

rg search terms: assess smokes, judge smokes, Verb, Chosen, Fineness,
terminal vs real picture, small size, full size 179 by 50, NoSmall, smoke
judge shelf

**What it is.** What `slayer assess --smokes` runs. It draws each chosen
smoke twice, as the terminal sees it and as a real picture, and judges that
the terminal's is the real one, coarser. A smoke is judged at full size
(179 by 50 cells) or at half that, drawn with fewer rays.

**Where it sits.** Used by `door`. Leans on `scene/smoke`, `scrith/scene/thing`,
`trace`, `film`, `render/compare`, `render/smokecache`, `render/colour`,
`interfaces/terminal`, `interfaces/learn` and `interfaces/file`. Not to be
confused with `scene/smoke`, which defines the smokes.

**Start reading at.** `judge.go` for `Verb`; `shelf.go`.
