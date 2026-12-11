#!/bin/sh
# e2e-smoke.sh (Tier 2): build real binaries across the engine stack into a
# temp directory and exercise live cross-repo seams (slayer, assets,
# manufactory, oakland, azazel, omnipositor, slash, grissom, ferruccio-stage).
#
# Usage:
#   sh tools/e2e-smoke.sh
#
# Environment:
#   ENGINE_DIR         Directory holding sibling engine checkouts (default: ..)
#   SLAYER_SHELF       Optional citation shelf path; enables `slayer sources verify`
#   SLAYER_SETS        Optional assets/sets path; defaults to $ENGINE_DIR/assets/sets
#   SLAYER_CONFIG      Optional settings file; defaults to an empty temp file
#   SLAYER_ROAD_ROOTS  Optional local bare *-road.git roots for unpublished pins
# shellcheck disable=SC2329 # run_step invokes helper functions by name
set -eu

slayer_root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
engine_dir=${ENGINE_DIR:-$(CDPATH= cd -- "$slayer_root/.." && pwd)}
road_roots=${SLAYER_ROAD_ROOTS:-}

tmp_base=${TMPDIR:-/tmp}
tmp=$(mktemp -d "${tmp_base%/}/slayer-e2e.XXXXXXXX")
tmp=$(CDPATH= cd -- "$tmp" && pwd -P)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

if [ -n "$road_roots" ]; then
    gitcfg="$tmp/road.gitconfig"
    {
        for r in tooling scrith typography ninjafilm manufactory assets slayer omnipositor azazel grissom ferruccio slash local-models; do
            if [ -d "$road_roots/$r-road.git" ]; then
                printf '[url "%s/%s-road.git"]\n' "$road_roots" "$r"
                printf '\tinsteadOf = https://github.com/slayer-engine/%s.git\n' "$r"
                printf '\tinsteadOf = https://github.com/slayer-engine/%s\n' "$r"
            fi
        done
    } > "$gitcfg"
    export GIT_CONFIG_GLOBAL="$gitcfg"
    export GIT_TERMINAL_PROMPT=0
    export GOPRIVATE="github.com/slayer-engine/*"
    export GONOSUMDB="github.com/slayer-engine/*"
fi

if [ -z "${SLAYER_CONFIG:-}" ]; then
    : > "$tmp/slayer.config"
    export SLAYER_CONFIG="$tmp/slayer.config"
fi
export SLAYER_CACHE="${SLAYER_CACHE:-$tmp/cache}"
mkdir -p "$SLAYER_CACHE"

bindir="$tmp/bin"
mkdir -p "$bindir"

failed=0
ran=0
t0=$(date +%s)

run_step() {
    name=$1
    shift
    ran=$((ran + 1))
    s0=$(date +%s)
    log="$tmp/$(printf '%s' "$name" | tr '/ :' '___').log"
    if "$@" >"$log" 2>&1; then
        dt=$(($(date +%s) - s0))
        printf 'PASS  %-28s  %3ds\n' "$name" "$dt"
    else
        dt=$(($(date +%s) - s0))
        printf 'FAIL  %-28s  %3ds\n' "$name" "$dt" >&2
        tail -n 30 "$log" | sed 's/^/  /' >&2
        failed=1
    fi
}

skip_step() {
    printf 'SKIP  %-28s  (%s)\n' "$1" "$2"
}

# 1. Build real binaries across repos
run_step "build:slayer" go -C "$engine_dir/slayer/door" build -o "$bindir/slayer" ./cmd/slayer
run_step "build:azazel" go -C "$engine_dir/azazel" build -o "$bindir/azazel" ./cmd/azazel
run_step "build:slash" go -C "$engine_dir/slash" build -o "$bindir/slash" ./cmd/slash
run_step "build:omnipositor" go -C "$engine_dir/omnipositor" build -o "$bindir/omnipositor" ./cmd/omnipositor
run_step "build:grissom" go -C "$engine_dir/grissom" build -o "$bindir/grissom" ./cmd/grissom
if [ -d "$engine_dir/ferruccio/native/third_party/gogpu" ]; then
    run_step "build:ferruccio-stage" go -C "$engine_dir/ferruccio/native" build -o "$bindir/ferruccio-stage" ./cmd/ferruccio-stage
else
    skip_step "build:ferruccio-stage" "third_party/gogpu not patched; run ferruccio/scripts/patch-gogpu.sh"
fi

if [ "$failed" -ne 0 ]; then
    printf '\ne2e-smoke: FAIL during binary builds\n' >&2
    exit 1
fi

# 2. slayer sources verify (only when SLAYER_SHELF is configured and exists)
sources_verify() {
    (cd "$slayer_root" && "$bindir/slayer" sources verify)
}
if [ -n "${SLAYER_SHELF:-}" ] && [ -d "$SLAYER_SHELF" ]; then
    run_step "slayer:sources-verify" sources_verify
else
    skip_step "slayer:sources-verify" "SLAYER_SHELF not set"
fi

# 3. slayer assess across representative assets/sets, assets/models, and smoke 1
assets_dir="$engine_dir/assets"
export SLAYER_SETS="${SLAYER_SETS:-$assets_dir/sets}"

assess_smoke_1() {
    (cd "$slayer_root" && "$bindir/slayer" assess --smokes 1)
}
run_step "slayer:assess-smoke-1" assess_smoke_1

assess_assets() {
    cd "$slayer_root"
    for f in \
        "$assets_dir/sets/bivouac-camp.yaml" \
        "$assets_dir/sets/balcony-view.yaml" \
        "$assets_dir/models/buildings/yurt-study.yaml" \
        "$assets_dir/models/animals/vertebrates/mammals/primates/human/adult-human-neutral.yaml"; do
        [ -f "$f" ] || continue
        "$bindir/slayer" assess "$f"
    done
}
run_step "slayer:assess-assets" assess_assets

# 4. slayer draw tiny CPU fixture and assert valid PNG
png_direct="$tmp/direct.png"
draw_direct() {
    cd "$slayer_root"
    "$bindir/slayer" draw doc/examples/jobs/first-picture.yaml \
        --renderer cpu --width 64 --height 36 --rays 1 --out "$png_direct"
    [ -s "$png_direct" ]
    # Verify 8-byte PNG signature
    sig=$(od -An -tx1 -N8 "$png_direct" | tr -d ' \n')
    [ "$sig" = "89504e470d0a1a0a" ]
}
run_step "slayer:draw-cpu-fixture" draw_direct

# 5. azazel queue round-trip: submit tiny slayer job, drain worker, assert PNG + succeeded
azazel_roundtrip() {
    qdir="$tmp/azazel-queue"
    png_queued="$tmp/queued.png"
    req="$tmp/request.yaml"
    cat > "$req" <<EOF
agent: cairn-smoke
key: e2e-smoke-first-picture
command: $bindir/slayer
args:
  - draw
  - doc/examples/jobs/first-picture.yaml
  - --renderer
  - cpu
  - --width
  - "64"
  - --height
  - "36"
  - --rays
  - "1"
  - --out
  - $png_queued
directory: $slayer_root
inputs:
  - $slayer_root/doc/examples/jobs/first-picture.yaml
lane: render
timeout_seconds: 120
EOF
    "$bindir/azazel" init --queue "$qdir"
    "$bindir/azazel" submit --queue "$qdir" "$req"
    # submit auto-starts a draining worker when none holds the queue; wait for terminal state.
    waited=0
    status_json=""
    while [ "$waited" -lt 60 ]; do
        status_json=$("$bindir/azazel" status --queue "$qdir")
        if printf '%s\n' "$status_json" | grep -Eq '"state":"(succeeded|failed|cancelled|interrupted)"'; then
            break
        fi
        sleep 1
        waited=$((waited + 1))
    done
    printf '%s\n' "$status_json"
    printf '%s\n' "$status_json" | grep -q '"state":"succeeded"'
    [ -s "$png_queued" ]
    sig=$(od -An -tx1 -N8 "$png_queued" | tr -d ' \n')
    [ "$sig" = "89504e470d0a1a0a" ]
}
run_step "azazel:queue-roundtrip" azazel_roundtrip

# 6. omnipositor compare smoke pass on the two rendered PNGs
omnipositor_smoke() {
    [ -s "$png_direct" ] && [ -s "$tmp/queued.png" ]
    "$bindir/omnipositor" compare "$png_direct" "$tmp/queued.png" --check
}
run_step "omnipositor:compare-png" omnipositor_smoke

# 7. slash non-interactive commands against checkout
slash_smoke() {
    out=$(printf 'which-set house\nwhich-model oak\n' | \
        SLAYER_CHECKOUT="$slayer_root" "$bindir/slash" shell --mcp-listen off)
    printf '%s\n' "$out"
    printf '%s\n' "$out" | grep -qi 'house'
    printf '%s\n' "$out" | grep -qi 'oak'
}
run_step "slash:non-interactive" slash_smoke

# 8. grissom CLI sanity check
run_step "grissom:help" "$bindir/grissom" --help

total=$(($(date +%s) - t0))
if [ "$failed" -eq 0 ]; then
    printf '\ne2e-smoke: PASS (%d checks in %ds)\n' "$ran" "$total"
else
    printf '\ne2e-smoke: FAIL (%d checks in %ds)\n' "$ran" "$total" >&2
fi
exit "$failed"
