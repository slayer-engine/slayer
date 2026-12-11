# Native Qwen Jacobian lens experiment

The native backend reads activations from a dense Qwen3.5-4B model using MLX, applies a pre-fitted Jacobian lens, and returns the ten highest-scoring vocabulary tokens per layer. It also produces direct logit-lens readouts and final-layer tokens for comparison.

The model implementation is adapted from the local ml-explore/mlx-swift-lm source, with dense-model activation capture added. Original files remain in place. LICENSE.mlx supplies the upstream MIT license. The backend is internal to the pzm `refine-human probe` command and exchanges a typed JSON request and response.

## Build

Build against the existing native MLX products using the matching Swift compiler.

```sh
export MLX_NATIVE_BUILD=/absolute/path/to/native-mlx-build
export DEVELOPER_DIR=/absolute/path/to/matching/Xcode.app/Contents/Developer
game build native-lens-backend
game build
```

The build copies MLX's Metal resource bundle and the two tokenizer support bundles beside the backend. The existing products must include MLX, MLXLLM, MLXLMCommon and Tokenizers. Pin their revisions and compiler when recording an experiment.

## Convert the published lens

The converter supports the pinned Neuronpedia Qwen3.5-4B lens fitted over 417 prompts. Its 31 matrices have shape 2560 by 2560 and dtype FP16. The converter verifies the exact pickle metadata digest and copies contiguous tensor storage from the archive into Safetensors. It executes no pickle operations and refuses an existing output. The exact metadata contract is deliberately limited to this published layout.

```sh
bin/convert-jlens convert /absolute/path/to/lens.pt /absolute/path/to/new-lens.safetensors
```

Retain the original artifact, published fit configuration, repository revision and file digests. [Published lens and provenance](https://huggingface.co/neuronpedia/jacobian-lens/tree/main/qwen3.5-4b/jlens/Salesforce-wikitext)

## Probe

Use an already formatted chat prompt, including a partial response when testing a specific output decision. Run through the managed GPU lane.

```sh
game lane gpu -- bin/refine-human probe \
  --backend /absolute/path/to/native-lens-backend \
  --base /absolute/path/to/Qwen3.5-4B \
  --adapter /absolute/path/to/adapter \
  --lens /absolute/path/to/lens.safetensors \
  --prompt /absolute/path/to/formatted-prompt.txt \
  --out /absolute/path/to/new-probe.json
```

Omit the adapter for the base model. The probe reads the final input position at layers 0 through 30. Each residual is transported by the fitted matrix and then passed through the model's own final normalization and unembedding. Final-layer output is included separately. Captured and ordinary native forward passes must agree exactly.

Compare greedy next-token output with the existing inference runner as a further calibration check. Readouts on adapted checkpoints use a base-model fitted lens. Their usefulness must be assessed against observed behavior and controlled interventions. A vocabulary readout supplies a diagnostic hypothesis.
