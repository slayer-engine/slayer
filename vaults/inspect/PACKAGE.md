# vaults/inspect

rg search terms: vaults inspect, caprica vaults, catalogue prototype, authored camera, bbolt store, orbital-preview, body-attached metadata

**What it is.** The work of `slayer vaults DOCUMENT.yaz --camera NAME --store ABSOLUTE`. `Run` takes a `Request`, reads the `.yaz` document, opens the bbolt database, loads the Caprica catalogue and queries one authored camera at an elapsed scene time, writing the result as JSON. With `OrbitalPreview` it translates body-attached catalogue metadata along the native orbit. It does not render or stage fish meshes.

**Where it sits.** Imported by `door` (`door/vaults_verb.go`). It leans on `vaults/authoring`, `vaults/boltstore` and `vaults/caprica`. Not to be confused with `vaults/query`, which walks the catalogue; this is the command's single call over it.

**Start reading at.** `inspect.go`; `Run` is the whole of it.

**Notes.** The catalogue is a prototype; the `vaults` README says what it does not yet decide.
