# Checkpointed MLP ablation

The first contrastive experiment bypasses whole feed-forward residual branches, one layer at a time. The shared base and adapter files stay immutable. A checkpoint consists of their hashes and a manifest naming the bypassed branches. This is an inference intervention with a deliberately coarse scope.

The control uses no bypasses. Every variant runs the same formatted prompts and greedy token budget through the same native model. A fresh cache is created for every prompt. The backend loads weights once, restores the empty bypass set between variants, and emits each completed case as a typed record. Go checks case identity, ordering, token bounds and finite durations before retaining the record.

First establish control conformance against the existing inference tool. Then screen variants with paired Slayer and unrelated factual questions. Trivia responses measure sensitivity to the intervention. Reduced trivia recall alone is not an improvement. Select candidates on Slayer accuracy and cost, then evaluate the original 44-case suite, independent requests and scene preservation. Repeated alternated control and candidate runs are required for timing conclusions. The initial probe set is development data after selection.

Bypassing a complete branch avoids its computation. It does not identify topic-specific weights, permanently erase knowledge, or produce a standalone smaller weight file. No candidate becomes the default merely because an experiment ran. Failed candidates retain their manifest and measurements, and the unchanged control remains available.

Build the Go commands with `game build` and both native readers with `game build native-lens-backend`. The native build uses the same matching Swift toolchain and MLX products as the [lens reader](../native-lens/README.md).

```json
{
  "variants": [
    {"name": "control", "skipMLP": []},
    {"name": "skip-24", "skipMLP": [24]},
    {"name": "control-restored", "skipMLP": []}
  ],
  "cases": [
    {"id": "example", "prompt": "A fully formatted chat prompt", "maxTokens": 96}
  ]
}
```

```sh
game lane gpu -- bin/refine-human ablate \
  --backend /absolute/path/to/native-ablation-backend \
  --base /absolute/path/to/Qwen3.5-4B \
  --adapter /absolute/path/to/frozen-adapter \
  --spec /absolute/path/to/manifest.json \
  --out /absolute/path/to/new-experiment \
  --status /absolute/path/to/training.json
```

The first variant must be the unchanged control. Limits are 40 variants, 256 cases, 1,024 input tokens and 192 output tokens per case. A completed run records every expected case in manifest order. Truncated generations remain recorded failures for a behavioral scorer, rather than becoming successes because the process completed. Unknown wire fields, wrong case identities, extra records and incomplete runs fail the command. The artifact includes the manifest, adapter and executable hashes, backend log and streaming result records.

Per-case timing separates prefill and autoregressive decoding. The first prefill may include Metal initialization. Tokenization and checkpoint loading occur outside these timers. Use an initial warm-up variant followed by repeated alternated control and candidate variants for a cost comparison. Keep the token budgets fixed, report output lengths and count failed attempts in cost per accepted task.

The optional manifest field `cacheBytes` selects the process-local MLX free-buffer cache budget, between zero and 2 GiB. The default experiment budget is 512 MiB. Each case drains its temporary autorelease pool. Records retain active, cached and peak MLX allocation bytes so timing drift can be checked against memory growth. This budget does not change the shared runtime or the model weights.

The lens `probe` accepts `--bypass /absolute/path/to/checkpoint.json`, containing one variant object such as `{"name":"skip-30","skipMLP":[30]}`. It requires captured and ordinary forwards to agree under that intervention, and requires the returned bypass mask to match the request. Comparing these readouts across matched tasks suggests further interventions. A base-fitted lens under a bypass is an extrapolation, and readout differences alone do not establish a topic-specific causal circuit.

Individual channel ablations use `{"name":"one-channel","skipMLP":[],"neurons":[{"layer":1,"index":803}]}`. The channel is zeroed after `silu(gate) * up` and before `down_proj`. At most 128 channels can be selected. The same channel cannot appear twice or be shadowed by a whole-MLP bypass. Both native commands echo their actual intervention; Go rejects any mismatch. The completion runner also checks a sampled forward's audit for zero target-channel magnitude and zero change to protected channels, alongside the original magnitude of the selected channels.

An activation mask preserves tensor dimensions and dense matrix multiplication. It is a causal accuracy experiment; it does not establish an inference speedup. Start with a small, recorded shortlist and compare matched-layer random-neuron controls. Search labels for isolated write directions may guide this shortlist, but do not establish what a unit does in a particular adapted context.

The [Neuron Explorer](https://github.com/lyramakesmusic/neuron-explorer) uses this intervention location and supplies cached neuron-level readouts and candidate connections for Qwen3.5-4B. Its [R/J++ lens release](https://huggingface.co/bubskee/qwen3.5-4b-r-jpp-lenses) specifies FP32 transports and a distinct FP32 readout contract. The current Jacobian probe is not a substitute for validating that additional contract. Keep raw vocabulary results for scene syntax, even when semantic-filtered results are useful for concept discovery. [Hedwig's controlled neuron experiments](https://www.hedwigai.com/blog/qwen-personality-neurons) motivate comparing actual interventions and random controls instead of assigning causal roles from firing contrasts alone.
