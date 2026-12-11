# Local model: Qwen 3.5 4B for Slayer scene edits

This folder describes how to specialize a Qwen 3.5 4B checkpoint
(official `Qwen/Qwen3.5-4B`, BF16 Safetensors) to propose typed edits to a
Slayer scene, run locally with MLX.

The model proposes a small typed change. Slayer computes the values,
applies the bounds and checks the change with its reader and assessor.
This folder includes the corpus, training and evaluation scripts, and
native operators.

## What is measured

The current adapter is a blend-95 LoRA with separately supervised task
readouts, run on a native MLX path. Two interfaces are qualified, each on
its own checks.

| Interface | Result |
|---|---|
| Seven-field human patch | 184/184 open; 24 fresh negatives repaired, 24 companions kept |
| Two-control action (hip and shoulder breadth) | 96/96 open actions; 10/10 open and 24/24 fresh three-turn profiles complete |

The 24 fresh profiles vary one human-control fixture. The evaluation of
earlier samples helped select the adapter. Native requests are limited
to 1,024 input tokens and 96 output tokens.

Rejected results are kept with the accepted ones. Tensor batching was
withdrawn after seven serial-valid regressions on a larger replay.
A lower ridge penalty repaired seven replay cases, then tied the
reference at 51/60 on new held-out turns.

## Where the results are

- [Batching results](native-operators/batch/RESULTS.md)
- [Serial routing study](native-operators/batch/SERIAL-STUDY.md)

Model weights, run folders and receipts are not in this repository. The
scripts use `SLAYER_TRAINING_ROOT`, `MLX_DATA_ROOT` and
`SLAYER_RENDER_ROOT` to find local artifacts.

## Where to start

Each folder has its own README.

| Folder | Holds |
|---|---|
| `corpus/` | the first 12 prompt and job pairs, with export and assessment |
| `object-edits/` | the 0.6B camera-relative object move pilot |
| `sequential-edits/` | the two-turn edit benchmark and its runner |
| `human-controls/` | the adult human controls the model edits |
| `self-refinement/` | the edit-and-repair pilot |
| `native-toolchain/` | the pinned trainer patches and build |
| `native-training/` | loss and constraint audits for training |
| `native-lens/` | a native Jacobian lens experiment |
| `native-operators/` | the maintained operator sources and batch studies |
