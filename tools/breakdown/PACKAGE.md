# tools/breakdown

rg search terms: breakdown, what slayer is made of, lines by kind, file kinds, share of lines, git tracked files, line count, test lines

**What it is.** A command that says what slayer is made of: every file git tracks, sorted into kinds by name alone (a Go file ending `_test.go` is a test; a name no kind claims is "everything else"), with the number of files and lines of each kind and each kind's share of the lines. A file with a nought byte is counted as a file with no lines. It reads what git tracks, not the folder, and changes nothing. Run it from slayer's root with no arguments.

**Where it sits.** A main package; nothing imports it and it imports no slayer package. Not to be confused with `slayer scene-complexity`, which counts scene geometry, not source.

**Start reading at.** `main.go`; it is the only source file besides tests.
