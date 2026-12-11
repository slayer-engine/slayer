# vaults/authoring

rg search terms: authoring document, vaults yaml, yaz, yaz.yaml, zip container, DecodeYAML, DecodeYAZ, EncodeYAZ, OpenYAZ, Gather, Unpack, BundledFile, When, shot, Construction, Document, Entity, Pin, Generator, Recipe, ResolveAsset, schema.json, construction.schema.json

**What it is.** Reads and writes the vaults authoring documents. A version 1 `Document` gives one world a scene asset, named camera selectors with an optional shot `when`, authored entities, pins and generator specifications. A version 2 `Construction` document has its own codec. Both come as YAML or as a `.yaz`, a zip archive whose `yaz.yaml` is the document and whose other entries are the files it lists by digest.

**Where it sits.** Imported by `vaults/inspect`, `door` and `vaults/caprica`. It leans on `vaults`. Not to be confused with `vaults/caprica`, which turns a document into scopes and a frame query.

**Start reading at.** `README.md` for the format; `document.go` for the types; `codec.go` for the YAML; `container.go` for the .yaz, read lazily and written deterministically; `pack.go` for packing and unpacking a folder; `construction.go` for version 2; `schema.json` and `construction.schema.json` for the schemas.
