# Testing Slayer

[For contributors](../CONTRIBUTING.md) · [Agent guide](../AGENTS.md)

Complete [build setup](building.md), then choose the smallest check that
exercises the change. Run these commands from the checkout root.

| Command | Scope |
|---|---|
| `game test -- ./job ./set` | Job and set readers in the engine module |
| `game run test-hot` | Uncached tests for `set`, `render/colour`, `trace` and `job` |
| `game run test-draw-quick` | CPU [image fixtures](draw-fixtures.md) |
| `game run test-draw-quick-metal` | Native Metal fixtures in the GPU lane |
| `game check` | Pre-build checks, formatting, vet and ordinary tests |
| `game check --stale` | Check with Game's package receipts for local work |
| `game run test-draw` | Discover packages with draw tests and run them serially with the draw tag |
| `game run test-all` | Serial `./...` run with the draw tag from the root module |
| `game cover` | Instrumented Go tests and per-file coverage checks |

A root `./...` run omits nested modules. Check [module boundaries](developing.md#working-across-modules)
before reporting coverage. For a CLI change, include tests of `door`
and its command package in a workspace that includes those modules.

## Test behavior and its opposite

Use an independent expected result and an input that would expose a
broken guard. Label the counterexample with `// anti-test of TestName`
on its own line. Confirm that the counterexample catches the error.
Aim for 100% statement coverage of changed Go code. Report the revision,
packages, measurement mode and uncovered paths. Go coverage measures Go
statements. Metal kernels need device comparisons.

## Draw tests

The [pre-build recipe](../.game5/targets/01-pre-build.game) invokes both
quick suites. Set `SLAYER_SETS` to the absolute path of `sets/` inside
[Assets](https://github.com/slayer-engine/assets). The fixtures skip
when the variable is absent. A configured directory with missing
references fails. Review visual changes before [updating a golden](draw-fixtures.md#update-a-reference).

For an uncached macOS device comparison, use

```sh
game test -- -tags=draw -count=1 -parallel=1 -timeout=5m -v ./gpu -run '^TestCompositePassTransport$'
```

This test checks software and native mesh traversal on Metal. It compares
a known fog path with the transmission buffer and recombines surface and
volume passes. Confirm the test actually ran on a supported device.
On shared machines, serialize GPU work. `game test` takes its own lanes.

## Caches

Use `-count=1` for fresh device evidence, timings and inputs outside Go's
cache tracking. A focused `-run` selection has its own test cache entry.
The smoke gallery has another cache. `SMOKES_FRESH=1` requests fresh
smoke renders. Film resume and section reuse can also avoid work. Check
the [cache behavior](caches.md) and trace counters before reporting a
speedup.
