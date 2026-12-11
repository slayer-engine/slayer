#!/bin/sh
set -eu
corpus=$(cd "$(dirname "$0")" && pwd)
: "${ARCHIVE_BATCH_OUT:?Set ARCHIVE_BATCH_OUT to a directory for the batch records}"
out=$ARCHIVE_BATCH_OUT
mkdir -p "$out/tuning"
export SLAYER_CACHE=${SLAYER_CACHE:-"$PWD/cache"}

ruby "$corpus/discover.rb" > "$out/discovery.jsonl"
jq -c '
  select(.status == "declared_output" or
    (.status == "single_adjacent_recipe" and
      (.image | split("/")[1] |
       test("moon.?lake|golden-(hour|site|hero|yard|forest|360)|quality-golden|glass.hour|heard";"i"))))
' "$out/discovery.jsonl" > "$out/batch-input.jsonl"
ruby "$corpus/import-archive.rb" < "$out/batch-input.jsonl" > "$out/batch-results.jsonl"
jq -c 'select(.disposition == "exported") | .example'   "$out/batch-results.jsonl" > "$out/archive-examples.jsonl"
ruby "$corpus/assess-archive.rb" < "$out/archive-examples.jsonl" > "$out/archive-assessed.jsonl"
jq -s --slurpfile assessments "$out/archive-assessed.jsonl"   -f "$corpus/prepare-archive.jq" "$out/archive-examples.jsonl" > "$out/training-input.json"
for split in train valid test; do
  jq -c --arg split "$split" '.examples[] | select(.split == $split) | {messages}'     "$out/training-input.json" > "$out/tuning/$split.jsonl"
done
jq -c '{examples: (.examples | length), conflicts: (.conflicts | length)}'   "$out/training-input.json"
