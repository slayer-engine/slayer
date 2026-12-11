# Camera-relative object moves

The fixture accepts an object ID, direction and distance. It resolves
the ID against the current scene and computes a horizontal displacement
in the fixed camera's view. It edits one position. The camera and all
other scene fields are preserved.

The 72 generated cases cover six synthetic scene families with different
fixed camera orientations, sphere or box geometry, and object catalogs.
Three families train the model, one is for validation, and two are held
out together with unseen distances and request wording. Object IDs vary
across families so colours alone do not determine the ID.

The base and tuned runs use identical prompt text, model checkpoint and
decoding parameters. The evaluator records bare JSON, accepted moves and
exact scene edits. It also checks the three requested fields independently
to show when a formatting failure hides a correct move. A single JSON
code fence is accepted for the action comparison.

`run-pilot.sh` expects the native Swift MLX trainer with assistant-token
masking and explicit adapter loading from the previous pilot. Set
`SLAYER_EVAL_TOOL`, `SLAYER_EVAL_MODEL` and `SLAYER_EVAL_RUN` to its
executable, the pinned Qwen3 0.6B 4-bit MLX checkpoint and a new output
directory. Run with `sh run-pilot.sh`. The trainer uses the object edit
examples. The archive catalog export is a separate job selection dataset.

To check a before-and-after pair, render the fixed camera using Slayer.
Convert the two PNGs to uncompressed 24-bit BMP, then pass a JSON array to
`pixels.rb` with the before path, after path, moving colour and direction.
The check measures horizontal movement and guards the other object's
position. The structured comparison checks the remaining scene fields.

## First pilot

With native MLX and greedy decoding, the tuned adapter returned 16 of
16 exact moves as bare JSON. The base returned the right three move
fields in 16 of 16. Nine passed after removing a single Markdown code
fence. The other seven included fields outside the action contract.

A separate untuned Ollama run with JSON Schema constraints returned
16 of 16 exact moves. That run uses a different backend and
quantization. It shows why the release evaluation should compare
base and tuned under the same output constraints.

The pixel checks used one held-out scene from each test family.
The blue repeater moved 25.717 pixels left. The red buoy moved
33.693 pixels right. The other object's horizontal centre stayed
fixed in each comparison. The rendered edited scenes match the
tuned model's resolved output. Across all 72 reference moves, only
the requested object's position changed.

For the native trainer, use MLX Swift Examples at
`ef1084dd5692611a8758b24b07efdad5404ac3ce` and apply
`mlx-swift-pilot.patch` with `git apply --unidiff-zero`. Build the `llm-tool` scheme with an Xcode
installation that has its Metal toolchain. The pilot used Xcode 26.3.

The patch masks the prompt in training, loads saved adapters
explicitly and evaluates the raw Qwen chat prompt without wrapping it
in a second template. Use `mlx-community/Qwen3-0.6B-4bit` at
`73e3e38d981303bc594367cd910ea6eb48349da8` for this adapter.
