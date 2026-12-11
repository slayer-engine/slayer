# The trainer actually used

This directory records the complete local trainer against pinned upstream commits. The CLI patch is 134 lines against `mlx-swift-examples` commit `ef1084dd5692611a8758b24b07efdad5404ac3ce`. The 38-line dependency patch is against `mlx-swift-lm` commit `1c05248bb0899e2a7a4962b84d319cf12f4e12aa`. It makes the Qwen3.5 training path use the differentiable delta update when no cache is supplied; inference keeps the kernel path.

`overlays/` is the maintained patched source. `upstream-base/` contains the exact three base files needed to check the patches offline. `patches/` is the matching installation delta. The lock pins all three resulting file hashes and the 21 actual Xcode package revisions. The check fails if an overlay, patch, resolved lock or reconstructed file disagrees. It also proves incompatible upstream context is refused.

The older `native-training/recorded-cli.diff` and `recorded-loop.diff` are preserved. They describe the later loss-normalization and constrained-update experiment on top of this trainer. They are not the complete upstream-to-trainer patch and must not replace or be confused with these two patches.

Use the Xcode `Package.resolved` stored here. The upstream checkout's top-level SwiftPM lock is older and does not describe the Xcode build used for the experiments. The complete examples and package sources now live in the shared training toolchain, including relocated Git object stores; cleaning an agent home must not remove the build's inputs. No model weights are committed here.

Run `game run native-toolchain-check` for the offline reconstruction checks. Set `MLX_TOOLCHAIN_ROOT` in your Game environment to also check the shared source files and dependency commits. The separate toolchain build recipe selects Xcode and writes derived data beneath that root. New training runs must record the committed Slayer source revision, toolchain lock, trainer binary hash, objective and data before the first update. Changing any of those starts a new named run; historical receipts stay immutable.

The historical experiments recorded Apple Swift 6.4 (`swiftlang-6.4.0.27.1`). The independent shared rebuild recorded Swift 6.2.4 (`swiftlang-6.2.4.1.4`) selected by `/Applications/Xcode.app/Contents/Developer`, and passed execution equivalence. Preserve that distinction; the default Xcode selection may differ. Harnesses use system Ruby 2.6.10. Harness code must work without `filter_map`. This preserves source and build identity; it does not promote any rejected continuation or change the accepted adapter.

## Shared build

Set `MLX_TOOLCHAIN_ROOT` to an absolute shared directory, select the matching Xcode with `DEVELOPER_DIR`, and run `game build native-mlx-toolchain`. Preparation reuses verified shared sources or fetches the pinned upstream checkout and package revisions. It refuses existing incompatible sources instead of resetting them, applies both recorded patches and checks all resulting bytes. The build installs the trainer and resource bundles under `runtime/` and records `build-provenance.json`. Set `MLX_NATIVE_BUILD` to this root's `build/` for the maintained operators. No source or Git object store may point into an agent home.
