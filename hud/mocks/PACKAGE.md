# hud/mocks

rg search terms: mock blocker, MockBlocker, NewMockBlocker, gomock, mockgen,
hud test mock, generated mock

**What it is.** A mock package: the generated go.uber.org/mock mock of
`hud.Blocker` (`blocker.go`), made by `generate.sh`. It is for tests of
code that draws world-anchored labels.

**Where it sits.** Imported by `hud`'s tests only (measured: the one
importer is the `hud` directory). It imports `maths`.

**Start reading at.** `generate.sh` for how the mock is produced.

**Notes.** Generated; do not edit `blocker.go` by hand.
