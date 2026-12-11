# render/cells/mocks

rg search terms: MockClock, NewMockClock, mock clock, gomock, mockgen,
cells Clock mock

**What it is.** A mock package, generated with go.uber.org/mock, holding
`MockClock` for the `Clock` interface in `render/cells`.

**Where it sits.** Imported by `render/cells` (its tests) and `improv/cmd/orbital`.
Leans on gomock only; it imports no slayer package.

**Start reading at.** `clock.go`.

**Notes.** Generated code; there is no generate script beside it, unlike
`render/finish/mocks`. Measured: the directory holds one file.
