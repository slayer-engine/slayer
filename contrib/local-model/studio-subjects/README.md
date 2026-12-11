# Train a local studio author

A painter supplies a brief in English. Qwen places named subjects in an existing Slayer studio. A fixed camera and two lights let the model concentrate on shape, colour and contact. The renderer supplies the native surfaces. Each answer contains four fields named `things`, `boxes`, `spheres` and `cannot_express`. See [a placement with a red bead resting on a blue stand](example.json) and [the studio it occupies](data/studio-anchor.json).

This is a reproducible training fixture. The corpus has 36 training briefs in nine families and six development briefs in three other families. Both files contain native MLX text rows with the exact Qwen chat prefix and assistant target. Ten additional briefs from five separate families are reserved for release evaluation. Keep the final briefs outside the training directory. [Training settings](protocol.json) · [Measured criteria for releasing a candidate](GATE.md)

Use the original BF16 Qwen/Qwen3.5-4B revision in the protocol. The recorded native Swift trainer applies assistant-only loss with an ordered training schedule. Set `BASE`, `LLM_TOOL`, `FIXTURE` and `RUN` to absolute paths. Use a fresh output directory for each run. On a shared machine, submit the training command through the Game training lane.

```sh
mkdir -p "$RUN/adapter"
SLAYER_TRAIN_SCHEDULE=ordered-v1 SLAYER_RECORD_TRAIN_MEMORY=1 \
  "$LLM_TOOL" lora train --model "$BASE" --data "$FIXTURE/data" \
    --adapter "$RUN/adapter/adapters.safetensors" --lora-layers 4 \
    --learning-rate 0.00008 --batch-size 1 --iterations 72 \
    --steps-per-report 8 --steps-per-eval 36 --validation-batches 0 \
    --save-every 72 --cache-size 512 --memory-size 24576
```

The reference runtime uses rank 8 and scale 10. A pack must include its compatible adapter config, weights, lineage, the training instruction at `data/instruction.txt` and the exact studio anchor. Set `output_contract` to `slayer-studio-subjects-v1` and `studio_anchor_sha256` to the anchor's SHA-256 in lineage.json. Rash checks the digest, compiles the model's three geometry maps into the studio, and records the untouched reply. Model evaluation uses one greedy answer per brief and a 384-token limit. [Native runtime source](../native-toolchain/README.md) · [Run a downloaded adapter](../../../doc/slash-render-workflow.md#trying-scene-authoring-weights-directly-in-rash)
