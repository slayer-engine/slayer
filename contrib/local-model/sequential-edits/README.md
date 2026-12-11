# Two-turn Slayer edit benchmark

Select 200 distinct source-controlled set files with named cameras.
Slayer assesses each candidate before selection. The selector
deduplicates identical file bytes and interleaves source families.
Splits follow family names. They are based on source directory and
filename conventions, which should be audited before release claims.

The requests edit camera-independent film settings such as field of
view, exposure, dimensions and rays. The scene and camera stay fixed.
The runtime accepts one bounded edit with a field, operation and
numeric value. It applies the edit to the current film state. For
relative and conditional follow-ups, the model sees the state its
first answer actually produced.

Run from this directory with an up-to-date Slayer binary and the
project's cache. Set `SLAYER_BIN` if the binary is elsewhere.

```sh
export SLAYER_CACHE=/path/to/cache
ruby select-scenes.rb > scenes.jsonl
ruby run-sequences.rb < scenes.jsonl > references.jsonl
SLAYER_SEQUENCE_EVAL=1 ruby run-sequences.rb < scenes.jsonl > baseline.jsonl
```

The evaluation expects a local OpenAI-compatible server with
JSON Schema response formatting. The default model is Ollama
`qwen3:0.6b` on port 11434. `SLAYER_SEQUENCE_MODEL` and
`SLAYER_SEQUENCE_PORT` select alternatives. The resolver checks values
again before any state change.

The per-turn metric compares the applied change with the requested
change on the state the model received. The sequence metric requires
both correct turns and the final reference state. Besides exposing
arithmetic and conditional failures, the transcripts retain all
source scenes, reference actions, predictions and states for replay.

These tests cover sequential film settings. Object edits use the
separate [object move fixture](../object-edits/README.md).
