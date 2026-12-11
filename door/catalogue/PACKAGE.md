# catalogue

rg search terms: catalogue, slayer catalogue, catalogue hash, kind hash, specimen book, manufactory list, field guide, pdf book, resources audit, inventory, mission census, menu.yaml, plan.yaml, cutaway, model books

**What it is.** The work of `slayer catalogue`: it lists what the manufactory can make and renders a local specimen book of it, as HTML (`page.html`, `page.css`) or as a PDF it lays out itself (`pdf*.go`). Its entry points are the verb's words: `List`, `Resources` (geometry storage per detail level), `Inventory` (parts and maturity gaps), `Maturity` (the object maturity table, in `maturity.go`), `Census` (researched missions against the factory), `HashKinds` (a SHA-256 of what each kind makes at a seed, for proving a change leaves the geometry alone), `Render` and `PDF`. Each takes a `Call`: the arguments after the word, its flags, and where it writes. `maturity` with an unknown kind or family, and a failed report, both fail the verb. `menu.yaml` and `plan.yaml` say which specimens and views are drawn; their schemas sit beside them.

**Where it sits.** Imported only by `door`, whose `catalogue` verb (`slayer catalogue WORD ...`, in `door/catalogue.go`) reads the word, keeps each word to its own flags and says the page. It leans on `manufacture`, `gpu`, `trace`, `film`, `emit`, `mesh` and the `scene/*` packages. Not to be confused with `cmd/demo`, which draws smokes and named scenes, or `census`, which counts a lighting census.

**Start reading at.** `catalogue.go` for the entry points; `menu.go` and `plan.go` for what is drawn; `render.go` for a specimen; `pdf.go` for the PDF writer.

**Notes.** About 55 non-test files: it carries its own PDF writer, fonts, wrapping and page flow, and the animal, plant, alga, city and interior specimen code. It was the `cmd/catalogue` command until it became a slayer verb; its files moved as they were. Its tests drive a word through `tool_test.go`, the words declared as the command declared them, and include `documentation_test.go`.
