# Testing Slayer

complete [build setup](building.md), then choose the check that
exercises your change.

| command | scope |
|---|---|
| `game test -- ./job scrith/camera` | focused non-draw tests |
| `game check` | fast draw fixtures, formatting, vet and non-draw tests |
| `game check --stale` | fast draw fixtures, formatting, vet and tests without current receipts |
| `game run test-hot` | non-draw tests of the hot-path packages |
| `game run test-draw-quick` | small, deterministic CPU [image fixtures](draw-fixtures.md) |
| `game run test-draw-quick-metal` | native Metal image fixtures in the GPU lane |
| `game run test-draw` | packages with draw tests, one at a time |
| `game run test-all` | both tiers, with real draws |

the [physics harness](../burning-trousers/README.md) checks the
renderer against independent expectations.

## Draw tests

Game runs the fast CPU and Metal [image fixtures](draw-fixtures.md)
during the pre-build step shared by builds, checks and release
preparation. Set `SLAYER_SETS` to the companion checkout to enable them.
Game reports a skip when the setting is absent. An incomplete fixture
collection at a configured path fails the check. The fixtures run fresh
each time so edits to external references are visible.

the draw tier includes device tests, image and audio output, and
scenes that need the source shelf. pass `-tags=draw` to the selected
`game test` command. some suites also need a supported platform.

## Run a real GPU sample

Metal needs macOS, the Xcode command-line tools and a usable
device. native queries need Metal ray-tracing support. this
compositor test exercises both paths.

```sh
game test -- -tags=draw -count=1 -parallel=1 -timeout=5m -v ./gpu -run '^TestCompositePassTransport$'
```

## Caches

Use package-only selectors with the same Game configuration and Go
toolchain to warm results for release. The ordinary release runs reuse
valid Go test results. A `-run` selection has a separate cache entry.

Use `-count=1` when a test must exercise a real device or an input
outside Go's cache tracking, or when measuring uncached work.
`game check --stale` uses Game's package receipts for local work.

The smoke gallery has its own executable/input cache. `SMOKES_FRESH=1`
requests real smoke work; do this deliberately for expensive scenes.
Film resume and section reuse also save work independently of Go's cache.
Inspect actual trace counters when measuring a speedup. See [caches](caches.md).
