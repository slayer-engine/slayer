# render/regionmanifest

rg search terms: region identity, manifest digest, Digest, Manifest,
Rectangle, Input, canonical hash, cache key for a region draw, executable
digest, scrooge detail mode

**What it is.** Names one region draw so it can be keyed. A `Manifest`
lists the snapshot files, executable digest, frame, rectangle, renderer,
rays per side, camera, scene time, settings digests and the scrooge detail
mode. `Digest` validates the fields and hashes a canonical form; input order
does not change the key.

**Where it sits.** Used only by `render/regioncompare`. It imports no
slayer package.

**Start reading at.** `README.md`; `manifest.go`.
