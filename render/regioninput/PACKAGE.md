# render/regioninput

rg search terms: snapshot inputs, copy files, Snapshot, Inspect, Entry,
Input, SHA-256 of inputs, byte limit, private directory, region inputs

**What it is.** Copies a caller-listed set of regular files into a newly
created private directory and returns each relative name, the bytes copied
and their SHA-256. The caller gives a positive maximum for total bytes.
Names must be clean relative paths; duplicates and file-versus-directory
collisions are refused. `Inspect` reads the same facts without copying.

**Where it sits.** Used by `door` and `render/regioncompare`. It imports no
slayer package.

**Start reading at.** `README.md`; `snapshot.go`; `inspect.go`.
