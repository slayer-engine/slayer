# capricalookbook

rg search terms: caprica lookbook, twelve perspectives, html gallery page, manifest of renders, art direction, sources list, Make, local links, figure grid

**What it is.** Reads a manifest naming twelve finished local renders and writes one HTML page laying them out, with a title, an introduction, a caption per frame, art direction notes and a list of sources. It renders nothing and publishes nothing; it does not publish the shared gallery. `Make` takes a `Request` (the manifest, the page and a dry-run switch) and says what it wrote to a writer. The page template is a Go string in `capricalookbook.go`.

**Where it sits.** Imported only by `door`, whose `caprica-lookbook` verb (`slayer caprica-lookbook --manifest M --out P`) calls `Make`. It imports no slayer package (the standard library only). Not to be confused with `slayer catalogue`, which renders a specimen book of the manufactory; this one only lays out pictures that already exist.

**Start reading at.** `capricalookbook.go`: `book`, `frame` and `source` are the manifest's shape, `Make` writes the page, `localLink` makes the image links.

**Notes.** `Make` refuses a manifest without exactly twelve frames. The tool was `cmd/caprica-lookbook` with one verb, `make`; the verb takes that verb's flags directly. `Make` and its refusals are moved as they were, so a few lines run past 80 columns and its refusals carry the old `lookbook:` prefix.
