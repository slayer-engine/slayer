# Maintained local operator sources

Build new work from this directory. Run folders remain immutable evidence, not development checkouts. There is one maintained source for each shared implementation; `programs.json` names the compatible model/library variants for each executable. The seven targets preserve the final readout, cached original output projection, direct early exit, bounded stream, feature extraction, CPU ridge learner and earlier-feature diagnostic. The intent executable is preserved for reproduction; its action-refiner candidate failed its fresh gate and is not adopted.

The import inventory records 198 primary Swift source paths as 86 unique historical source blobs. `history/` is immutable provenance and is not compiled by the maintained targets. This retains older/rejected implementations without turning every run copy into an active fork. Source hashes map each maintained file and historical snapshot to its original run path. No models, adapters, head weights, gates or render images are committed here.

Configure `MLX_NATIVE_BUILD` to the shared, pinned toolchain's derived-data directory. If its package cache is separate, set `MLX_NATIVE_PACKAGES`; otherwise `SourcePackages` beneath the build is used. `MLX_OPERATOR_OUTPUT` optionally names an absolute deployment directory. Then run:

```sh
game run native-local-sources-check
game build native-local-operators
```

The build records source revision, dirty state, compiler, source hashes, link command and binary hashes in `build-provenance.json`. It does not change model aliases or inherit accuracy merely because compilation succeeds. Rebuilt programs require execution-equivalence checks before deployment. Preserve the three generated resource bundles beside the executables.

Before a scientific run, commit source and build that clean revision. `game run native-local-freeze` takes a typed JSON request with `program`, `runtime_dir` and a new absolute `output` path. It refuses dirty/uncommitted code, a build from another revision, modified binaries and an existing receipt. Freeze model, adapter, heads, dataset, prompt, verifier and unused gate separately. The source freeze is a new prerequisite for training and evaluation, not an optional end-of-run housekeeping step.

Use the exact trainer patches and actual Xcode pins in [native-toolchain](../native-toolchain/README.md). Historical run scripts containing old build paths are not the maintained build recipe. Cleaning an agent home must leave both shared toolchain sources and committed operator sources available.

`clients/actions` contains the caller. Its `profile.json` pins the
instruction, adapter and head used in the three-turn evaluation.
Slayer verifies every proposed edit against the request contract before
applying it.
