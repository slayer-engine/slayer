# internal/commandtest

rg search terms: build a command for tests, integration test binary, Build,
GOCOVERDIR, coverage children, covered binary, command test helper

**What it is.** A test helper: `Build(directory, name, binary, mode)` builds a
real command binary so a package's integration tests can run it. In coverage
mode the built child matches the test's instrumentation and inherits
`GOCOVERDIR`, so Go collects its coverage with no second profile.

**Where it sits.** Imported by the tests of
`improv/cmd/hillside`, `improv/cmd/house`, `improv/cmd/moonrise`, `improv/cmd/orbital`, `improv/cmd/ring` and
`azazel/cmd/azazel`. It imports no slayer package.

**Start reading at.** `build.go`.

**Notes.** Not test-only in form (`build.go` is not a `_test` file), but
every importer is a test.
