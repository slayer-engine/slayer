# Native training objective experiments

These helpers and native gradient audits record a controlled experiment on
assistant-token loss and selected adapter gradients. They are experimental
training primitives. They do not replace the existing native trainer CLI.
The [edit-and-repair pilot](../self-refinement/README.md) describes
verified scene edits.

## Build and check

Use the existing native MLX build from the
[MLX pilot](../object-edits/README.md). Set `MLX_NATIVE_BUILD` to that build's
derived-data directory and select the matching Xcode toolchain. Run from
the Slayer checkout with the source shelf configured:

```sh
game build native-training-audits
game lane gpu -- game run native-training-audits
```

The build creates six executables in `bin/native-training-audits`. Two
check the intended helpers against analytical results. Four fault-injected
variants must fail: wrong loss denominator, omitted assistant mask,
pass-through selected gradients, and zeroed protected gradients. Logs and
`results.json` stay beside the executables. Compilation requires the same
MLX object files, module maps and bundles as the native lens reader.

## Objective and constraint

`assistantObjective` applies the supplied assistant mask. With `nil` as its
normalizer it returns the per-answer mean control. With a positive training
corpus mean answer length it returns a consistently scaled token sum. The
caller validates that mean and supplies a nonempty mask. The returned token
count remains the actual supervised count for telemetry.

`constrainAdapterGradient` replaces gradients for an explicit key set with
zero and preserves the other gradient arrays. A fresh Adam optimizer and
checkpoint byte checks established unchanged selected values in the
recorded experiment. This operation still computes dense gradients and
makes no inference-cost claim. A resumed optimizer with existing moments
or an optimizer applying weight decay needs its own preservation check.

The recorded training loop fixed both data shuffle and MLX seed, recorded
actual row indices and assistant-token lengths, and checked those records
across arms. The two source deltas in this directory show its integration
into the existing locally patched MLX trainer. They are review records,
not patches to apply blindly to a different upstream version. The loop
copy retains the upstream copyright and licence in the experiment record.

## Base trainer provenance

The complete trainer patches, patched source overlays and actual Xcode package
lock are maintained in [native-toolchain](../native-toolchain/README.md).
The two `recorded-*.diff` files here are the later experiment's deltas on top
of that trainer. They are not a complete patch against upstream.

## Recorded comparison

The 200 rows contain forty empty targets, forty matched legitimate edits
and 120 positive replay examples. Empty answers have three supervised
tokens; valid answers average 20.43125. The corpus mean is 16.945. All arms
start from the verified Qwen3.5-4B adapter, train 25 steps at 0.0000005,
and use the same observed row order and seed.

| Arm | Fragile edits | Old unrelated | New unrelated | New valid edits |
|---|---:|---:|---:|---:|
| Unchanged reference | 6/6 | 4/6 | 13/16 | 16/16 |
| Per-answer mean | 2/6 | 6/6 | 16/16 | 12/16 |
| Corpus-token mean | 5/6 | 5/6 | 13/16 | 16/16 |
| Token mean with update constraint | 5/6 | 6/6 | 13/16 | 16/16 |

Qwen selected the constraint on the layer-30 and layer-31 MLP adapter
updates. All twelve selected tensors remained byte-identical; the other
112 changed. The compound nasal edit still failed. All continuations
were rejected and the verified adapter retained. The result supports
further investigation of the objective; it does not establish a better
model or a lens-guided accuracy gain.

Full recipes, snapshots and receipts are in the shared training record
`runs/qwen35-loss-normalization.c0jOmx`. Validation loss under different
objectives is not a directly comparable task metric. No new scene render,
model compression, public model release or inference-speed gain is claimed.

The recorded loop uses a compiled `frozenAdapterKeys` set. For the reusable
helper, pass that validated set explicitly as `frozenKeys`. The experiment
resolved the two MLP groups to twelve existing LoRA keys and verified their
final bytes. The recorded deltas require the companion run snapshots and
are included for review, not as a standalone installation script.
