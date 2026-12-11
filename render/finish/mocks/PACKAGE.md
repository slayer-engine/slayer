# render/finish/mocks

rg search terms: Titled, NewTitled, mock titled, gomock, mockgen, generate.sh,
finish mock

**What it is.** A mock package, generated with go.uber.org/mock, holding
the `Titled` mock used in tests of `render/finish`.

**Where it sits.** Imported from `render/finish`. Leans on `job` (the
generated file imports it).

**Start reading at.** `generate.sh` for how it is made; `titled.go` is
generated.

**Notes.** The mock type is named `Titled`, not `MockTitled`: the script
passes `-mock_names titled=Titled`, unlike the other mock packages in
this slice. `titled` is an unexported interface in `titles.go`.
