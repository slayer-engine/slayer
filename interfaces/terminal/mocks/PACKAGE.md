# interfaces/terminal/mocks

rg search terms: mock, MockSource, MockWriter, mockgen, gomock, io.Writer mock, terminal source mock, failing writer

**What it is.** A mock package, generated with go.uber.org/mock (mockgen). `MockSource` mocks `terminal.Source`; `MockWriter` mocks `io.Writer`. Do not edit by hand: regenerate with the command at the top of each file.

**Where it sits.** Imported by test files only, in 16 files (measured with rg): `interfaces/terminal`, `door`, `catalogue`, `scrith/observability`, `azazel/internal/telemetry` and several `improv/moonlake` packages. It is mostly used for its `io.Writer` mock, outside the terminal.

**Start reading at.** `writer.go` for the mock most others use; `source.go` for the terminal one.

**Notes.** Test-only in use. `MockWriter` is a mock of `io.Writer` and nothing terminal-specific, and is used well outside the terminal packages.
