# human edit and repair pilot

The native Go runner asks a local Qwen to edit adult shoulder or hip breadth, checks its patch against a trusted request contract, and gives it one attempt to repair a failed edit. Each accepted patch preserves all other scene inputs and passes Slayer assessment in front and three-quarter views. Render jobs are retained for submission through Azazel.

Build the stamped commands with `game build` and run checks with `game build refine-human-check` in a Game version that reads this checkout's `.game5`. Set `SLAYER_SHELF` to the source shelf for the pre-build verification and `SLAYER_CACHE` to the shared renderer cache for assessment.

Supply absolute paths for the local model tool, Qwen base, adapter, Slayer binary, source scene and a new output directory. Run through the managed GPU lane.

```sh
game lane gpu -- bin/refine-human run \
  --tool /absolute/path/to/llm-tool \
  --base /absolute/path/to/Qwen3.5-4B \
  --adapter /absolute/path/to/adapter \
  --scene /absolute/path/to/adult.set.yaml \
  --slayer /absolute/path/to/slayer \
  --out /absolute/path/to/new-run < sequence.json
```

The source scene must contain the human specimen at `scene.recipes.specimen.human`. Input data on stdin describes the request and the verifier's contract.

```json
{
  "turns": [
    {
      "request": "Broaden the shoulders a little and keep the stance.",
      "field": "shoulder_breadth_ratio",
      "direction": 1
    },
    {
      "request": "Now widen the hips a little and retain the shoulders and stance.",
      "field": "hip_breadth_ratio",
      "direction": 1
    }
  ]
}
```

A target adds an exact numeric requirement. Its value stays in the verifier. The editor and repairer receive current controls, pilot bounds, the request, and any prior failure diagnostic. Direction is 1 for increase or -1 for decrease. The pilot permits shoulders between 0.91 and 1.10 and hips between 0.94 and 1.12, matching the existing human-controls corpus. Each turn permits exactly its named field.

A failed first turn stops the sequence. A repair begins again from the trusted pre-edit scene. Strict JSON checks reject extra keys, duplicate keys, nulls and trailing data. The scene comparison restores the permitted field and checks equality with the entire source scene. Assessment failures remain failures.

A run writes raw responses, prompts, per-attempt receipts, applied scenes, render jobs, assessment logs, input hashes and a sequence result. `accepted` means that the numeric, preservation and assessment checks passed. `visual` stays pending until the corresponding images have been reviewed. Qualitative successes require that review before becoming training examples.

For a refinement experiment, freeze the editor and repairer adapter, collect independent attempts, and train a copy of that adapter using only verified outputs mixed with prior examples. Preserve failed attempts and the original denominators. Compare the candidate against its frozen parent on new requests and an untouched scene-family evaluation. Record the trainer, data mix, seed and checkpoint hashes. The runner itself performs inference and verification. The training recipe belongs to each recorded experiment.

## Relative operations and repair experiments

Add `--actions` to use the film fixture's `field`, `op`, `value` protocol. For example, `{"field":"hip_breadth_ratio","op":"multiply","value":1.025}` increases the current hip ratio by 2.5 percent. The resolver uses decimal rational arithmetic before converting to a stored float, then applies the original exact-target, bounds and preservation checks. Supported operations are set, add and multiply.

The optional `--percentage-rule` supplies an explicit formula while retaining direct numeric patches. `--reasoned-repair` opens thinking for the repairer and permits up to 1,024 output tokens. Exhausting that budget is a failed attempt. Both experiments retain the short-answer editor by default.

The `probe` verb runs the native Jacobian lens backend. Its build and model provenance are described in [the native lens instructions](../native-lens/README.md).

## Accuracy and efficiency

Optimize verified Slayer work per unit of inference, with model size as a secondary consideration. Every recorded attempt includes inference wall milliseconds and assessment wall milliseconds. Inference timing includes loading the model in a separate process for each attempt, so it measures this runner's end-to-end cost. It does not measure warm-server token throughput or energy consumption. Keep failed attempts and repairs in the cost denominator.

Freeze the parent checkpoint, dataset and runtime before comparing an intervention on a separate copy. Compare original-case accuracy, complete edit sequences, protected-state preservation, first-attempt success and total inference time per accepted edit. Use repeated, alternated parent and candidate runs before concluding that a timing difference is real.

Unrelated factual questions can supply contrastive probes for bounded ablation experiments. Reduced trivia recall is a diagnostic observation. Acceptance requires measured Slayer improvement while preserving the agreed accuracy floor. Activations associated with a trivia answer do not identify weights that exclusively store that topic. Keep the untouched parent and every intervention mask so regressions can be rolled back. A base-fitted Jacobian lens supplies hypotheses for these experiments, and the behavioral verifier decides their outcome.

The [checkpointed ablation fixture](ABLATION.md) implements paired native completions with whole feed-forward branch bypasses, fresh caches and warm inference timing. It leaves the shared weight files unchanged.

See the [local model overview](../README.md) for completed and rejected
rounds, and the [native training audits](../native-training/README.md) for
the controlled routing-loss and constrained-update comparison.

## Selection evidence and fresh gates

The small relevance and confirmation slices used to choose `blend-95` are
selection evidence. They are useful regression checks and are not an
untouched final test.

Before promoting a future candidate, freeze a fresh
request-family gate and its pass criteria. Choose the checkpoint on open
development and preservation checks, then record its exact digest before
opening the gate. A failed gate ends that promotion attempt. Do not tune
against the failed gate and reuse it as independent evidence.

The overnight study locks baseline-failure pairs from new rendering-concept
families, with one failed unrelated question and one successful edit beside
the same question per family. It requires six repaired negatives among 24
families, all 24 valid companions, and no losses on the existing guard.

This is an adversarial failure-repair gate within the human extractor,
not a population accuracy or unseen scene-family estimate. Exact policy,
input hashes, baseline selection, and the single candidate attempt belong
in the run record.
