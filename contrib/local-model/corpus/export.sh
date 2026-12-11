#!/bin/sh
set -eu
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
items=$(jq -ec '.[]' caprica.json)
printf '%s\n' "$items" | while IFS= read -r item; do
  source=$(printf '%s' "$item" | jq -er .source_job)
  record=$(yq -o=json "$root/$source")
  row=$(printf '%s\n' "$item" | jq -ec --argjson job "[$record]" -f export.jq)
  set_path=$(printf '%s' "$row" | jq -er .target.scene.set)
  test -f "$root/$set_path"
  printf '%s\n' "$row"
done
