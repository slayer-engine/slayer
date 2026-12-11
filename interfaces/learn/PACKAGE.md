# interfaces/learn

rg search terms: model inspection, terminal cells as image, Chopped, subpixels, sextant picture, see what the terminal shows, smokejudge

**What it is.** Turns terminal cells back into a raster image so a model can look at what a terminal would show: each cell becomes six subpixels in two colours. It approximates a terminal; real glyphs depend on the font.

**Where it sits.** Imported by `door` (`door/judge.go`) and `render/smokejudge`. It leans on `interfaces/terminal`. Not to be confused with `interfaces/terminal`, which makes and draws the cells, or `interfaces/sheet`, which lays images out on one page.

**Start reading at.** `learn.go`, which is the whole package: one function, `Chopped`.

**Notes.** `Chopped` is a thin wrapper: its comment says it is `terminal.Picture` kept under the old name for callers that learned it. The package is one function.
