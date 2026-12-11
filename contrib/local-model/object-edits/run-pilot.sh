#!/bin/sh
set -eu
cd "$(dirname "$0")"
: "${SLAYER_EVAL_TOOL:?Set the native trainer executable}"
: "${SLAYER_EVAL_MODEL:?Set the pinned MLX base model directory}"
: "${SLAYER_EVAL_RUN:?Set an absolute output directory for this run}"
case "$SLAYER_EVAL_RUN" in /*) ;; *) exit 2 ;; esac
test ! -e "$SLAYER_EVAL_RUN"
mkdir -p "$SLAYER_EVAL_RUN/data" "$SLAYER_EVAL_RUN/adapter"
run=$SLAYER_EVAL_RUN
ruby generate.rb > "$run/examples.jsonl"
for split in train valid test; do
  jq -ce --arg split "$split" 'select(.split==$split) | {text:([.messages[] |
    "<|im_start|>"+.role+"\n"+
    (if .role=="assistant" then "<think>\n\n</think>\n\n" else "" end)+
    .content+"<|im_end|>\n"]|join(""))}' "$run/examples.jsonl" > "$run/data/$split.jsonl"
done
printf '%s\n' '{"num_layers":8,"fine_tune_type":"lora","lora_parameters":{"rank":8,"scale":10}}' \
  > "$run/adapter/adapter_config.json"
shasum -a 256 "$run/data/"*.jsonl > "$run/dataset.sha256"
"$SLAYER_EVAL_TOOL" lora train --model "$SLAYER_EVAL_MODEL" --data "$run/data" \
  --adapter "$run/adapter/adapters.safetensors" --batch-size 1 --lora-layers 8 \
  --iterations 96 --learning-rate 0.0001 --cache-size 1024 \
  --steps-per-report 8 --steps-per-eval 48 --validation-batches 8 --save-every 48 \
  > "$run/train.log" 2>&1
test -s "$run/adapter/adapters.safetensors"
if grep -Eq 'loss (NaN|nan|Inf|inf)' "$run/train.log"; then exit 1; fi
ruby evaluate.rb > "$run/eval.jsonl"
