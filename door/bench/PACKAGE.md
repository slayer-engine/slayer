# door/bench

rg search terms: bench, Slayer, Checkout, NewCheckout, Assess, AssessFrom,
Draw, Size, NewSize, Runner, NewExecRunner, clipEnd, gpu lane, preview, door bench

**What it is.** A checkout's own slayer, run on a set file: to ask
whether it will draw and to draw it small for a preview. `Slayer` is the
interface callers drive; `NewCheckout` takes a checkout root and a
`Runner`, and refuses a nil runner or a root with no `bin/slayer`.
`Assess` and `AssessFrom` run `bin/slayer assess SETPATH` (with
`--source-path` when frozen) in the root.

`Draw` runs `game lane gpu -- bin/slayer draw SETPATH --out PICTUREPATH --width W --height H --rays R` in the root, so the draw
waits its turn on the GPU. `NewSize` holds W, H and R: 16 to 4096 pixels
a side and 1 to 16 rays.

**Where it sits.** A leaf in `door`: it imports only the standard
library. It knows nothing of callers' contracts or sessions and takes
paths. Its mocks of `Slayer` and `Runner` are in `door/bench/mocks`.

**Start reading at.** `bench.go`, whose declarations are the
specification. `clipEnd` is the one helper worth knowing.

**Notes.**

- A failed run is an error that wraps the runner's error and ends with
  the last 600 bytes of what was printed, cut on a rune boundary, since
  the reason is at the end.
- `NewExecRunner` uses `os/exec` with both streams together. A command
  that exits other than zero gives its output and the error. An empty
  argv is refused.
- `Draw` needs `game` on PATH. `Assess` needs no GPU.
- `Draw` refuses a nil `*Size` rather than panic.
- Tests use `MockRunner` for `Checkout` argv and directory checks,
  `MockSlayer` for consumer driving, and real `true`, `false` and `sh`
  for `NewExecRunner`. They do not run slayer.
