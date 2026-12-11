# tools/antitests

rg search terms: antitests, anti-test ratio, anti-test of TestX, marker comment, positives, -min ratio, every positive test answered, audit

**What it is.** A command that counts anti-tests package by package so the rule "every positive test is answered by at least one anti-test" is a number. An anti-test is a test function with the line `// anti-test of TestX` directly above it. A positive is a test function with no such line. The ratio is the positives named by at least one marker over all positives. Usage: `antitests [-v] [-min RATIO] PKG...`; `dir/...` is every package below `dir`.

**Where it sits.** A main package; nothing imports it and it imports no slayer package. Not to be confused with `tools/antiproof`, which proves one anti-test can fail.

**Start reading at.** `audit.go` for the counting and the marker rules; `main.go` for flags and exit codes (0; 1 for a marker naming a missing test or a package under `-min`; 2 for unreadable packages).

**Notes.** Old markers (`// anti-test:` and `// anti:`) name no test; they are counted and listed, not credited.
