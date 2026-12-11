# interfaces/sheet

rg search terms: contact sheet, labelled images, roll on one page, Sheet, New columns, comparison sheet, smoke proof, region compare

**What it is.** Assembles labelled images into one contact sheet PNG, like a whole roll printed on a page for comparison. Images are enlarged in whole-pixel blocks using `file.Block`.

**Where it sits.** Imported by `render/regioncompare` and `scene/smoke` (its tests, `marble_test.go` and `smoke_draw_test.go`). It leans on `interfaces/file`. Not to be confused with `interfaces/file`, which writes one image, or `interfaces/learn`, whose doc points here for contact sheets.

**Start reading at.** `sheet.go`, which is the whole package.

**Notes.** In `scene/smoke` only test files import it (measured with rg).
