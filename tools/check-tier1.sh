#!/bin/sh
# check-tier1.sh (Tier 1): fast non-draw unit test and static lint sweep across
# all engine modules. Never invokes -tags draw or full coverage suites.
#
# Usage:
#   sh tools/check-tier1.sh
#
# Environment:
#   ENGINE_DIR         Directory holding sibling engine checkouts (default: ..)
#   TIER1_TIMEOUT      Per-module go test timeout (default: 120s)
#   SLAYER_ROAD_ROOTS  Optional local bare *-road.git roots for unpublished pins
set -eu

slayer_root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
engine_dir=${ENGINE_DIR:-$(CDPATH= cd -- "$slayer_root/.." && pwd)}
timeout=${TIER1_TIMEOUT:-120s}
road_roots=${SLAYER_ROAD_ROOTS:-}

tmp=$(mktemp -d "${TMPDIR:-/tmp}/slayer-tier1.XXXXXXXX")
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

failed=0
ran=0
t0=$(date +%s)

run_step() {
    name=$1
    dir=$2
    shift 2
    ran=$((ran + 1))
    s0=$(date +%s)
    log="$tmp/$(printf '%s' "$name" | tr '/ ' '__').log"
    if (cd "$dir" && "$@") >"$log" 2>&1; then
        dt=$(($(date +%s) - s0))
        printf 'PASS  %-28s  %3ds\n' "$name" "$dt"
    else
        dt=$(($(date +%s) - s0))
        printf 'FAIL  %-28s  %3ds\n' "$name" "$dt" >&2
        tail -n 30 "$log" | sed 's/^/  /' >&2
        failed=1
    fi
}

export GOMAXPROCS="${GOMAXPROCS:-4}"
export SLAYER_ASSETS="${SLAYER_ASSETS:-$engine_dir/assets}"
export SLAYER_SETS="${SLAYER_SETS:-$engine_dir/assets/sets}"

# Fast full-module non-draw unit test suites
for mod in \
    tooling \
    typography \
    ninjafilm \
    assets/icons \
    assets/oakland \
    assets/rigs \
    grissom \
    local-models \
    ferruccio \
    azazel \
    omnipositor \
    slash \
    slayer/sets; do
    if [ -f "$engine_dir/$mod/go.mod" ]; then
        run_step "test:$mod" "$engine_dir/$mod" go test -count=1 -p 2 -timeout "$timeout" ./...
    fi
done

# ferruccio/native runs with CGO_ENABLED=0 (matching ferruccio-check-native)
if [ -d "$engine_dir/ferruccio/native/third_party/gogpu" ]; then
    run_step "test:ferruccio/native" "$engine_dir/ferruccio/native" \
        env CGO_ENABLED=0 go test -count=1 -p 2 -timeout 240s ./...
fi

# Fast slayer/door packages (excludes slow full catalogue suite)
run_step "test:slayer/door-fast" "$engine_dir/slayer/door" \
    go test -count=1 -p 2 -timeout "$timeout" \
    . ./census ./contrib/... ./demo ./dispatch ./scenecomplexity \
    ./systemanchor ./weatherlandmarks

# Hot-path non-draw packages for scrith and slayer (avoiding multi-hour full suites)
run_step "test:scrith-hot" "$engine_dir/scrith" \
    go test -count=1 -p 2 -timeout "$timeout" \
    ./maths ./maths/noise ./maths/hexes ./scene/thing ./scene/swatches \
    ./scene/medium ./scene/shape ./render/frame ./diskcache ./elements/fire/flame

run_step "test:slayer-hot" "$engine_dir/slayer" \
    go test -count=1 -p 2 -timeout "$timeout" \
    ./set ./render/colour ./trace ./job

# Workflow and shell static checks
if command -v actionlint >/dev/null 2>&1; then
    for wf in "$engine_dir"/*/.github/workflows/*.yml; do
        [ -f "$wf" ] || continue
        rel=${wf#"$engine_dir"/}
        run_step "actionlint:$rel" "$engine_dir" actionlint "$wf"
    done
fi

if command -v shellcheck >/dev/null 2>&1; then
    run_step "shellcheck:slayer-tools" "$slayer_root" \
        shellcheck -s sh -e SC1007 \
        tools/check-standalone.sh tools/check-tier1.sh tools/e2e-smoke.sh
fi

total=$(($(date +%s) - t0))
if [ "$failed" -eq 0 ]; then
    printf '\ncheck-tier1: PASS (%d checks in %ds)\n' "$ran" "$total"
else
    printf '\ncheck-tier1: FAIL (%d checks in %ds)\n' "$ran" "$total" >&2
fi
exit "$failed"
