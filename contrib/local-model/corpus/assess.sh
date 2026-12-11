#!/bin/sh
set -eu
cd "$(dirname "$0")"
root=$(git rev-parse --show-toplevel)
renderer=${SLAYER_BIN:-"$root/bin/slayer"}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export SLAYER_CACHE=${SLAYER_CACHE:-"$work/cache"}
mkdir -p "$SLAYER_CACHE"

# Input is the trusted output of export.sh.
while IFS= read -r row; do
  id=$(printf '%s' "$row" | jq -er .id)
  job=$(printf '%s' "$row" | jq -ec --arg root "$root" '
    .target | .scene.set = ($root + "/" + .scene.set) |
    ."$schema" = "https://github.com/janearc/slayer/schemas/job-v1.json"
  ')
  printf '%s\n' "$job" | yq -P > "$work/$id.yaml"
  "$renderer" assess "$work/$id.yaml"
done
