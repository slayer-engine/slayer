# tools/antiproof

rg search terms: antiproof, prove an anti-test can fail, break one place, -old -new -run, file put back, exit 3, mutation by hand, anti-test

**What it is.** A command that proves an anti-test can fail. It replaces one exact string in one file, runs the named tests with `go test -count=N -run REGEX PKG`, and puts the file back byte for byte on every path, including a failed build, a panic or an interrupt. `OLD` must occur in the file exactly once. Exit 0 means the tests failed under the break (the proof holds); 1 means they passed (they would not notice the fault); 2 means it could not do its work; 3 means the file could not be put back.

**Where it sits.** A main package; nothing imports it and it imports no slayer package. Not to be confused with `game mutants`, which makes many automatic changes to the source, or `tools/antitests`, which counts anti-tests.

**Start reading at.** `main.go` for flags and exit codes; `prove.go` for the break, the run and the restore.
