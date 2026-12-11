# improv/quasar/photonring

rg search terms: photon ring short, photon-ring.yaml, walk script,
script held to its sources, label pixel from the march, every sentence
passes facts, ringshots pictures

**What it is.** The photon ring short's script, `photon-ring.yaml`, in
`walk`'s form, and a test that holds it to its sources. Every sentence
must pass `facts.NewSentence` with the shot's figures, every figure must
be a facts number written as the script writes it, and every label near
the hole must sit where `rings`' march puts that image.

**Where it sits.** Nothing imports it, and its only Go file besides the
test is `doc.go`. The test imports `improv/quasar/facts` and
`improv/quasar/rings`. The pictures come from `ringshots`.

**Start reading at.** `photon-ring.yaml` for the script;
`script_test.go` for the checks.

**Notes.** Test-only apart from `doc.go`: the package has no code, only a
doc comment (measured: `doc.go` holds the package clause and comment).
