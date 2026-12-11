# Withdrawn batch evaluation for the human-control fixture

The larger training replay exposed seven requests that succeed serially and
fail with the previously adopted capacity-8 runtime. Adoption is withdrawn.
Maintained adoption/replay callers refuse that binary for tensor batching;
capacity-1 diagnostics remain available. The original descriptor, benchmark
and consumed gate stay immutable historical evidence. Do not use the command
below as an available service or infer correctness from its throughput result.

Capacity 8 previously passed the 96-case open comparison, the completed fixed-corpus
ABBA benchmark and a one-use sixteen-profile actual-state gate. It was enabled
for registered two-control evaluation data until the larger replay. Base, adapter and trained head
are unchanged. Feature fitting stays serial.

The adoption descriptor locks the native executable, model inputs, exact
instruction, benchmark and fresh-gate proofs, plus dataset paths/digests.
`open-actions` is regression data; `training-replay` is training data. Neither
is a fresh accuracy measurement. New dataset registration requires its own
provenance and quarantine checks; do not substitute a path under a known ID.

Run from this checkout through the GPU lane. Supply an absolute descriptor
and new output directory; the following JSON is the domain request:

```json
{
  "adoption": "/absolute/shared/toolchain/two-control-batch-adoption-v1.json",
  "dataset": "open-actions",
  "output": "/absolute/shared/runs/new-replay"
}
```

Pass it on stdin to `game lane gpu -- game run native-local-batch-replay`.
Each native process handles at most 96 cases and has a 300-second watchdog.
The caller writes every raw response, strict semantic score, input identity
and terminal receipt. Failed examples stay in the denominator. This is scalar
control evaluation: it does not apply scenes, render or accept training data.

The old fixture has a wrapped prompt column. Its checked adapter extracts
exactly one request envelope and reconstructs all 96 prompts byte for byte;
it does not change the protocol or model answer. The initial failed adapter
run remains separate from the successful revision.

The fresh gate's saved render states are excluded from training. A folder's
`provenance.json` can set `training_eligible` to false. Archive discovery,
import and assessment inherit that denial; a child cannot override it.
Existing discovery records are checked again at import and assessment.
