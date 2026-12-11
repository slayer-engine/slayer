# render/regionref

rg search terms: reference light file, REGREF01, Publish, Read, Identity,
retained reference, float32 RGB, payload digest, reference verify

**What it is.** Writes and reads a retained reference picture and checks it
before use. The format is one file: the bytes `REGREF01`, a 32-byte
identity, a 32-byte SHA-256 of the payload, two little-endian uint32
dimensions, then RGB float32 triples. Coverage and depth are not stored.

**Where it sits.** Used only by `render/regioncompare`. Leans on
`scrith/render/frame`.

**Start reading at.** `README.md` for the format; `reference.go`.
